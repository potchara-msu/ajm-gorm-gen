package schemagraph

import "testing"

func col(names ...string) []Column {
	var cs []Column
	for i, n := range names {
		cs = append(cs, Column{Name: n, DataType: "integer", Position: i + 1})
	}
	return cs
}

func fk(name, table string, cols []string, ref string, refCols ...string) RawForeignKey {
	return RawForeignKey{Name: name, Table: table, Columns: cols, RefSchema: "public", RefTable: ref, RefColumns: refCols}
}

func rel(t *Table, name string) *Relation {
	for _, r := range t.Relations {
		if r.Name == name {
			return r
		}
	}
	return nil
}

func demo(t *testing.T) *Graph {
	t.Helper()
	g, err := Build(Raw{
		Schema: "public",
		Tables: []RawTable{
			{Name: "departments", Columns: col("id", "name"), PrimaryKey: []string{"id"}},
			{Name: "employees", Columns: col("id", "department_id", "manager_id"), PrimaryKey: []string{"id"}},
			{Name: "profiles", Columns: col("employee_id", "bio"), PrimaryKey: []string{"employee_id"}},
			{Name: "projects", Columns: col("id"), PrimaryKey: []string{"id"}},
			{Name: "employee_projects", Columns: col("employee_id", "project_id"), PrimaryKey: []string{"employee_id", "project_id"}},
			{Name: "assignments", Columns: col("employee_id", "project_id", "role"), PrimaryKey: []string{"employee_id", "project_id"}},
		},
		ForeignKeys: []RawForeignKey{
			fk("employees_department_fk", "employees", []string{"department_id"}, "departments", "id"),
			fk("employees_manager_fk", "employees", []string{"manager_id"}, "employees", "id"),
			fk("profiles_employee_fk", "profiles", []string{"employee_id"}, "employees", "id"),
			fk("ep_employee_fk", "employee_projects", []string{"employee_id"}, "employees", "id"),
			fk("ep_project_fk", "employee_projects", []string{"project_id"}, "projects", "id"),
			fk("as_employee_fk", "assignments", []string{"employee_id"}, "employees", "id"),
			fk("as_project_fk", "assignments", []string{"project_id"}, "projects", "id"),
		},
	}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestRelationsAreDerivedFromForeignKeys(t *testing.T) {
	g := demo(t)
	emp, dep := g.Table("employees"), g.Table("departments")

	if r := rel(emp, "Department"); r == nil || r.Kind != BelongsTo || r.Target != dep {
		t.Errorf("Employee.Department = %+v", r)
	}
	if r := rel(dep, "Employees"); r == nil || r.Kind != HasMany || r.Target != emp {
		t.Errorf("Department.Employees = %+v", r)
	}
}

func TestSelfReferenceGetsSuffixedHasMany(t *testing.T) {
	emp := demo(t).Table("employees")
	if r := rel(emp, "Manager"); r == nil || r.Kind != BelongsTo || r.Target != emp {
		t.Errorf("Employee.Manager = %+v", r)
	}
	if r := rel(emp, "EmployeesByManager"); r == nil || r.Kind != HasMany {
		t.Errorf("Employee.EmployeesByManager = %+v", r)
	}
}

func TestUniqueForeignKeyBecomesHasOne(t *testing.T) {
	g := demo(t)
	r := rel(g.Table("employees"), "Profile")
	if r == nil || r.Kind != HasOne || r.Target != g.Table("profiles") {
		t.Fatalf("Employee.Profile = %+v", r)
	}
}

func TestPureJoinTableBecomesMany2Many(t *testing.T) {
	g := demo(t)
	if !g.Table("employee_projects").IsJoin {
		t.Fatal("employee_projects should be a join table")
	}
	if g.Table("assignments").IsJoin {
		t.Fatal("assignments has an extra column, so it is an entity")
	}
	r := rel(g.Table("employees"), "Projects")
	if r == nil || r.Kind != Many2Many || r.Join.Name != "employee_projects" || r.Target != g.Table("projects") {
		t.Fatalf("Employee.Projects = %+v", r)
	}
	if r.FK.FromColumns[0] != "employee_id" || r.OtherFK.FromColumns[0] != "project_id" {
		t.Errorf("join columns = %v / %v", r.FK.FromColumns, r.OtherFK.FromColumns)
	}
	if rel(g.Table("projects"), "Employees") == nil {
		t.Error("reverse Many2Many Project.Employees missing")
	}
	for _, e := range g.Entities(false) {
		if e.Name == "employee_projects" {
			t.Error("join table must not be an entity by default")
		}
	}
	if len(g.Entities(true)) != len(g.Tables) {
		t.Error("with includeJoin every table is an entity")
	}
}

func TestRelationNameDoesNotShadowColumn(t *testing.T) {
	g, err := Build(Raw{
		Schema: "public",
		Tables: []RawTable{
			{Name: "owners", Columns: col("id"), PrimaryKey: []string{"id"}},
			{Name: "pets", Columns: col("id", "owner"), PrimaryKey: []string{"id"}},
		},
		ForeignKeys: []RawForeignKey{fk("pets_owner_fk", "pets", []string{"owner"}, "owners", "id")},
	}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	// FK column "owner" has no _id suffix, so the field would be "Owner"
	// (struct name) and the column's Go field is also "Owner".
	if rel(g.Table("pets"), "Owner") != nil || rel(g.Table("pets"), "OwnerRel") == nil {
		t.Errorf("relations = %+v", g.Table("pets").Relations)
	}
}

func TestTablesFilterDropsEdgesToUnselectedTables(t *testing.T) {
	raw := Raw{
		Schema: "public",
		Tables: []RawTable{
			{Name: "a", Columns: col("id"), PrimaryKey: []string{"id"}},
			{Name: "b", Columns: col("id", "a_id"), PrimaryKey: []string{"id"}},
		},
		ForeignKeys: []RawForeignKey{fk("b_a_fk", "b", []string{"a_id"}, "a", "id")},
	}
	g, err := Build(raw, Options{Tables: []string{"b"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Edges) != 0 || len(g.Skipped) != 1 {
		t.Errorf("edges=%d skipped=%v", len(g.Edges), g.Skipped)
	}
	if _, err := Build(raw, Options{Tables: []string{"nope"}}); err == nil {
		t.Error("unknown table must be an error")
	}
}

func TestStructNameCollisionIsAnError(t *testing.T) {
	_, err := Build(Raw{Schema: "public", Tables: []RawTable{
		{Name: "user", Columns: col("id")}, {Name: "users", Columns: col("id")},
	}}, Options{})
	if err == nil {
		t.Fatal("user and users both map to User")
	}
}
