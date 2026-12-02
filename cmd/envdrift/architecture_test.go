package main

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const modulePrefix = "github.com/envdrift/envdrift"

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("module root (go.mod) not found above %s", dir)
		}
		dir = parent
	}
}

func directProjectImports(t *testing.T, pkgDir string) []string {
	t.Helper()
	entries, err := os.ReadDir(pkgDir)
	if err != nil {
		t.Fatalf("read dir %s: %v", pkgDir, err)
	}
	fset := token.NewFileSet()
	seen := map[string]bool{}
	var imports []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(pkgDir, name), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s/%s: %v", pkgDir, name, err)
		}
		for _, imp := range f.Imports {
			path := strings.Trim(imp.Path.Value, `"`)
			if strings.HasPrefix(path, modulePrefix+"/") && !seen[path] {
				seen[path] = true
				imports = append(imports, path)
			}
		}
	}
	sort.Strings(imports)
	return imports
}

func TestCoreIsDependencyFree(t *testing.T) {
	root := moduleRoot(t)
	got := directProjectImports(t, filepath.Join(root, "internal", "core"))
	if len(got) != 0 {
		t.Fatalf("internal/core must not import any project package; got %v", got)
	}
}

func TestEachAdapterDependsOnlyOnCore(t *testing.T) {
	root := moduleRoot(t)
	for _, name := range []string{"dockercli", "compose", "nodedotenv", "pythondotenv"} {
		got := directProjectImports(t, filepath.Join(root, "internal", "adapters", name))
		for _, imp := range got {
			if imp != modulePrefix+"/internal/core" {
				t.Errorf("adapter %s must depend only on internal/core; also imports %s", name, imp)
			}
		}
		if len(got) == 0 {
			t.Errorf("adapter %s must import internal/core", name)
		}
	}
}
