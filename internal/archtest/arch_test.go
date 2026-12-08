// Package archtest holds architecture tests: they check which packages of the
// project may import which, based on the layout described in ARCHITECTURE.md.
// It contains no production code.
//
// When you add a module under internal/, register it in allowedModuleImports.
// When you add an allowed dependency between modules, add it there too and say
// why in the commit message.
package archtest

import (
	"bufio"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// allowedModuleImports lists, for every module under internal/, the other
// modules it may import. A module not listed here is a test failure, so a new
// module cannot appear without a conscious decision about its dependencies.
var allowedModuleImports = map[string][]string{
	"catalog":  {},
	"content":  {},
	"practice": {"catalog"},
	"accounts": {},
	"sqlite":   {},
	"web":      {"catalog", "content", "practice", "accounts"},
}

// transportFree are modules with application logic and persistence. They must
// not know about HTTP or templ: handlers and templates live in web.
var transportFree = []string{"catalog", "content", "practice", "accounts", "sqlite"}

var transportImports = []string{
	"net/http",
	"github.com/a-h/templ",
}

const sqliteDriver = "modernc.org/sqlite"

const repoRoot = "../.."

type listedPackage struct {
	ImportPath string
	Imports    []string
}

// loadPackages reads the imports of the production (non-test) Go files of the
// whole module. It parses the files itself instead of running `go list`, so
// that `go test` sees them as inputs and does not serve a stale cached result
// after an import changes.
func loadPackages(t *testing.T) (modulePath string, pkgs []listedPackage) {
	t.Helper()

	modulePath = readModulePath(t, filepath.Join(repoRoot, "go.mod"))
	importsByDir := map[string]map[string]bool{}
	fset := token.NewFileSet()

	err := filepath.WalkDir(repoRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if p != repoRoot && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") ||
				name == "vendor" || name == "testdata" || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, p, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		dir := filepath.Dir(p)
		if importsByDir[dir] == nil {
			importsByDir[dir] = map[string]bool{}
		}
		for _, spec := range file.Imports {
			imp, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			importsByDir[dir][imp] = true
		}
		return nil
	})
	if err != nil {
		t.Fatalf("read project sources: %v", err)
	}

	for dir, set := range importsByDir {
		rel, err := filepath.Rel(repoRoot, dir)
		if err != nil {
			t.Fatalf("relative path of %s: %v", dir, err)
		}
		importPath := modulePath
		if rel != "." {
			importPath = path.Join(modulePath, filepath.ToSlash(rel))
		}
		pkg := listedPackage{ImportPath: importPath}
		for imp := range set {
			pkg.Imports = append(pkg.Imports, imp)
		}
		sort.Strings(pkg.Imports)
		pkgs = append(pkgs, pkg)
	}
	if len(pkgs) == 0 {
		t.Fatal("no Go packages found; is repoRoot correct?")
	}
	return modulePath, pkgs
}

func readModulePath(t *testing.T, goMod string) string {
	t.Helper()
	f, err := os.Open(goMod)
	if err != nil {
		t.Fatalf("open go.mod: %v", err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), "module "); ok {
			return strings.Trim(strings.TrimSpace(rest), `"`)
		}
	}
	t.Fatal("go.mod has no module line")
	return ""
}

// moduleOf returns the module under internal/ that owns the import path,
// for example "practice" for "<mod>/internal/practice/grading".
func moduleOf(importPath, modulePath string) (string, bool) {
	rest, ok := strings.CutPrefix(importPath, modulePath+"/internal/")
	if !ok {
		return "", false
	}
	name, _, _ := strings.Cut(rest, "/")
	return name, true
}

func isImportOf(imported, path string) bool {
	return imported == path || strings.HasPrefix(imported, path+"/")
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func report(t *testing.T, violations []string) {
	t.Helper()
	sort.Strings(violations)
	for _, v := range violations {
		t.Error(v)
	}
}

func TestEveryInternalPackageBelongsToARegisteredModule(t *testing.T) {
	modulePath, pkgs := loadPackages(t)

	var violations []string
	for _, p := range pkgs {
		name, ok := moduleOf(p.ImportPath, modulePath)
		if !ok || name == "archtest" {
			continue
		}
		if _, known := allowedModuleImports[name]; !known {
			violations = append(violations,
				p.ImportPath+": module "+name+" is not registered in allowedModuleImports")
		}
	}
	report(t, violations)
}

func TestModulesImportOnlyAllowedModules(t *testing.T) {
	modulePath, pkgs := loadPackages(t)

	var violations []string
	for _, p := range pkgs {
		from, ok := moduleOf(p.ImportPath, modulePath)
		if !ok {
			continue
		}
		allowed, known := allowedModuleImports[from]
		if !known {
			continue // reported by the registration test
		}
		for _, imp := range p.Imports {
			to, ok := moduleOf(imp, modulePath)
			if !ok || to == from {
				continue
			}
			if !contains(allowed, to) {
				violations = append(violations,
					p.ImportPath+" must not import "+imp+" (module "+from+" -> "+to+")")
			}
		}
	}
	report(t, violations)
}

func TestOnlyMainPackageImportsCmd(t *testing.T) {
	modulePath, pkgs := loadPackages(t)

	cmdPrefix := modulePath + "/cmd/"
	var violations []string
	for _, p := range pkgs {
		for _, imp := range p.Imports {
			if strings.HasPrefix(imp, cmdPrefix) {
				violations = append(violations, p.ImportPath+" must not import "+imp)
			}
		}
	}
	report(t, violations)
}

func TestApplicationModulesDoNotKnowAboutHTTPOrTemplates(t *testing.T) {
	modulePath, pkgs := loadPackages(t)

	var violations []string
	for _, p := range pkgs {
		name, ok := moduleOf(p.ImportPath, modulePath)
		if !ok || !contains(transportFree, name) {
			continue
		}
		for _, imp := range p.Imports {
			for _, forbidden := range transportImports {
				if isImportOf(imp, forbidden) {
					violations = append(violations,
						p.ImportPath+" must not import "+imp+": HTTP and templates belong to web")
				}
			}
		}
	}
	report(t, violations)
}

func TestOnlySqliteModuleImportsTheDriver(t *testing.T) {
	modulePath, pkgs := loadPackages(t)

	var violations []string
	for _, p := range pkgs {
		name, _ := moduleOf(p.ImportPath, modulePath)
		if name == "sqlite" {
			continue
		}
		for _, imp := range p.Imports {
			if isImportOf(imp, sqliteDriver) {
				violations = append(violations,
					p.ImportPath+" must not import the driver "+imp+"; use internal/sqlite")
			}
		}
	}
	report(t, violations)
}
