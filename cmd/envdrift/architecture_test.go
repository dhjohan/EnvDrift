package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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

type layerEdge struct {
	pkg     string
	allowed []string
	mustUse string
}

var layerEdges = []layerEdge{
	{pkg: "cmd/envdrift", allowed: []string{"internal/cli"}},
	{pkg: "internal/cli", allowed: []string{
		"internal/adapters/compose", "internal/adapters/dockercli",
		"internal/adapters/nodedotenv", "internal/adapters/pythondotenv",
		"internal/compare", "internal/core", "internal/input",
		"internal/report", "internal/version", "profiles",
	}},
	{pkg: "internal/report", allowed: []string{"internal/core"}},
	{pkg: "internal/compare", allowed: []string{"internal/core"}},
	{pkg: "internal/adapters/dockercli", allowed: []string{"internal/core"}, mustUse: "internal/core"},
	{pkg: "internal/adapters/compose", allowed: []string{"internal/core"}, mustUse: "internal/core"},
	{pkg: "internal/adapters/nodedotenv", allowed: []string{"internal/core"}, mustUse: "internal/core"},
	{pkg: "internal/adapters/pythondotenv", allowed: []string{"internal/core"}, mustUse: "internal/core"},
	{pkg: "internal/core"},
	{pkg: "internal/input"},
	{pkg: "internal/version"},
	{pkg: "profiles"},
}

func TestLayerBoundaries(t *testing.T) {
	root := moduleRoot(t)
	for _, edge := range layerEdges {
		got := directProjectImports(t, filepath.Join(root, filepath.FromSlash(edge.pkg)))
		imports := make([]string, 0, len(got))
		for _, imp := range got {
			imports = append(imports, strings.TrimPrefix(imp, modulePrefix+"/"))
		}
		for _, imp := range imports {
			if slices.Contains(edge.allowed, imp) {
				continue
			}
			if len(edge.allowed) == 0 {
				t.Errorf("%s must stay dependency-free but imports %s; keep shared contracts in internal/core and pure leaves on the standard library (see docs/architecture.md).", edge.pkg, imp)
				continue
			}
			t.Errorf("%s must import only %v but also imports %s; dependencies flow downward, so move shared contracts into internal/core rather than importing a sibling layer (see docs/architecture.md).", edge.pkg, edge.allowed, imp)
		}
		if edge.mustUse != "" && !slices.Contains(imports, edge.mustUse) {
			t.Errorf("%s must import %s to stay wired to the shared contracts; it currently imports %v (see docs/architecture.md).", edge.pkg, edge.mustUse, imports)
		}
	}
}

func walkProductionGoFiles(t *testing.T, root string, fn func(string, []byte)) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "oracle", ".git", "vendor", "node_modules", ".venv", "__pycache__":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		src, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		fn(path, src)
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
}

var bannedTimingIdents = map[string]bool{
	"Sleep":     true,
	"After":     true,
	"Tick":      true,
	"NewTimer":  true,
	"NewTicker": true,
	"NewClock":  true,
}

func TestNoTimingSynchronizationHacks(t *testing.T) {
	root := moduleRoot(t)
	walkProductionGoFiles(t, root, func(path string, src []byte) {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, src, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if ok && id.Name == "time" && bannedTimingIdents[sel.Sel.Name] {
				t.Errorf("%s: uses time.%s; do not synchronize with sleeps or timers. Remove the delay and make the flow deterministic and state-driven; EnvDrift is single-threaded and hermetic (see ADR-0003).", fset.Position(sel.Pos()), sel.Sel.Name)
			}
			return true
		})
	})
}

var bannedFootgunImports = map[string]string{
	"database/sql": "do not call raw database/sql; EnvDrift has no database layer (see ADR-0003).",
	"net":          "do not import net; EnvDrift is hermetic and performs no network I/O (see ADR-0003).",
	"net/http":     "do not import net/http; EnvDrift is hermetic and performs no network I/O (see ADR-0003).",
	"os/exec":      "do not shell out via os/exec; EnvDrift is hermetic and never executes external processes (see ADR-0003).",
}

func TestNoQuarantinedFootguns(t *testing.T) {
	root := moduleRoot(t)
	walkProductionGoFiles(t, root, func(path string, src []byte) {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, src, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		for _, imp := range f.Imports {
			impPath := strings.Trim(imp.Path.Value, `"`)
			if msg, bad := bannedFootgunImports[impPath]; bad {
				t.Errorf("%s: imports %q; %s", fset.Position(imp.Pos()), impPath, msg)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.GoStmt:
				t.Errorf("%s: spawns a raw goroutine (go f()); EnvDrift is single-threaded and hermetic (see ADR-0003).", fset.Position(node.Pos()))
			case *ast.SelectorExpr:
				id, ok := node.X.(*ast.Ident)
				if ok && id.Name == "context" && (node.Sel.Name == "Background" || node.Sel.Name == "TODO") {
					t.Errorf("%s: uses context.%s; do not mint root contexts here. EnvDrift is synchronous and hermetic (see ADR-0003).", fset.Position(node.Pos()), node.Sel.Name)
				}
			}
			return true
		})
	})
}

var todoMarker = regexp.MustCompile(`(?i)\b(TODO|FIXME|HACK|XXX)\b`)

func isDirectiveComment(text string) bool {
	t := strings.TrimSpace(text)
	switch {
	case strings.HasPrefix(t, "//go:"):
		return true
	case strings.HasPrefix(t, "// +build"):
		return true
	case strings.HasPrefix(t, "//line "):
		return true
	case strings.HasPrefix(t, "//export "):
		return true
	default:
		return false
	}
}

func TestNoNonDirectiveComments(t *testing.T) {
	root := moduleRoot(t)
	walkProductionGoFiles(t, root, func(path string, src []byte) {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		for _, group := range f.Comments {
			for _, c := range group.List {
				text := strings.TrimSpace(c.Text)
				if isDirectiveComment(text) {
					continue
				}
				pos := fset.Position(c.Pos())
				if todoMarker.MatchString(text) {
					t.Errorf("%s: TODO/FIXME/HACK marker %q; resolve it now or convert it into an issue/roadmap entry, and do not leave excuse TODOs in source (see AGENTS.md).", pos, truncateComment(text))
					continue
				}
				t.Errorf("%s: non-directive comment %q; keep source comment-free and move rationale to docs/ (see AGENTS.md no-comments rule).", pos, truncateComment(text))
			}
		}
	})
}

func truncateComment(s string) string {
	if len(s) > 80 {
		return s[:77] + "..."
	}
	return s
}
