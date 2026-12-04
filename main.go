// Command ajm-gorm-gen reads a Postgres or MySQL schema, builds a relation graph from
// its foreign keys and drives gorm.io/gen to emit singular-named entity
// structs, relation fields and type-safe query structs.
//
//	go run github.com/potchara-msu/ajm-gorm-gen@latest -d "postgres://user@host/db?sslmode=disable" -o ./model
//	go run github.com/potchara-msu/ajm-gorm-gen@latest --driver mysql -d "user@tcp(127.0.0.1:3306)/db?parseTime=True" -o ./model
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/potchara-msu/ajm-gorm-gen/internal/schemagen"
	"github.com/potchara-msu/ajm-gorm-gen/internal/schemagraph"

	"github.com/spf13/cobra"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const dsnEnv = "SCHEMA_GEN_DSN"

type flags struct {
	dsn         string
	driver      string
	out         string
	modelPkg    string
	schema      string
	tables      []string
	noContext   bool
	notNullable bool
	joinModels  bool
	dryRun      bool
	noScript    bool
}

func main() {
	var f flags
	cmd := &cobra.Command{
		Use:   "ajm-gorm-gen",
		Short: "Generate GORM entities, relations and type-safe queries from a Postgres or MySQL schema",
		Long: `ajm-gorm-gen inspects a Postgres or MySQL schema (tables, columns, foreign keys),
builds an in-memory relation graph and calls gorm.io/gen to generate entity
structs (singular names), relation fields and query structs.

The DSN can also be passed through the ` + dsnEnv + ` environment variable, and
the password through PGPASSWORD (Postgres), so it never has to appear on the command line.

Drivers: postgres (default) and mysql (MySQL / MariaDB). --driver is optional when the
DSN is obvious: postgres://... or host=... is Postgres, user:pass@tcp(host:3306)/db is MySQL.`,
		SilenceUsage: true,
		RunE:         func(cmd *cobra.Command, _ []string) error { return run(cmd.Context(), f) },
	}
	cmd.Flags().StringVarP(&f.dsn, "dsn", "d", "", "DSN: postgres://... / key=value, or MySQL user:pass@tcp(host:3306)/db?parseTime=True; default $"+dsnEnv)
	cmd.Flags().StringVar(&f.driver, "driver", "", "database driver: postgres or mysql (default: detected from the DSN, else postgres)")
	cmd.Flags().StringVarP(&f.out, "out", "o", "./model", "model root folder; writes <out>/entity, <out>/query and <out>/script/main.go")
	cmd.Flags().StringVar(&f.modelPkg, "model-pkg", "entity", "entity subfolder name under --out (default entity → ./model/entity)")
	cmd.Flags().StringVar(&f.schema, "schema", "public", "Postgres schema to inspect (ignored for MySQL: the database in the DSN is used)")
	cmd.Flags().StringSliceVarP(&f.tables, "tables", "t", nil, "only these tables (comma separated); default all")
	cmd.Flags().BoolVar(&f.noContext, "without-context", false, "generate the query API without WithContext")
	cmd.Flags().BoolVar(&f.notNullable, "no-nullable-pointers", false, "do not turn NULL-able columns into pointers")
	cmd.Flags().BoolVar(&f.joinModels, "with-join-models", false, "also generate entities for pure join tables")
	cmd.Flags().BoolVar(&f.dryRun, "dry-run", false, "print the inferred graph and exit without generating")
	cmd.Flags().BoolVar(&f.noScript, "no-script", false, "do not write a standalone gorm-gen program to <out>/script/main.go")

	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, f flags) error {
	if f.dsn == "" {
		f.dsn = os.Getenv(dsnEnv)
	}
	if f.dsn == "" {
		return fmt.Errorf("a DSN is required: use -d/--dsn or $%s", dsnEnv)
	}
	if ctx == nil {
		ctx = context.Background()
	}

	drv, err := resolveDriver(f.driver, f.dsn)
	if err != nil {
		return err
	}
	if drv == schemagraph.MySQL {
		if f.dsn, err = schemagraph.NormalizeMySQLDSN(f.dsn); err != nil {
			return err
		}
	}

	var dialector gorm.Dialector
	switch drv {
	case schemagraph.MySQL:
		dialector = mysql.Open(f.dsn)
	default:
		dialector = postgres.Open(f.dsn)
	}
	db, err := gorm.Open(dialector, &gorm.Config{Logger: logger.Default.LogMode(logger.Warn)})
	if err != nil {
		return fmt.Errorf("connect: %w", scrub(err, f.dsn))
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	// gen reads tables through the connection's current schema/database, so
	// pin a single connection.
	sqlDB.SetMaxOpenConns(1)

	ictx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	var raw schemagraph.Raw
	switch drv {
	case schemagraph.MySQL:
		if f.schema != "public" {
			fmt.Fprintln(os.Stderr, "note: --schema is ignored for MySQL; the database named in the DSN is used")
		}
		raw, err = schemagraph.InspectMySQL(ictx, sqlDB)
		f.schema = raw.Schema
	default:
		// Point the connection's search_path at --schema.
		if err := db.Exec(`SELECT set_config('search_path', ?, false)`, f.schema).Error; err != nil {
			return fmt.Errorf("set search_path: %w", err)
		}
		raw, err = schemagraph.InspectPostgres(ictx, sqlDB, f.schema)
	}
	if err != nil {
		return err
	}
	g, err := schemagraph.Build(raw, schemagraph.Options{Tables: f.tables})
	if err != nil {
		return err
	}
	if len(g.Tables) == 0 {
		return fmt.Errorf("no tables found in schema %q", f.schema)
	}
	describe(g)

	dirs, warn, err := schemagen.ResolveOutput(f.out, f.modelPkg)
	if err != nil {
		return err
	}
	if warn != "" {
		fmt.Fprintln(os.Stderr, warn)
	}
	if f.dryRun {
		return nil
	}

	return schemagen.Run(db, g, schemagen.Options{
		Driver:            drv,
		OutPath:           dirs.Root,
		ModelPkg:          f.modelPkg,
		WithoutContext:    f.noContext,
		Nullable:          !f.notNullable,
		IncludeJoinModels: f.joinModels,
		Schema:            f.schema,
		NoScript:          f.noScript,
	})
}

// resolveDriver picks the engine: an explicit --driver wins, then the DSN
// shape, then Postgres.
func resolveDriver(flag, dsn string) (schemagraph.Driver, error) {
	d, err := schemagraph.ParseDriver(flag)
	if err != nil {
		return "", err
	}
	if d != "" {
		return d, nil
	}
	if d, ok := schemagraph.DetectDriver(dsn); ok {
		return d, nil
	}
	return schemagraph.Postgres, nil
}

func describe(g *schemagraph.Graph) {
	fmt.Printf("schema %s: %d tables, %d foreign keys\n", g.Schema, len(g.Tables), len(g.Edges))
	for _, t := range g.Tables {
		tag := ""
		if t.IsJoin {
			tag = "  [join table]"
		}
		fmt.Printf("  %s -> %s%s\n", t.Name, t.GoName, tag)
		for _, r := range t.Relations {
			fmt.Printf("      %-10s %s -> %s\n", r.Kind, r.Name, r.Target.GoName)
		}
	}
	for _, s := range g.Skipped {
		fmt.Println("  skipped:", s)
	}
}

// scrub keeps the DSN (which may hold a password) out of error messages.
func scrub(err error, dsn string) error {
	return fmt.Errorf("%s", strings.ReplaceAll(err.Error(), dsn, "<dsn>"))
}
