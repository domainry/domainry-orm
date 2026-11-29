package sqlhost

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestORMRemainsAHostObservedLibrary(t *testing.T) {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve observability contract test path")
	}
	root := filepath.Dir(filepath.Dir(currentFile))
	forbidden := []string{
		"net/http",
		"go.opentelemetry.io/",
		"github.com/prometheus/",
		"github.com/domainry/domainry-foundation/telemetry",
		"github.com/domainry/domainry-monitoring",
	}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			switch entry.Name() {
			case ".git", "__ext__":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		parsed, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if parseErr != nil {
			return parseErr
		}
		for _, imported := range parsed.Imports {
			value, unquoteErr := strconv.Unquote(imported.Path.Value)
			if unquoteErr != nil {
				return unquoteErr
			}
			for _, prefix := range forbidden {
				if value == prefix || strings.HasPrefix(value, prefix) {
					relative, _ := filepath.Rel(root, path)
					t.Errorf("ORM must be observed through the host SQL boundary, not import %q in %s", value, filepath.ToSlash(relative))
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
