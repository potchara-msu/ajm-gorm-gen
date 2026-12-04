// Package schemagraph models a relational schema as a typed graph: tables are
// nodes, foreign keys are edges, and ORM relations (BelongsTo, HasMany, HasOne,
// Many2Many) are derived from those edges.
//
// The package has no database dependency; internal/schemagraph/postgres.go
// fills a Raw description from information_schema and Build turns it into a
// Graph.
package schemagraph

import (
	"fmt"
	"sort"
	"strings"

	"github.com/potchara-msu/ajm-gorm-gen/internal/naming"
	"gorm.io/gorm/schema"
)

// Column is one table column.
type Column struct {
	Name     string
	DataType string
	Nullable bool
	Default  *string // nil when the column has no default
	Position int
}

// RawTable is the inspector's flat description of a table.
type RawTable struct {
	Name       string
	Columns    []Column
	PrimaryKey []string   // ordered column names
	Uniques    [][]string // each unique constraint as ordered column names
}

// RawForeignKey is the inspector's flat description of a foreign key.
type RawForeignKey struct {
	Name       string
	Table      string
	Columns    []string
	RefSchema  string
	RefTable   string
	RefColumns []string
}

// Raw is everything the inspector found in one schema.
type Raw struct {
	Schema      string
	Tables      []RawTable
	ForeignKeys []RawForeignKey
}

// Table is a node of the graph.
type Table struct {
	Name       string
	GoName     string // singular exported struct name
	Columns    []Column
	PrimaryKey []string
	Uniques    [][]string

	Outgoing  []*ForeignKey // FKs declared on this table
	Incoming  []*ForeignKey // FKs on other tables that reference this one
	Relations []*Relation   // derived relations owned by this table

	// IsJoin is true for a pure join table: exactly two single-column FKs,
	// no other columns. Such tables produce Many2Many relations and, by
	// default, no entity of their own.
	IsJoin bool
}

// HasColumn reports whether the table has a column with that name.
func (t *Table) HasColumn(name string) bool {
	for _, c := range t.Columns {
		if c.Name == name {
			return true
		}
	}
	return false
}

// IsUniqueOn reports whether cols (as a set) is the primary key or covered
// exactly by a unique constraint.
func (t *Table) IsUniqueOn(cols []string) bool {
	if sameSet(t.PrimaryKey, cols) {
		return true
	}
	for _, u := range t.Uniques {
		if sameSet(u, cols) {
			return true
		}
	}
	return false
}

// ForeignKey is an edge From -> To.
type ForeignKey struct {
	Name        string
	From, To    *Table
	FromColumns []string
	ToColumns   []string
	// Unique is true when FromColumns are unique on From, which makes the
	// reverse side a HasOne instead of a HasMany.
	Unique bool
}

// RelationKind is the kind of a derived relation.
type RelationKind int

const (
	BelongsTo RelationKind = iota + 1
	HasMany
	HasOne
	Many2Many
)

func (k RelationKind) String() string {
	switch k {
	case BelongsTo:
		return "BelongsTo"
	case HasMany:
		return "HasMany"
	case HasOne:
		return "HasOne"
	case Many2Many:
		return "Many2Many"
	}
	return fmt.Sprintf("RelationKind(%d)", int(k))
}

// Relation is a field on Owner that points at Target.
type Relation struct {
	Kind   RelationKind
	Name   string // Go field name on the owner struct
	Owner  *Table
	Target *Table

	// FK is the edge the relation was derived from. For Many2Many it is the
	// join table's FK that points at Owner; OtherFK points at Target.
	FK      *ForeignKey
	OtherFK *ForeignKey
	Join    *Table // Many2Many only
}

// Graph is the full relation graph for one schema.
type Graph struct {
	Schema  string
	Tables  []*Table      // sorted by name
	Edges   []*ForeignKey // sorted by table, then constraint name
	Skipped []string      // human-readable notes about ignored FKs

	index map[string]*Table
}

// Table returns the node with that name, or nil.
func (g *Graph) Table(name string) *Table { return g.index[name] }

// Entities returns the tables that should get an entity struct. Join tables
// are left out unless includeJoin is set.
func (g *Graph) Entities(includeJoin bool) []*Table {
	var out []*Table
	for _, t := range g.Tables {
		if t.IsJoin && !includeJoin {
			continue
		}
		out = append(out, t)
	}
	return out
}

// Options for Build.
type Options struct {
	// Tables restricts the graph to these tables (empty = all).
	Tables []string
}

// Build creates the graph and derives relations.
func Build(raw Raw, opt Options) (*Graph, error) {
	g := &Graph{Schema: raw.Schema, index: map[string]*Table{}}

	keep := map[string]bool{}
	for _, n := range opt.Tables {
		keep[strings.TrimSpace(n)] = true
	}
	for _, rt := range raw.Tables {
		if len(keep) > 0 && !keep[rt.Name] {
			continue
		}
		t := &Table{
			Name:       rt.Name,
			GoName:     naming.SingularGoName(rt.Name),
			Columns:    rt.Columns,
			PrimaryKey: rt.PrimaryKey,
			Uniques:    rt.Uniques,
		}
		g.Tables = append(g.Tables, t)
		g.index[t.Name] = t
	}
	for n := range keep {
		if g.index[n] == nil {
			return nil, fmt.Errorf("table %q not found in schema %q", n, raw.Schema)
		}
	}
	sort.Slice(g.Tables, func(i, j int) bool { return g.Tables[i].Name < g.Tables[j].Name })

	names := map[string]string{}
	for _, t := range g.Tables {
		if other, dup := names[t.GoName]; dup {
			return nil, fmt.Errorf("tables %q and %q both map to struct name %s", other, t.Name, t.GoName)
		}
		names[t.GoName] = t.Name
	}

	for _, rf := range raw.ForeignKeys {
		from := g.index[rf.Table]
		if from == nil {
			continue // not part of the selection
		}
		if rf.RefSchema != raw.Schema {
			g.Skipped = append(g.Skipped, fmt.Sprintf("FK %s.%s -> %s.%s: other schema", rf.Table, rf.Name, rf.RefSchema, rf.RefTable))
			continue
		}
		to := g.index[rf.RefTable]
		if to == nil {
			g.Skipped = append(g.Skipped, fmt.Sprintf("FK %s.%s -> %s: table not selected", rf.Table, rf.Name, rf.RefTable))
			continue
		}
		if len(rf.Columns) == 0 || len(rf.Columns) != len(rf.RefColumns) {
			g.Skipped = append(g.Skipped, fmt.Sprintf("FK %s.%s: column list mismatch", rf.Table, rf.Name))
			continue
		}
		fk := &ForeignKey{
			Name: rf.Name, From: from, To: to,
			FromColumns: rf.Columns, ToColumns: rf.RefColumns,
			Unique: from.IsUniqueOn(rf.Columns),
		}
		from.Outgoing = append(from.Outgoing, fk)
		to.Incoming = append(to.Incoming, fk)
		g.Edges = append(g.Edges, fk)
	}
	sort.Slice(g.Edges, func(i, j int) bool {
		a, b := g.Edges[i], g.Edges[j]
		if a.From.Name != b.From.Name {
			return a.From.Name < b.From.Name
		}
		return a.Name < b.Name
	})

	for _, t := range g.Tables {
		t.IsJoin = isJoinTable(t)
	}
	g.deriveRelations()
	return g, nil
}

// isJoinTable: exactly two single-column FKs covering every column, to two
// selected tables, and neither target is itself a join table candidate loop.
func isJoinTable(t *Table) bool {
	if len(t.Outgoing) != 2 || len(t.Columns) != 2 {
		return false
	}
	cols := map[string]bool{}
	for _, fk := range t.Outgoing {
		if len(fk.FromColumns) != 1 {
			return false
		}
		cols[fk.FromColumns[0]] = true
	}
	if len(cols) != 2 {
		return false
	}
	for _, c := range t.Columns {
		if !cols[c.Name] {
			return false
		}
	}
	// PK, when present, must be exactly the two columns.
	return len(t.PrimaryKey) == 0 || len(t.PrimaryKey) == 2
}

func (g *Graph) deriveRelations() {
	// used[table] = Go field names already taken on that struct.
	used := map[*Table]map[string]bool{}
	ns := schema.NamingStrategy{}
	for _, t := range g.Tables {
		u := map[string]bool{}
		for _, c := range t.Columns {
			u[ns.SchemaName(c.Name)] = true
		}
		used[t] = u
	}
	claim := func(t *Table, name string) string {
		base := name
		for i := 0; used[t][name]; i++ {
			if i == 0 {
				name = base + "Rel"
			} else {
				name = fmt.Sprintf("%sRel%d", base, i+1)
			}
		}
		used[t][name] = true
		return name
	}
	add := func(r *Relation) {
		r.Name = claim(r.Owner, r.Name)
		r.Owner.Relations = append(r.Owner.Relations, r)
	}

	// number of FKs per (owner, target) pair, to know when names need a suffix
	pair := map[[2]*Table]int{}
	for _, fk := range g.Edges {
		if fk.From.IsJoin {
			continue
		}
		pair[[2]*Table{fk.From, fk.To}]++
	}

	for _, fk := range g.Edges {
		if fk.From.IsJoin {
			continue // handled as Many2Many
		}
		// BelongsTo on the table that holds the FK.
		bname := fk.To.GoName
		if len(fk.FromColumns) == 1 {
			if stem, ok := naming.TrimIDSuffix(fk.FromColumns[0]); ok {
				bname = naming.Camel(stem)
			}
		}
		add(&Relation{Kind: BelongsTo, Name: bname, Owner: fk.From, Target: fk.To, FK: fk})

		// HasOne / HasMany on the referenced table.
		suffix := ""
		if pair[[2]*Table{fk.From, fk.To}] > 1 || fk.From == fk.To {
			if len(fk.FromColumns) == 1 {
				stem, _ := naming.TrimIDSuffix(fk.FromColumns[0])
				suffix = "By" + naming.Camel(stem)
			} else {
				suffix = "By" + naming.Camel(fk.Name)
			}
		}
		if fk.Unique {
			add(&Relation{Kind: HasOne, Name: fk.From.GoName + suffix, Owner: fk.To, Target: fk.From, FK: fk})
		} else {
			add(&Relation{Kind: HasMany, Name: naming.PluralOfGoName(fk.From.GoName) + suffix, Owner: fk.To, Target: fk.From, FK: fk})
		}
	}

	// Many2Many from every pure join table, in both directions.
	for _, j := range g.Tables {
		if !j.IsJoin {
			continue
		}
		a, b := j.Outgoing[0], j.Outgoing[1]
		for _, side := range [][2]*ForeignKey{{a, b}, {b, a}} {
			mine, other := side[0], side[1]
			name := naming.PluralOfGoName(other.To.GoName)
			if mine.To == other.To {
				stem, _ := naming.TrimIDSuffix(other.FromColumns[0])
				name = naming.PluralOfGoName(naming.Camel(stem))
			}
			add(&Relation{Kind: Many2Many, Name: name, Owner: mine.To, Target: other.To, FK: mine, OtherFK: other, Join: j})
		}
	}
}

func sameSet(a, b []string) bool {
	if len(a) == 0 || len(a) != len(b) {
		return false
	}
	m := map[string]bool{}
	for _, x := range a {
		m[x] = true
	}
	for _, x := range b {
		if !m[x] {
			return false
		}
	}
	return true
}
