package pathwise_test

import (
	"bytes"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// maxLines caps every Go file, tests included. A file that outgrows it is
// doing more than one job and gets split by topic.
const maxLines = 200

// TestGoFilesStaySmallAndFormatted is the repository's quality gate. It runs
// with `go test ./...`, so the pre-commit hook and CI enforce it without any
// extra tool.
func TestGoFilesStaySmallAndFormatted(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); name != "." && strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if lines := bytes.Count(src, []byte("\n")); lines > maxLines {
			t.Errorf("%s: %d lines, the cap is %d: split it by topic", path, lines, maxLines)
		}
		formatted, err := format.Source(src)
		if err != nil {
			t.Errorf("%s: %v", path, err)
		} else if !bytes.Equal(src, formatted) {
			t.Errorf("%s: not gofmt-formatted: run `gofmt -w %s`", path, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
