package schemagraph

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
)

// InspectPostgres reads tables, columns, primary/unique keys and foreign keys
// of one schema from information_schema. Every nullable catalog column is
// scanned into a sql.Null* type, so tables without defaults, comments or
// referenced columns never break the scan.
func InspectPostgres(ctx context.Context, db *sql.DB, schemaName string) (Raw, error) {
	raw := Raw{Schema: schemaName}

	// 1. tables (base tables only; views are not entities)
	rows, err := db.QueryContext(ctx, `
		SELECT table_name
		FROM information_schema.tables
		WHERE table_schema = $1 AND table_type = 'BASE TABLE'
		ORDER BY table_name`, schemaName)
	if err != nil {
		return raw, fmt.Errorf("list tables: %w", err)
	}
	byName := map[string]*RawTable{}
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
	for i := range raw.Tables {
		byName[raw.Tables[i].Name] = &raw.Tables[i]
	}

	// 2. columns
	rows, err = db.QueryContext(ctx, `
		SELECT table_name, column_name, data_type, is_nullable, column_default, ordinal_position
		FROM information_schema.columns
		WHERE table_schema = $1
		ORDER BY table_name, ordinal_position`, schemaName)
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

	// 3. primary keys and unique constraints
	rows, err = db.QueryContext(ctx, `
		SELECT tc.table_name, tc.constraint_name, tc.constraint_type, kcu.column_name
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
		  ON  kcu.constraint_schema = tc.constraint_schema
		  AND kcu.constraint_name   = tc.constraint_name
		  AND kcu.table_schema      = tc.table_schema
		  AND kcu.table_name        = tc.table_name
		WHERE tc.table_schema = $1 AND tc.constraint_type IN ('PRIMARY KEY', 'UNIQUE')
		ORDER BY tc.table_name, tc.constraint_name, kcu.ordinal_position`, schemaName)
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

	// 4. foreign keys, with position-matched referenced columns
	rows, err = db.QueryContext(ctx, `
		SELECT tc.table_name, tc.constraint_name,
		       kcu.column_name,
		       kcu2.table_schema, kcu2.table_name, kcu2.column_name
		FROM information_schema.table_constraints tc
		JOIN information_schema.referential_constraints rc
		  ON  rc.constraint_schema = tc.constraint_schema
		  AND rc.constraint_name   = tc.constraint_name
		JOIN information_schema.key_column_usage kcu
		  ON  kcu.constraint_schema = tc.constraint_schema
		  AND kcu.constraint_name   = tc.constraint_name
		  AND kcu.table_schema      = tc.table_schema
		  AND kcu.table_name        = tc.table_name
		JOIN information_schema.key_column_usage kcu2
		  ON  kcu2.constraint_schema = rc.unique_constraint_schema
		  AND kcu2.constraint_name   = rc.unique_constraint_name
		  AND kcu2.ordinal_position  = kcu.position_in_unique_constraint
		WHERE tc.table_schema = $1 AND tc.constraint_type = 'FOREIGN KEY'
		ORDER BY tc.table_name, tc.constraint_name, kcu.ordinal_position`, schemaName)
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

func closeRows(rows *sql.Rows) error {
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	return rows.Close()
}
