package internal_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	module   = "github.com/cvrlp/combatkeys/backend/"
	database = "github.com/jackc/pgx"
)

var outsideWorld = []string{"net", "net/http", "os"}

var layers = []struct {
	name     string
	packages []string
}{
	{"rules", []string{"cheat", "content", "engine", "player", "rating"}},
	{"storage and outside services", []string{"account", "captcha", "mail", "store"}},
	{"results", []string{"results"}},
	{"entry points", []string{"admin", "api", "frontdoor", "game", "retention", "visitor"}},
}

func layerOf(name string) int {
	for i, layer := range layers {
		if slices.Contains(layer.packages, name) {
			return i
		}
	}
	return -1
}

func importsByPackage(t *testing.T) map[string][]string {
	t.Helper()
	imports := make(map[string][]string)
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		name, _, _ := strings.Cut(filepath.ToSlash(path), "/")
		for _, spec := range file.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			imports[name] = append(imports[name], imported)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return imports
}

func TestEveryPackageHasALayer(t *testing.T) {
	t.Parallel()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() && layerOf(entry.Name()) < 0 {
			t.Errorf("internal/%s is in no layer: add it to the list in this test", entry.Name())
		}
	}
}

func TestPackagesOnlyUseTheirOwnLayerAndThoseBelow(t *testing.T) {
	t.Parallel()
	for name, imports := range importsByPackage(t) {
		layer := layerOf(name)
		for _, imported := range imports {
			local, isLocal := strings.CutPrefix(imported, module+"internal/")
			if !isLocal {
				continue
			}
			used, _, _ := strings.Cut(local, "/")
			if above := layerOf(used); above > layer {
				t.Errorf("%s (%s) uses %s (%s), which is a layer above it", name, layers[layer].name, used, layers[above].name)
			}
		}
	}
}

func TestEachJobHasOnePlace(t *testing.T) {
	t.Parallel()
	for name, imports := range importsByPackage(t) {
		for _, imported := range imports {
			if name != "store" && strings.HasPrefix(imported, database) {
				t.Errorf("%s uses the database: only store does that", name)
			}
			if name != "results" && imported == module+"internal/cheat" {
				t.Errorf("%s uses the cheat check: only results does that", name)
			}
			library := strings.Contains(imported, ".") && !strings.HasPrefix(imported, module)
			if layerOf(name) == 0 && (library || slices.Contains(outsideWorld, imported)) {
				t.Errorf("%s uses %s: the rules use no libraries, network or files", name, imported)
			}
		}
	}
}
