package schemagraph

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// Driver names the database engine a schema is read from.
type Driver string

const (
	Postgres Driver = "postgres"
	MySQL    Driver = "mysql"
)

// ParseDriver turns a --driver value into a Driver. An empty string returns
// "" so the caller can fall back to DetectDriver.
func ParseDriver(s string) (Driver, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "":
		return "", nil
	case "postgres", "postgresql", "pg", "pgx":
		return Postgres, nil
	case "mysql", "mariadb":
		return MySQL, nil
	}
	return "", fmt.Errorf("unknown driver %q (use postgres or mysql)", s)
}

// go-sql-driver/mysql DSN: [user[:pass]]@proto(addr)/db or [user[:pass]]@/db.
var mysqlDSN = regexp.MustCompile(`^[^@/]*@(\w+\([^)]*\))?/`)

// DetectDriver guesses the engine from the shape of a DSN. It returns ok=false
// when the shape is ambiguous; callers should then default to Postgres.
func DetectDriver(dsn string) (d Driver, ok bool) {
	s := strings.TrimSpace(dsn)
	low := strings.ToLower(s)
	switch {
	case strings.HasPrefix(low, "postgres://"), strings.HasPrefix(low, "postgresql://"):
		return Postgres, true
	case strings.HasPrefix(low, "mysql://"), strings.HasPrefix(low, "mariadb://"):
		return MySQL, true
	}
	if mysqlDSN.MatchString(s) {
		return MySQL, true
	}
	// libpq key=value form: host=... dbname=... user=...
	for _, k := range []string{"host=", "dbname=", "sslmode=", "user=", "port="} {
		if strings.HasPrefix(low, k) || strings.Contains(low, " "+k) {
			return Postgres, true
		}
	}
	return "", false
}

// NormalizeMySQLDSN converts a mysql://user:pass@host:port/db?x=y URL into the
// user:pass@tcp(host:port)/db?x=y form go-sql-driver/mysql expects. Any other
// input is returned unchanged.
func NormalizeMySQLDSN(dsn string) (string, error) {
	low := strings.ToLower(dsn)
	if !strings.HasPrefix(low, "mysql://") && !strings.HasPrefix(low, "mariadb://") {
		return dsn, nil
	}
	u, err := url.Parse(dsn)
	if err != nil {
		return "", fmt.Errorf("invalid mysql:// URL")
	}
	host := u.Host
	if host != "" && u.Port() == "" {
		host += ":3306"
	}
	out := ""
	if u.User != nil {
		out = u.User.Username()
		if p, ok := u.User.Password(); ok {
			out += ":" + p
		}
	}
	out += "@tcp(" + host + ")" + u.EscapedPath()
	if u.RawQuery != "" {
		out += "?" + u.RawQuery
	}
	return out, nil
}
