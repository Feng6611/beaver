package apply

import (
	"bytes"
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/Feng6611/muster/internal/model"
	"github.com/Feng6611/muster/internal/rules"
	"github.com/Feng6611/muster/internal/run"
	"github.com/Feng6611/muster/internal/scan"
)

type fakeFile struct {
	name  string
	mode  fs.FileMode
	body  []byte
	inode uint64
}

func (f fakeFile) Name() string       { return f.name }
func (f fakeFile) Size() int64        { return int64(len(f.body)) }
func (f fakeFile) Mode() fs.FileMode  { return f.mode }
func (f fakeFile) ModTime() time.Time { return time.Time{} }
func (f fakeFile) IsDir() bool        { return f.mode.IsDir() }
func (f fakeFile) Sys() any           { return &syscall.Stat_t{Ino: f.inode, Nlink: 1} }

type fixtureFS struct {
	scan.FS
	entries map[string]fakeFile
}

func (f fixtureFS) Lstat(p string) (fs.FileInfo, error) {
	file, ok := f.entries[p]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return file, nil
}
func (f fixtureFS) Stat(p string) (fs.FileInfo, error)    { return f.Lstat(p) }
func (f fixtureFS) EvalSymlinks(p string) (string, error) { _, err := f.Lstat(p); return p, err }
func (f fixtureFS) ReadFile(p string) ([]byte, error) {
	if file, ok := f.entries[p]; ok {
		return bytes.Clone(file.body), nil
	}
	return nil, fs.ErrNotExist
}
func (f fixtureFS) Mkdir(p string, m fs.FileMode) error { return f.Create(p, nil, m|fs.ModeDir) }
func (f fixtureFS) Lock(_ string) (func(), error)       { return func() {}, nil }
func (f fixtureFS) Append(p string, b []byte) error {
	file := f.entries[p]
	file.body = append(file.body, b...)
	f.entries[p] = file
	return nil
}
func (f fixtureFS) Create(p string, b []byte, m fs.FileMode) error {
	if _, ok := f.entries[p]; ok {
		return fs.ErrExist
	}
	f.entries[p] = fakeFile{filepath.Base(p), m, bytes.Clone(b), uint64(len(f.entries) + 1)}
	return nil
}
func (f fixtureFS) Replace(p string, expected, data []byte, mode fs.FileMode) error {
	file, ok := f.entries[p]
	if !ok || !bytes.Equal(file.body, expected) {
		return fs.ErrExist
	}
	file.body, file.mode = bytes.Clone(data), mode
	f.entries[p] = file
	return nil
}
func (f fixtureFS) Move(old, new string) error {
	if _, ok := f.entries[new]; ok {
		return fs.ErrExist
	}
	entry, ok := f.entries[old]
	if !ok {
		return fs.ErrNotExist
	}
	f.entries[new] = entry
	delete(f.entries, old)
	return nil
}

type fixtureWriter func([]string) run.Result

func (w fixtureWriter) WriteCommand(args []string) run.Result { return w(args) }

type fixtureRunner func(string, ...string) run.Result

func (w fixtureRunner) Run(n string, args ...string) run.Result { return w(n, args...) }

func fixtureEngine(t *testing.T) (Engine, fixtureFS) {
	t.Helper()
	f := fixtureFS{entries: map[string]fakeFile{}}
	if err := f.Mkdir("/fixture", 0700); err != nil {
		t.Fatal(err)
	}
	return Engine{Home: "/fixture", FS: f, Now: func() time.Time { return time.Unix(1000, 0) }}, f
}

func stable(a model.Action, m Managers) Refresh {
	return func(model.Action) (model.Action, Managers, error) { return a, m, nil }
}

func TestRevalidationPrecedesManagerAndDurablePending(t *testing.T) {
	e, _ := fixtureEngine(t)
	const brew = "/opt/homebrew/bin/brew"
	count := 0
	e.Writer = fixtureWriter(func(_ []string) run.Result {
		count++
		r, err := e.History()
		if err != nil || len(r) != 1 || r[0].Status != "pending" {
			t.Fatalf("pending: %+v %v", r, err)
		}
		return run.Result{}
	})
	a := model.Action{UnitID: "formula", Action: "uninstall-unit", Argv: []string{brew, "uninstall", "--formula", "foo"}}
	b := a
	b.Evidence = "changed"
	m := Managers{Brew: brew}
	if _, err := e.Apply(a, nil, stable(b, m)); !errors.Is(err, ErrChanged) || count != 0 {
		t.Fatalf("drift: %d %v", count, err)
	}
	if _, err := e.Apply(a, nil, stable(a, m)); err != nil || count != 1 {
		t.Fatalf("apply: %d %v", count, err)
	}
	records, err := e.History()
	if err != nil || len(records) != 1 || records[0].Status != "done" {
		t.Fatalf("history: %+v %v", records, err)
	}
}

func rcFixture(t *testing.T, regression bool) (Engine, fixtureFS, model.Action, []byte) {
	t.Helper()
	e, f := fixtureEngine(t)
	path, dir := "/fixture/.zshrc", "/missing"
	line := `export PATH="$PATH:/missing"`
	body := []byte(line + "\n")
	if err := f.Create(path, body, 0640); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"/usr", "/usr/bin", "/bin"} {
		_ = f.Mkdir(d, 0755)
	}
	probes := 0
	e.Reader = fixtureRunner(func(name string, args ...string) run.Result {
		probes++
		if name != "zsh" || len(args) != 4 || args[3] != "[" {
			t.Fatalf("probe: %s %q", name, args)
		}
		dirs := "/usr/bin:/bin"
		if probes == 2 && regression {
			dirs = "/usr/bin"
		}
		return run.Result{
			Stdout: run.TracePathMarker + dirs + "\n__MUSTER_RESOLUTION__=[\n[: command\n[ is /bin/[\n__MUSTER_RESOLUTION_END__\n",
			Stderr: "+/fixture/.zshrc:1> export PATH=/usr/bin:/bin:/missing\n",
		}
	})
	return e, f, model.Action{UnitID: path, Action: "rc-disable-line", Path: path, Before: model.Before{Path: path},
		ActiveNames: []string{"["}, Edit: model.RCEdit{Line: 1, Text: line, Reason: "path-missing-dir", Directory: dir, Digest: rules.Digest(body)}}, body
}

func TestRCVerificationFailureRollsBack(t *testing.T) {
	e, f, a, body := rcFixture(t, true)
	record, err := e.Apply(a, nil, stable(a, Managers{}))
	if err == nil || record.Status != "failed" {
		t.Fatalf("apply: %+v %v", record, err)
	}
	restored, _ := f.ReadFile(a.Path)
	backup, _ := f.ReadFile(record.Undo.BackupPath)
	if !bytes.Equal(restored, body) || !bytes.Equal(backup, body) {
		t.Fatalf("restored %q backup %q", restored, backup)
	}
	if !strings.Contains(record.OutputTail, "Restored") {
		t.Fatal(record.OutputTail)
	}
}
