// Package naming holds the table-name to Go-identifier rules used by ajm-gorm-gen.
// SingularGoName and PluralGoName follow the same inflection + CamelCase approach
// used in potchara-msu/gorm-model-generator (fork of ekobayong/gorm-model-generator).
package naming

import (
	"strings"

	"github.com/iancoleman/strcase"
	"github.com/jinzhu/inflection"
)

// SingularGoName converts a (usually plural) table name into a singular,
// exported Go identifier: departments -> Department, user_roles -> UserRole,
// people -> Person.
func SingularGoName(tableName string) string {
	return strcase.ToCamel(inflection.Singular(tableName))
}

// PluralGoName converts a table name into a plural, exported Go identifier:
// order_items -> OrderItems, person -> People.
func PluralGoName(tableName string) string {
	return strcase.ToCamel(inflection.Plural(inflection.Singular(tableName)))
}

// PluralOfGoName pluralises an identifier that is already CamelCase
// (Employee -> Employees, Person -> People).
func PluralOfGoName(goName string) string {
	return inflection.Plural(goName)
}

// TrimIDSuffix removes a trailing "_id" from a column name and returns the
// remainder; ok is false when the column has no such suffix (or nothing would
// be left).
func TrimIDSuffix(column string) (trimmed string, ok bool) {
	if strings.HasSuffix(column, "_id") && len(column) > len("_id") {
		return strings.TrimSuffix(column, "_id"), true
	}
	return column, false
}

// Camel converts snake_case to CamelCase.
func Camel(s string) string { return strcase.ToCamel(s) }

// Snake converts CamelCase to snake_case.
func Snake(s string) string { return strcase.ToSnake(s) }
