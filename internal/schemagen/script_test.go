package schemagen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/potchara-msu/ajm-gorm-gen/internal/schemagraph"
)

func col(names ...string) []schemagraph.Column {
	var cs []schemagraph.Column
	for i, n := range names {
		cs = append(cs, schemagraph.Column{Name: n, DataType: "integer", Position: i + 1})
	}
	return cs
}

func fk(name, table string, cols []string, ref string, refCols ...string) schemagraph.RawForeignKey {
	return schemagraph.RawForeignKey{
		Name: name, Table: table, Columns: cols,
		RefSchema: "public", RefTable: ref, RefColumns: refCols,
	}
}

func demoGraph(t *testing.T) *schemagraph.Graph {
	t.Helper()
	g, err := schemagraph.Build(schemagraph.Raw{
		Schema: "public",
		Tables: []schemagraph.RawTable{
			{Name: "departments", Columns: col("id", "name"), PrimaryKey: []string{"id"}},
			{Name: "employees", Columns: col("id", "department_id", "manager_id"), PrimaryKey: []string{"id"}},
			{Name: "profiles", Columns: col("employee_id", "bio"), PrimaryKey: []string{"employee_id"}},
			{Name: "projects", Columns: col("id"), PrimaryKey: []string{"id"}},
			{Name: "employee_projects", Columns: col("employee_id", "project_id"), PrimaryKey: []string{"employee_id", "project_id"}},
		},
		ForeignKeys: []schemagraph.RawForeignKey{
			fk("employees_department_fk", "employees", []string{"department_id"}, "departments", "id"),
			fk("employees_manager_fk", "employees", []string{"manager_id"}, "employees", "id"),
			fk("profiles_employee_fk", "profiles", []string{"employee_id"}, "employees", "id"),
			fk("ep_employee_fk", "employee_projects", []string{"employee_id"}, "employees", "id"),
			fk("ep_project_fk", "employee_projects", []string{"project_id"}, "projects", "id"),
		},
	}, schemagraph.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestRenderScriptContainsExplicitCallsAndNoSecrets(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/app\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "model", "query")
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })

	src, err := RenderScript(demoGraph(t), Options{
		OutPath:  "model",
		ModelPkg: "entity",
		Schema:   "public",
		Nullable: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	s := string(src)

	for _, want := range []string{
		`os.Getenv("SCHEMA_GEN_DSN")`,
		`os.Getenv("DATABASE_URL")`,
		`g.GenerateModelAs("departments", "Department")`,
		`g.GenerateModelAs("employees", "Employee")`,
		`g.GenerateModelAs("profiles", "Profile")`,
		`gen.FieldRelate(field.BelongsTo, "Department"`,
		`gen.FieldRelate(field.HasMany, "Employees"`,
		`gen.FieldRelate(field.HasOne, "Profile"`,
		`gen.FieldRelate(field.Many2Many, "Projects"`,
		`gen.FieldRelate(field.BelongsTo, "Manager"`,
		`"many2many":`,
		`[]string{"employee_projects"}`,
		`OutPath:           "model/query"`,
		`ModelPkgPath:      "model/entity"`,
		`go run ./model/script`,
		`"departments": "department"`,
		`"employee_projects"`, // join table name in many2many, not as an entity if excluded
	} {
		if !strings.Contains(s, want) {
			t.Errorf("script missing %q\n%s", want, s)
		}
	}
	if strings.Contains(s, `GenerateModelAs("employee_projects"`) {
		t.Error("pure join table should not get its own GenerateModelAs")
	}
	for _, forbid := range []string{"password=", "PASSWORD=", "postgres://", "host=/"} {
		if strings.Contains(s, forbid) {
			t.Errorf("script must not contain %q", forbid)
		}
	}
}

func TestWriteScriptAfterAndNoScriptFlag(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/app\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "model", "query"), 0o755); err != nil {
		t.Fatal(err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })

	g := demoGraph(t)
	path, err := WriteScript(g, Options{OutPath: "model", ModelPkg: "entity", Schema: "public", Nullable: true})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join("model", "script", "main.go")
	if path != want && !strings.HasSuffix(path, want) {
		t.Errorf("unexpected path %s, want %s", path, want)
	}
	if strings.Contains(path, filepath.Join("query", "script")) {
		t.Errorf("script must sit beside query/, not inside it: %s", path)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "package main") {
		t.Fatal("expected package main")
	}
}

func TestAssignVarNamesAvoidsKeywords(t *testing.T) {
	tables := []*schemagraph.Table{{GoName: "Type"}, {GoName: "UserRole"}}
	vars := assignVarNames(tables)
	if vars[tables[0]] == "type" || !strings.Contains(vars[tables[0]], "Type") {
		t.Errorf("keyword Type should not become identifier %q", vars[tables[0]])
	}
	if vars[tables[1]] != "userRole" {
		t.Errorf("UserRole -> %q, want userRole", vars[tables[1]])
	}
}

func TestRenderScriptDriverSelection(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/app\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })

	g := demoGraph(t)
	render := func(d schemagraph.Driver) string {
		src, err := RenderScript(g, Options{OutPath: "model", ModelPkg: "entity", Driver: d, Schema: "public", Nullable: true})
		if err != nil {
			t.Fatal(err)
		}
		return string(src)
	}

	my := render(schemagraph.MySQL)
	for _, want := range []string{`"gorm.io/driver/mysql"`, `mysql.Open(dsn)`, `const driverName = "mysql"`, `Driver: mysql`} {
		if !strings.Contains(my, want) {
			t.Errorf("mysql script missing %q", want)
		}
	}
	for _, forbid := range []string{"driver/postgres", "set_config", "search_path"} {
		if strings.Contains(my, forbid) {
			t.Errorf("mysql script must not contain %q", forbid)
		}
	}

	// empty driver keeps the old Postgres behaviour
	for _, d := range []schemagraph.Driver{"", schemagraph.Postgres} {
		pg := render(d)
		for _, want := range []string{`"gorm.io/driver/postgres"`, `postgres.Open(dsn)`, `const driverName = "postgres"`, `set_config('search_path'`} {
			if !strings.Contains(pg, want) {
				t.Errorf("driver %q script missing %q", d, want)
			}
		}
		if strings.Contains(pg, "driver/mysql") {
			t.Error("postgres script must not import the mysql driver")
		}
	}
}
