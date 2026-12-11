package main

import (
	"bytes"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Feng6611/muster/internal/apply"
	"github.com/Feng6611/muster/internal/scan"
)

type historyFixture struct {
	apply.FS
	tree fstest.MapFS
}

func (f historyFixture) ReadFile(path string) ([]byte, error) {
	return f.tree.ReadFile(strings.TrimPrefix(path, "/"))
}
func (f historyFixture) Lstat(path string) (fs.FileInfo, error) {
	return fs.Stat(f.tree, strings.TrimPrefix(filepath.Clean(path), "/"))
}
func (f historyFixture) EvalSymlinks(path string) (string, error) { return path, nil }

func TestPendingHistoryWarningPreservesJSON(t *testing.T) {
	const id = "12345678901234567890123456789012"
	f := historyFixture{tree: fstest.MapFS{
		"fixture/Library/Application Support/muster/history.jsonl": {Data: []byte(`{"schema":1,"id":"` + id + `","action":"uninstall-unit","status":"pending"}` + "\n")},
	}}
	var out, errout bytes.Buffer
	x := execution{out: &out, err: &errout, engine: apply.Engine{Home: "/fixture", FS: f}}
	if code := runCLI([]string{"history", "--json"}, scan.Config{}, x); code != 0 || !strings.Contains(errout.String(), id) ||
		!strings.Contains(out.String(), `"status":"pending"`) || strings.Contains(out.String(), "interrupted") {
		t.Fatalf("code %d, out %q, err %q", code, out.String(), errout.String())
	}
}
