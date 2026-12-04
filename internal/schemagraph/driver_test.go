package schemagraph

import "testing"

func TestDetectDriver(t *testing.T) {
	cases := []struct {
		dsn  string
		want Driver
		ok   bool
	}{
		{"postgres://u@h/db?sslmode=disable", Postgres, true},
		{"postgresql://u:p@h:5432/db", Postgres, true},
		{"host=/tmp port=5432 dbname=x user=u", Postgres, true},
		{"user=u password=p host=h dbname=d", Postgres, true},
		{"u:p@tcp(127.0.0.1:3306)/db?charset=utf8mb4&parseTime=True&loc=Local", MySQL, true},
		{"u@tcp(h)/db", MySQL, true},
		{"u:p@unix(/tmp/mysql.sock)/db", MySQL, true},
		{"u:p@/db", MySQL, true},
		{"mysql://u:p@h/db", MySQL, true},
		{"", "", false},
		{"something-odd", "", false},
	}
	for _, c := range cases {
		got, ok := DetectDriver(c.dsn)
		if got != c.want || ok != c.ok {
			t.Errorf("DetectDriver(%q) = %q,%v want %q,%v", c.dsn, got, ok, c.want, c.ok)
		}
	}
}

func TestParseDriver(t *testing.T) {
	for in, want := range map[string]Driver{"": "", "postgres": Postgres, "PostgreSQL": Postgres, "mysql": MySQL, "mariadb": MySQL} {
		got, err := ParseDriver(in)
		if err != nil || got != want {
			t.Errorf("ParseDriver(%q) = %q,%v want %q", in, got, err, want)
		}
	}
	if _, err := ParseDriver("oracle"); err == nil {
		t.Error("expected error for unknown driver")
	}
}

func TestNormalizeMySQLDSN(t *testing.T) {
	got, err := NormalizeMySQLDSN("mysql://u:p%40ss@db.local/app?parseTime=True")
	if err != nil || got != "u:p@ss@tcp(db.local:3306)/app?parseTime=True" {
		t.Errorf("got %q, %v", got, err)
	}
	same := "u:p@tcp(h:3306)/db"
	if got, _ := NormalizeMySQLDSN(same); got != same {
		t.Errorf("native DSN changed: %q", got)
	}
}
