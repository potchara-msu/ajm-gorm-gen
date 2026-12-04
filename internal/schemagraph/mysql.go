package schemagraph

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
)

// InspectMySQL reads tables, columns, primary/unique keys and foreign keys of
// the connection's current database (DATABASE()) from information_schema.
// It mirrors InspectPostgres: every nullable catalog column is scanned into a
// sql.Null* type so NULL defaults (column_default) never break the scan.
//
// The DSN must name a database (user:pass@tcp(host:3306)/db). In MySQL a
// "schema" and a "database" are the same thing, so the returned Raw.Schema is
// the database name.
func InspectMySQL(ctx context.Context, db *sql.DB) (Raw, error) {
	var dbName sql.NullString
	if err := db.QueryRowContext(ctx, `SELECT DATABASE()`).Scan(&dbName); err != nil {
		return Raw{}, fmt.Errorf("read current database: %w", err)
	}
	if !dbName.Valid || dbName.String == "" {
		return Raw{}, fmt.Errorf("the MySQL DSN does not select a database; use user:pass@tcp(host:3306)/dbname")
	}
	raw := Raw{Schema: dbName.String}

	// 1. tables (base tables only; views are not entities)
	rows, err := db.QueryContext(ctx, `
		SELECT table_name
		FROM information_schema.tables
		WHERE table_schema = DATABASE() AND table_type = 'BASE TABLE'
		ORDER BY table_name`)
	if err != nil {
		return raw, fmt.Errorf("list tables: %w", err)
	}
	for rows.Next() {
		var name sql.NullString
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return raw, fmt.Errorf("scan tables: %w", err)
		}
		if name.Valid {
			raw.Tables = append(raw.Tables, RawTable{Name: name.String})
		}
	}
	if err := closeRows(rows); err != nil {
		return raw, err
	}
	byName := map[string]*RawTable{}
	for i := range raw.Tables {
		byName[raw.Tables[i].Name] = &raw.Tables[i]
	}

	// 2. columns. column_default is NULL for "no default" and for
	// "DEFAULT NULL"; scanning into sql.NullString handles both.
	rows, err = db.QueryContext(ctx, `
		SELECT table_name, column_name, data_type, is_nullable, column_default, ordinal_position
		FROM information_schema.columns
		WHERE table_schema = DATABASE()
		ORDER BY table_name, ordinal_position`)
	if err != nil {
		return raw, fmt.Errorf("list columns: %w", err)
	}
	for rows.Next() {
		var table, col, dataType, nullable, def sql.NullString
		var pos sql.NullInt64
		if err := rows.Scan(&table, &col, &dataType, &nullable, &def, &pos); err != nil {
			rows.Close()
			return raw, fmt.Errorf("scan columns: %w", err)
		}
		t := byName[table.String]
		if t == nil {
			continue // a view column
		}
		c := Column{
			Name:     col.String,
			DataType: dataType.String,
			Nullable: nullable.String == "YES",
			Position: int(pos.Int64),
		}
		if def.Valid {
			d := def.String
			c.Default = &d
		}
		t.Columns = append(t.Columns, c)
	}
	if err := closeRows(rows); err != nil {
		return raw, err
	}

	// 3. primary keys and unique constraints. MySQL names the primary key
	// constraint "PRIMARY"; every UNIQUE index also appears as a constraint.
	rows, err = db.QueryContext(ctx, `
		SELECT tc.table_name, tc.constraint_name, tc.constraint_type, kcu.column_name
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
		  ON  kcu.constraint_schema = tc.constraint_schema
		  AND kcu.constraint_name   = tc.constraint_name
		  AND kcu.table_schema      = tc.table_schema
		  AND kcu.table_name        = tc.table_name
		WHERE tc.table_schema = DATABASE() AND tc.constraint_type IN ('PRIMARY KEY', 'UNIQUE')
		ORDER BY tc.table_name, tc.constraint_name, kcu.ordinal_position`)
	if err != nil {
		return raw, fmt.Errorf("list keys: %w", err)
	}
	type ukey struct{ table, name string }
	uniques := map[ukey][]string{}
	var uorder []ukey
	for rows.Next() {
		var table, cname, ctype, col sql.NullString
		if err := rows.Scan(&table, &cname, &ctype, &col); err != nil {
			rows.Close()
			return raw, fmt.Errorf("scan keys: %w", err)
		}
		t := byName[table.String]
		if t == nil {
			continue
		}
		if ctype.String == "PRIMARY KEY" {
			t.PrimaryKey = append(t.PrimaryKey, col.String)
			continue
		}
		k := ukey{table.String, cname.String}
		if _, seen := uniques[k]; !seen {
			uorder = append(uorder, k)
		}
		uniques[k] = append(uniques[k], col.String)
	}
	if err := closeRows(rows); err != nil {
		return raw, err
	}
	for _, k := range uorder {
		t := byName[k.table]
		t.Uniques = append(t.Uniques, uniques[k])
	}

	// 4. foreign keys. MySQL's key_column_usage carries the referenced
	// table/column directly; referential_constraints confirms the row is a
	// real FK constraint.
	rows, err = db.QueryContext(ctx, `
		SELECT kcu.table_name, kcu.constraint_name, kcu.column_name,
		       kcu.referenced_table_schema, kcu.referenced_table_name, kcu.referenced_column_name
		FROM information_schema.key_column_usage kcu
		JOIN information_schema.referential_constraints rc
		  ON  rc.constraint_schema = kcu.constraint_schema
		  AND rc.constraint_name   = kcu.constraint_name
		  AND rc.table_name        = kcu.table_name
		WHERE kcu.table_schema = DATABASE() AND kcu.referenced_table_name IS NOT NULL
		ORDER BY kcu.table_name, kcu.constraint_name, kcu.ordinal_position`)
	if err != nil {
		return raw, fmt.Errorf("list foreign keys: %w", err)
	}
	fks := map[ukey]*RawForeignKey{}
	var forder []ukey
	for rows.Next() {
		var table, cname, col, refSchema, refTable, refCol sql.NullString
		if err := rows.Scan(&table, &cname, &col, &refSchema, &refTable, &refCol); err != nil {
			rows.Close()
			return raw, fmt.Errorf("scan foreign keys: %w", err)
		}
		k := ukey{table.String, cname.String}
		fk := fks[k]
		if fk == nil {
			fk = &RawForeignKey{Name: cname.String, Table: table.String, RefSchema: refSchema.String, RefTable: refTable.String}
			fks[k] = fk
			forder = append(forder, k)
		}
		fk.Columns = append(fk.Columns, col.String)
		fk.RefColumns = append(fk.RefColumns, refCol.String)
	}
	if err := closeRows(rows); err != nil {
		return raw, err
	}
	for _, k := range forder {
		raw.ForeignKeys = append(raw.ForeignKeys, *fks[k])
	}
	sort.SliceStable(raw.ForeignKeys, func(i, j int) bool {
		a, b := raw.ForeignKeys[i], raw.ForeignKeys[j]
		if a.Table != b.Table {
			return a.Table < b.Table
		}
		return a.Name < b.Name
	})
	return raw, nil
}
