// Package schemagen turns a schemagraph.Graph into gorm.io/gen configuration
// and runs the generator as a library.
package schemagen

import (
	"fmt"
	"os"
	"strings"

	"github.com/potchara-msu/ajm-gorm-gen/internal/naming"
	"github.com/potchara-msu/ajm-gorm-gen/internal/schemagraph"

	"gorm.io/gen"
	"gorm.io/gen/field"
	"gorm.io/gorm"
)

// Options controls the generated output.
type Options struct {
	// OutPath is the model root folder (default ./model). Query files go
	// to <OutPath>/query, entities to <OutPath>/<ModelPkg>, and the
	// standalone script to <OutPath>/script/main.go.
	OutPath string
	// ModelPkg is the entity subfolder name under OutPath (default "entity").
	ModelPkg string
	// WithoutContext generates the query API without WithContext.
	WithoutContext bool
	// Nullable makes NULL-able columns pointers.
	Nullable bool
	// IncludeJoinModels also generates entities for pure join tables.
	IncludeJoinModels bool
	// Driver is the database engine (default postgres). It selects the GORM
	// driver imported by the standalone script.
	Driver schemagraph.Driver
	// Schema is the Postgres schema pinned on the connection (default public).
	// It is written into the standalone script's search_path, never a secret.
	Schema string
	// NoScript skips writing <OutPath>/script/main.go after generation.
	NoScript bool
}

// Run generates entities, relations and query code for g into db's schema.
// gen reports failures by panicking; Run turns those into an error.
func Run(db *gorm.DB, g *schemagraph.Graph, opt Options) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("gorm gen: %v", r)
		}
	}()

	dirs, warn, err := ResolveOutput(opt.OutPath, opt.ModelPkg)
	if err != nil {
		return err
	}
	if warn != "" {
		fmt.Fprintln(os.Stderr, warn)
	}

	mode := gen.WithDefaultQuery | gen.WithQueryInterface
	if opt.WithoutContext {
		mode |= gen.WithoutContext
	}
	gg := gen.NewGenerator(gen.Config{
		OutPath:           dirs.Query,
		ModelPkgPath:      dirs.Entity,
		Mode:              mode,
		FieldNullable:     opt.Nullable,
		FieldSignable:     true,
		FieldWithIndexTag: true,
		FieldWithTypeTag:  true,
	})
	// File names follow the singular struct name: user_roles -> user_role.gen.go
	gg.WithFileNameStrategy(func(table string) string { return naming.Snake(naming.SingularGoName(table)) })
	gg.UseDB(db)

	entities := g.Entities(opt.IncludeJoinModels)

	// Pass 1: base metas. FieldRelate needs the *QueryStructMeta of the related
	// table, so every entity gets a relation-free meta first. That makes
	// declaration order irrelevant and lets cycles (self references, mutual
	// FKs) work: no meta is ever waiting on a meta that does not exist yet.
	//
	// *generate.QueryStructMeta lives in gen's internal package and cannot be
	// named here, so each meta is captured in a closure that knows how to
	// build a FieldRelate option pointing at it.
	relateTo := map[*schemagraph.Table]relater{}
	for _, t := range entities {
		m := gg.GenerateModelAs(t.Name, t.GoName)
		if m == nil {
			return fmt.Errorf("table %s was ignored by gorm gen", t.Name)
		}
		relateTo[t] = func(k field.RelationshipType, name string, cfg *field.RelateConfig) gen.ModelOpt {
			return gen.FieldRelate(k, name, m, cfg)
		}
	}

	// Pass 2: regenerate each entity with its relation fields, pointing at the
	// pass-1 metas. gen keeps the last meta per struct name, so these replace
	// the pass-1 ones in the output.
	final := make([]interface{}, 0, len(entities))
	for _, t := range entities {
		var opts []gen.ModelOpt
		for _, r := range t.Relations {
			rel, ok := relateTo[r.Target]
			if !ok {
				continue // target is a join table excluded from entities
			}
			opts = append(opts, relationOpt(r, rel))
		}
		final = append(final, gg.GenerateModelAs(t.Name, t.GoName, opts...))
	}

	gg.ApplyBasic(final...)
	gg.Execute()

	// Write the script after Execute. gorm.io/gen v0.3.29 only MkdirAll's
	// OutPath and writes specific *.gen.go files; it does not wipe the
	// directory. Writing afterwards still protects the script if a later
	// gen version starts cleaning OutPath.
	if !opt.NoScript {
		path, err := WriteScript(g, opt)
		if err != nil {
			return fmt.Errorf("write gorm-gen script: %w", err)
		}
		fmt.Printf("wrote gorm-gen script: %s\n", path)
	}
	return nil
}

type relater func(kind field.RelationshipType, fieldName string, cfg *field.RelateConfig) gen.ModelOpt

func relationOpt(r *schemagraph.Relation, relate relater) gen.ModelOpt {
	cfg := &field.RelateConfig{
		GORMTag: field.GormTag{},
		JSONTag: naming.Snake(r.Name) + ",omitempty",
	}
	var kind field.RelationshipType
	switch r.Kind {
	case schemagraph.BelongsTo:
		kind = field.BelongsTo
		cfg.RelatePointer = true
		cfg.GORMTag.Set("foreignKey", strings.Join(r.FK.FromColumns, ","))
		cfg.GORMTag.Set("references", strings.Join(r.FK.ToColumns, ","))
	case schemagraph.HasOne:
		kind = field.HasOne
		cfg.RelatePointer = true
		cfg.GORMTag.Set("foreignKey", strings.Join(r.FK.FromColumns, ","))
		cfg.GORMTag.Set("references", strings.Join(r.FK.ToColumns, ","))
	case schemagraph.HasMany:
		kind = field.HasMany
		cfg.RelateSlice = true
		cfg.GORMTag.Set("foreignKey", strings.Join(r.FK.FromColumns, ","))
		cfg.GORMTag.Set("references", strings.Join(r.FK.ToColumns, ","))
	case schemagraph.Many2Many:
		kind = field.Many2Many
		cfg.RelateSlice = true
		cfg.GORMTag.Set("many2many", r.Join.Name)
		cfg.GORMTag.Set("foreignKey", strings.Join(r.FK.ToColumns, ","))
		cfg.GORMTag.Set("joinForeignKey", strings.Join(r.FK.FromColumns, ","))
		cfg.GORMTag.Set("references", strings.Join(r.OtherFK.ToColumns, ","))
		cfg.GORMTag.Set("joinReferences", strings.Join(r.OtherFK.FromColumns, ","))
	default:
		panic(fmt.Sprintf("unsupported relation kind %v", r.Kind))
	}
	return relate(kind, r.Name, cfg)
}
