package schemagen

import (
	"fmt"
	"path/filepath"
	"strings"
)

const (
	// DefaultOut is the default model root folder passed to -o.
	DefaultOut = "./model"
	// DefaultModelPkg is the default entity subfolder name under the model root.
	DefaultModelPkg = "entity"
	// QueryDirName is the fixed query subfolder name under the model root.
	QueryDirName = "query"
	// ScriptDirName is the fixed script subfolder name under the model root.
	ScriptDirName = "script"
)

// OutputDirs are the concrete folders derived from -o and --model-pkg.
type OutputDirs struct {
	// Root is the model root (-o after any /query unwrap).
	Root string
	// Query is <root>/query, passed to gorm.io/gen as OutPath.
	Query string
	// Entity is <root>/<model-pkg>, passed to gorm.io/gen as ModelPkgPath.
	Entity string
	// Script is <root>/script, where main.go is written.
	Script string
}

// ResolveOutput maps the user-facing -o / --model-pkg flags to output folders.
//
// -o is the model root (default ./model). Files go to <root>/<model-pkg>,
// <root>/query and <root>/script. If -o ends in a path segment named "query"
// (the old meaning of -o), it is not used as the root — that would nest
// query/query. Instead the parent folder is used and a warning is returned
// so the caller can print it.
func ResolveOutput(out, modelPkg string) (OutputDirs, string, error) {
	if strings.TrimSpace(out) == "" {
		out = DefaultOut
	}
	root := filepath.Clean(out)
	var warning string
	if base := filepath.Base(root); strings.EqualFold(base, QueryDirName) {
		parent := filepath.Dir(root)
		display := parent
		if strings.HasPrefix(filepath.ToSlash(out), "./") && parent != "." && !filepath.IsAbs(parent) {
			display = "./" + parent
		}
		warning = fmt.Sprintf("warning: -o is the model root (default %s), not the query folder; using %s. Pass -o %s to silence this.", DefaultOut, display, display)
		root = parent
	}
	if root == "." || root == string(filepath.Separator) {
		// -o query (parent ".") or -o /query (parent "/") is still a valid root.
	}

	pkg, err := cleanModelPkg(modelPkg)
	if err != nil {
		return OutputDirs{}, warning, err
	}
	return OutputDirs{
		Root:   root,
		Query:  filepath.Join(root, QueryDirName),
		Entity: filepath.Join(root, pkg),
		Script: filepath.Join(root, ScriptDirName),
	}, warning, nil
}

func cleanModelPkg(modelPkg string) (string, error) {
	if strings.TrimSpace(modelPkg) == "" {
		return DefaultModelPkg, nil
	}
	pkg := filepath.Clean(modelPkg)
	if pkg == "." || pkg == ".." || filepath.IsAbs(pkg) || strings.Contains(pkg, string(filepath.Separator)) {
		return "", fmt.Errorf("--model-pkg must be a single folder name under -o, got %q", modelPkg)
	}
	if strings.EqualFold(pkg, QueryDirName) || strings.EqualFold(pkg, ScriptDirName) {
		return "", fmt.Errorf("--model-pkg %q conflicts with the reserved %s/ and %s/ folders", pkg, QueryDirName, ScriptDirName)
	}
	return pkg, nil
}
