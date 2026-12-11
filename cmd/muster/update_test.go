package main

import (
	"bufio"
	"bytes"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Feng6611/muster/internal/apply"
	"github.com/Feng6611/muster/internal/run"
	"github.com/Feng6611/muster/internal/scan"
)

type versionFixtureFS struct {
	emptyFS
	historyFixture
}

func (f versionFixtureFS) Stat(p string) (fs.FileInfo, error)    { return f.Lstat(p) }
func (f versionFixtureFS) EvalSymlinks(p string) (string, error) { _, err := f.Stat(p); return p, err }
func (f versionFixtureFS) ReadFile(p string) ([]byte, error)     { return f.historyFixture.ReadFile(p) }
func (f versionFixtureFS) ReadDir(p string) ([]fs.DirEntry, error) {
	return f.tree.ReadDir(strings.TrimPrefix(p, "/"))
}
func (f versionFixtureFS) Mkdir(p string, mode fs.FileMode) error {
	return f.Create(p, nil, mode|fs.ModeDir)
}
func (f versionFixtureFS) Lock(_ string) (func(), error) { return func() {}, nil }
func (f versionFixtureFS) Append(p string, b []byte) error {
	old, _ := f.ReadFile(p)
	return f.Replace(p, old, append(old, b...), 0600)
}
func (f versionFixtureFS) Create(p string, b []byte, mode fs.FileMode) error {
	if _, err := f.Stat(p); err == nil {
		return fs.ErrExist
	}
	f.tree[strings.TrimPrefix(p, "/")] = &fstest.MapFile{Mode: mode, Data: bytes.Clone(b)}
	return nil
}
func (f versionFixtureFS) Replace(p string, old, data []byte, mode fs.FileMode) error {
	got, _ := f.ReadFile(p)
	if !bytes.Equal(got, old) {
		return fs.ErrExist
	}
	f.tree[strings.TrimPrefix(p, "/")] = &fstest.MapFile{Mode: mode, Data: bytes.Clone(data)}
	return nil
}

type fixtureUpdates struct {
	queries int
	writes  [][]string
}

func (r *fixtureUpdates) Run(_ string, args ...string) run.Result {
	switch args[0] {
	case "--prefix":
		return run.Result{Stdout: "/opt/homebrew\n"}
	case "outdated":
		r.queries++
		return run.Result{Stdout: `{"formulae":[{"name":"patch","installed_versions":["1.2.0"],"current_version":"1.2.1"},{"name":"major","installed_versions":["1.2.0"],"current_version":"2.0.0"}],"casks":[]}`}
	case "info":
		return run.Result{Stdout: `{"formulae":[{"name":"patch","tap":"homebrew/core"},{"name":"major","tap":"homebrew/core"}],"casks":[]}`}
	default:
		return run.Result{}
	}
}
func (r *fixtureUpdates) WriteCommand(args []string) run.Result {
	r.writes = append(r.writes, slices.Clone(args))
	return run.Result{}
}

func versionCLI(t *testing.T) (scan.Config, execution, *fixtureUpdates, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	f := versionFixtureFS{historyFixture: historyFixture{tree: fstest.MapFS{
		"fixture": {Mode: fs.ModeDir | 0700}, "opt/homebrew/bin/brew": {Mode: 0755},
	}}}
	r := &fixtureUpdates{}
	out, errout := &bytes.Buffer{}, &bytes.Buffer{}
	cfg := scan.Config{FS: f, Runner: r, Home: "/fixture"}
	x := execution{out: out, err: errout, in: bufio.NewReader(strings.NewReader("y\n")),
		engine: apply.Engine{Home: cfg.Home, FS: f, Writer: r, Now: func() time.Time { return time.Unix(1000, 0) }}}
	return cfg, x, r, out, errout
}

func TestUpgradeApplyDoesNotUpgradeMajorByDefault(t *testing.T) {
	cfg, x, r, out, errout := versionCLI(t)
	if code := runCLI([]string{"upgrade", "--apply", "--yes"}, cfg, x); code != 0 || len(r.writes) != 1 || r.writes[0][3] != "patch" || r.queries != 2 {
		t.Fatalf("code %d, writes %+v queries %d\nout %q\nerr %q", code, r.writes, r.queries, out, errout)
	}
	if code := runCLI([]string{"upgrade", "--apply", "--yes", "--only", "major"}, cfg, x); code != 1 || len(r.writes) != 1 {
		t.Fatalf("major accepted outside tty: code %d, writes %+v", code, r.writes)
	}
	x.tty = true
	if code := runCLI([]string{"upgrade", "--apply", "--only", "major"}, cfg, x); code != 0 || len(r.writes) != 2 || r.writes[1][3] != "major" {
		t.Fatalf("major explicit: code %d, writes %+v", code, r.writes)
	}
}

func TestOutdatedCacheAndRefresh(t *testing.T) {
	cfg, x, r, out, errout := versionCLI(t)
	for i, args := range [][]string{{"outdated", "--json"}, {"outdated", "--json"}, {"outdated", "--json", "--refresh"}} {
		out.Reset()
		if code := runCLI(args, cfg, x); code != 0 || r.queries != []int{1, 1, 2}[i] || !strings.Contains(out.String(), `"scan_status":"complete"`) {
			t.Fatalf("case %d code %d queries %d out %q err %q", i, code, r.queries, out, errout)
		}
	}
	if len(r.writes) != 0 {
		t.Fatal(r.writes)
	}
	cached := filepath.Join(cfg.Home, "Library", "Caches", "muster", "outdated.json")
	if _, err := cfg.FS.Stat(cached); err != nil {
		t.Fatal(err)
	}
}
