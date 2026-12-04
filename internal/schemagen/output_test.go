package schemagen

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveOutputDefaultLayout(t *testing.T) {
	d, warn, err := ResolveOutput("./model", "entity")
	if err != nil {
		t.Fatal(err)
	}
	if warn != "" {
		t.Fatalf("unexpected warning: %s", warn)
	}
	if d.Root != "model" || d.Entity != filepath.Join("model", "entity") || d.Query != filepath.Join("model", "query") || d.Script != filepath.Join("model", "script") {
		t.Fatalf("got %+v", d)
	}
}

func TestResolveOutputEmptyDefaults(t *testing.T) {
	d, warn, err := ResolveOutput("", "")
	if err != nil || warn != "" {
		t.Fatalf("err=%v warn=%q", err, warn)
	}
	if d.Root != "model" || d.Entity != filepath.Join("model", "entity") {
		t.Fatalf("got %+v", d)
	}
}

func TestResolveOutputDoesNotNestLegacyQueryPath(t *testing.T) {
	for _, in := range []string{"./model/query", "model/query", "model/query/", "./model/query/"} {
		d, warn, err := ResolveOutput(in, "entity")
		if err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if warn == "" || !strings.Contains(warn, "not the query folder") || !strings.Contains(warn, "-o") {
			t.Errorf("%s: expected warning, got %q", in, warn)
		}
		if d.Root != "model" {
			t.Errorf("%s: root=%q, want model (must not nest under query)", in, d.Root)
		}
		if d.Query != filepath.Join("model", "query") || d.Entity != filepath.Join("model", "entity") || d.Script != filepath.Join("model", "script") {
			t.Errorf("%s: got %+v", in, d)
		}
		if strings.Contains(d.Query, filepath.Join("query", "query")) {
			t.Errorf("%s: silently nested query/query: %s", in, d.Query)
		}
	}
}

func TestResolveOutputCustomModelPkg(t *testing.T) {
	d, _, err := ResolveOutput("./model", "models")
	if err != nil {
		t.Fatal(err)
	}
	if d.Entity != filepath.Join("model", "models") || d.Query != filepath.Join("model", "query") {
		t.Fatalf("got %+v", d)
	}
}

func TestCleanModelPkgRejectsReservedAndPaths(t *testing.T) {
	for _, in := range []string{"query", "script", "foo/bar", "../entity", "/tmp/entity"} {
		if _, err := cleanModelPkg(in); err == nil {
			t.Errorf("expected error for %q", in)
		}
	}
}
