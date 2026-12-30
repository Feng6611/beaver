package apply

import (
	"bytes"
	"errors"
	messages "github.com/Feng6611/beaver/internal/report"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/rules"
	"github.com/Feng6611/beaver/internal/run"
	"github.com/Feng6611/beaver/internal/scan"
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
			Stderr: "+/fixture/.zshrc:1> export 'PATH=/usr/bin:/bin:/missing'\n",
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
	if !strings.Contains(record.OutputTail, messages.RCRolledBack) {
		t.Fatal(record.OutputTail)
	}
}

func TestUndoRestoresRCWithLaterEdits(t *testing.T) {
	for _, later := range []bool{false, true} {
		e, f, a, body := rcFixture(t, false)
		record, err := e.Apply(a, nil, stable(a, Managers{}))
		if err != nil {
			t.Fatal(err)
		}
		if later {
			edited, _ := f.ReadFile(a.Path)
			if err := f.Replace(a.Path, edited, append(bytes.Clone(edited), []byte("# added\n")...), 0640); err != nil {
				t.Fatal(err)
			}
			body = append(body, []byte("# added\n")...)
		}
		evidence, err := e.UndoEvidence(record, model.Report{}, Managers{})
		if err != nil {
			t.Fatal(err)
		}
		undo := rules.UndoAction(record, evidence)
		undo.ActiveNames = a.ActiveNames
		if (len(undo.Reasons) > 0) != later {
			t.Fatal(undo.Reasons)
		}
		if _, err := e.Apply(undo, nil, stable(undo, Managers{})); err != nil {
			t.Fatal(err)
		}
		got, _ := f.ReadFile(a.Path)
		if !bytes.Equal(got, body) {
			t.Fatalf("got %q want %q", got, body)
		}
		entries, err := e.History()
		if err != nil || len(entries) != 2 || entries[0].Status != "done" || entries[1].Status != "undone" {
			t.Fatalf("%+v %v", entries, err)
		}
		if _, err := e.Apply(undo, nil, stable(undo, Managers{})); err == nil {
			t.Fatal("duplicate undo allowed")
		}
	}
}

func TestUndoTrashRefusesExistingDestination(t *testing.T) {
	e, f := fixtureEngine(t)
	path := "/fixture/.claude"
	_ = f.Mkdir(path, 0700)
	a := model.Action{UnitID: path, Action: "trash-path", Path: path, Before: model.Before{Path: path}, Evidence: e.PathIdentity(path)}
	record, err := e.Apply(a, nil, stable(a, Managers{}))
	if err != nil {
		t.Fatal(err)
	}
	evidence, err := e.UndoEvidence(record, model.Report{}, Managers{})
	if err != nil {
		t.Fatal(err)
	}
	_ = f.Mkdir(path, 0700)
	if _, err := e.UndoEvidence(record, model.Report{}, Managers{}); err == nil {
		t.Fatal("conflict accepted")
	}
	delete(f.entries, path)
	undo := rules.UndoAction(record, evidence)
	if _, err := e.Apply(undo, nil, stable(undo, Managers{})); err != nil {
		t.Fatal(err)
	}
	if e.PathIdentity(path) != a.Evidence || e.PathIdentity(record.Undo.TrashPath) != "" {
		t.Fatal("trash identity changed")
	}
}

func TestUndoInstallerUsesRecordedReinstall(t *testing.T) {
	const brew = "/opt/homebrew/bin/brew"
	const prefix = "/fixture/.nvm/versions/node/v22"
	const brewPrefix = "/opt/homebrew"
	npm, brewNPM := prefix+"/bin/npm", brewPrefix+"/bin/npm"
	m := Managers{Brew: brew, NPM: map[string]string{prefix: npm, brewPrefix: brewNPM}}
	for _, tc := range []struct {
		path            string
		remove, restore []string
	}{
		{"/opt/homebrew/Cellar/example", []string{brew, "uninstall", "--formula", "example"}, []string{brew, "install", "--formula", "example"}},
		{prefix + "/lib/node_modules/example", []string{npm, "--prefix", prefix, "uninstall", "--global", "example"}, []string{npm, "--prefix", prefix, "install", "--global", "example@1.2.3"}},
		{brewPrefix + "/lib/node_modules/example", []string{brewNPM, "--prefix", brewPrefix, "uninstall", "--global", "example"}, []string{brewNPM, "--prefix", brewPrefix, "install", "--global", "example@1.2.3"}},
	} {
		e, f := fixtureEngine(t)
		var calls [][]string
		e.Writer = fixtureWriter(func(argv []string) run.Result { calls = append(calls, argv); return run.Result{} })
		a := model.Action{Action: "uninstall-unit", UnitID: "example", Path: tc.path, Before: model.Before{Path: tc.path, Version: "1.2.3"}, Argv: tc.remove, Undo: model.Undo{Action: "restore-unit", Argv: tc.restore}}
		record, err := e.Apply(a, nil, stable(a, m))
		if err != nil {
			t.Fatal(err)
		}
		_ = f.Mkdir(tc.path, 0700)
		if _, err := e.UndoEvidence(record, model.Report{}, m); err == nil {
			t.Fatal("reinstall would replace existing unit")
		}
		delete(f.entries, tc.path)
		evidence, err := e.UndoEvidence(record, model.Report{}, m)
		if err != nil {
			t.Fatal(err)
		}
		undo := rules.UndoAction(record, evidence)
		if _, err := e.Apply(undo, nil, stable(undo, m)); err != nil {
			t.Fatal(err)
		}
		if len(calls) != 2 || !slices.Equal(calls[1], tc.restore) {
			t.Fatal(calls)
		}
	}
}

func TestUndoLegacyMarker(t *testing.T) {
	e, f, a, original := rcFixture(t, false)
	record, err := e.Apply(a, nil, stable(a, Managers{}))
	if err != nil {
		t.Fatal(err)
	}
	path := e.historyPath()
	journal, _ := f.ReadFile(path)
	legacyJournal := bytes.ReplaceAll(journal, []byte("# beaver: disabled"), []byte("# muster: disabled"))
	if err := f.Replace(path, journal, legacyJournal, 0600); err != nil {
		t.Fatal(err)
	}
	current, _ := f.ReadFile(a.Path)
	legacy := bytes.ReplaceAll(current, []byte("# beaver: disabled"), []byte("# muster: disabled"))
	if err := f.Replace(a.Path, current, legacy, 0640); err != nil {
		t.Fatal(err)
	}
	records, err := e.History()
	if err != nil || len(records) != 1 || records[0].ID != record.ID {
		t.Fatalf("%+v %v", records, err)
	}
	evidence, err := e.UndoEvidence(records[0], model.Report{}, Managers{})
	if err != nil {
		t.Fatal(err)
	}
	undo := rules.UndoAction(records[0], evidence)
	undo.ActiveNames = a.ActiveNames
	if _, err := e.Apply(undo, nil, stable(undo, Managers{})); err != nil {
		t.Fatal(err)
	}
	got, _ := f.ReadFile(a.Path)
	if !bytes.Equal(got, original) {
		t.Fatalf("got %q want %q", got, original)
	}
}

func TestUndoBrokenLinkTrash(t *testing.T) {
	e, f := fixtureEngine(t)
	path := "/fixture/bin/broken"
	_ = f.Mkdir("/fixture/bin", 0700)
	_ = f.Create(path, nil, fs.ModeSymlink|0777)
	// The fixture's Stat normally acts as Lstat; use an FS that models a broken target.
	e.FS = brokenLinkFS{fixtureFS: f, broken: path}
	a := model.Action{UnitID: path, Action: "trash-path", Path: path, Before: model.Before{Path: path}, Evidence: e.LinkIdentity(path)}
	record, err := e.Apply(a, nil, stable(a, Managers{}))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Create(path, []byte("occupied"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := e.UndoEvidence(record, model.Report{}, Managers{}); err == nil {
		t.Fatal("occupied link destination accepted")
	}
	delete(f.entries, path)
	evidence, err := e.UndoEvidence(record, model.Report{}, Managers{})
	if err != nil {
		t.Fatal(err)
	}
	undo := rules.UndoAction(record, evidence)
	if _, err := e.Apply(undo, nil, stable(undo, Managers{})); err != nil {
		t.Fatal(err)
	}
	if e.LinkIdentity(path) != a.Evidence {
		t.Fatal("link not restored")
	}
}

type brokenLinkFS struct {
	fixtureFS
	broken string
}

func (f brokenLinkFS) Stat(p string) (fs.FileInfo, error) {
	if p == f.broken {
		return nil, fs.ErrNotExist
	}
	return f.fixtureFS.Stat(p)
}

func TestTrashLinkRejectsTargetThatAppeared(t *testing.T) {
	e, f := fixtureEngine(t)
	path := "/fixture/bin/link"
	_ = f.Mkdir("/fixture/bin", 0700)
	_ = f.Create(path, nil, fs.ModeSymlink|0777)
	a := model.Action{UnitID: path, Action: "trash-path", Path: path, Before: model.Before{Path: path}, Evidence: e.LinkIdentity(path)}
	// Stat succeeds, representing a target that appeared after planning.
	if _, err := e.Apply(a, nil, stable(a, Managers{})); err == nil {
		t.Fatal("link with existing target must be rejected")
	}
}

func TestUndoRCFreshShellRegressionRollsBack(t *testing.T) {
	e, f, a, _ := rcFixture(t, false)
	record, err := e.Apply(a, nil, stable(a, Managers{}))
	if err != nil {
		t.Fatal(err)
	}
	edited, _ := f.ReadFile(a.Path)
	evidence, err := e.UndoEvidence(record, model.Report{}, Managers{})
	if err != nil {
		t.Fatal(err)
	}
	undo := rules.UndoAction(record, evidence)
	undo.ActiveNames = a.ActiveNames
	originalReader := e.Reader
	calls := 0
	e.Reader = fixtureRunner(func(name string, args ...string) run.Result {
		calls++
		result := originalReader.Run(name, args...)
		if calls == 2 {
			result.Stdout = strings.Replace(result.Stdout, "/usr/bin:/bin", "/usr/bin", 1)
		}
		return result
	})
	result, err := e.Apply(undo, nil, stable(undo, Managers{}))
	if err == nil || result.Status != "failed" {
		t.Fatalf("%+v %v", result, err)
	}
	got, _ := f.ReadFile(a.Path)
	if !bytes.Equal(got, edited) {
		t.Fatalf("restoration rollback changed file: %q", got)
	}
}

func TestUndoInstallerUnavailableOriginalVersionFails(t *testing.T) {
	e, _ := fixtureEngine(t)
	prefix := "/fixture/.nvm/versions/node/v22"
	npm := prefix + "/bin/npm"
	m := Managers{NPM: map[string]string{prefix: npm}}
	var calls [][]string
	e.Writer = fixtureWriter(func(argv []string) run.Result {
		calls = append(calls, argv)
		if len(calls) == 2 {
			return run.Result{Err: errors.New("fixture version unavailable")}
		}
		return run.Result{}
	})
	path := prefix + "/lib/node_modules/example"
	a := model.Action{Action: "uninstall-unit", UnitID: "example", Path: path, Before: model.Before{Path: path, Version: "1.2.3"}, Argv: []string{npm, "--prefix", prefix, "uninstall", "--global", "example"}, Undo: model.Undo{Action: "restore-unit", Argv: []string{npm, "--prefix", prefix, "install", "--global", "example@1.2.3"}}}
	record, err := e.Apply(a, nil, stable(a, m))
	if err != nil {
		t.Fatal(err)
	}
	evidence, err := e.UndoEvidence(record, model.Report{}, m)
	if err != nil {
		t.Fatal(err)
	}
	undo := rules.UndoAction(record, evidence)
	result, err := e.Apply(undo, nil, stable(undo, m))
	if err == nil || result.Status != "failed" || len(calls) != 2 || calls[1][5] != "example@1.2.3" {
		t.Fatalf("%+v %v calls=%v", result, err, calls)
	}
}

func TestFixRCCommentsOriginalLineWithoutDeletingIt(t *testing.T) {
	e, f, a, original := rcFixture(t, false)
	if _, err := e.Apply(a, nil, stable(a, Managers{})); err != nil {
		t.Fatal(err)
	}
	got, err := f.ReadFile(a.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(got, []byte("# beaver: disabled ")) || !bytes.Contains(got, bytes.TrimSpace(original)) {
		t.Fatalf("original line not preserved: %q", got)
	}
}
