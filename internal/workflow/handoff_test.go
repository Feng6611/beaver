package workflow

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Feng6611/beaver/internal/apply"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/rules"
	"github.com/Feng6611/beaver/internal/run"
	"github.com/Feng6611/beaver/internal/scan"
)

type fakeRunner func(string, ...string) run.Result

func (f fakeRunner) Run(n string, a ...string) run.Result { return f(n, a...) }
func fixture(t *testing.T) (Service, string) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := Service{Config: scan.Config{Home: home, Path: "", FS: scan.OSFS{}, Runner: fakeRunner(func(string, ...string) run.Result { return run.Result{} })}, Engine: apply.New(home)}
	return s, home
}
func TestFixOnlyFixture(t *testing.T) {
	s, home := fixture(t)
	path := filepath.Join(home, ".zshrc")
	line := "export PATH=\"$HOME/missing:$PATH\""
	if err := os.WriteFile(path, []byte(line+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(home, "broken")
	if err := os.Symlink(filepath.Join(home, "absent"), link); err != nil {
		t.Fatal(err)
	}
	r := model.Report{Findings: []model.Finding{{Kind: "path-broken-link", Path: link}, {Kind: "path-missing-dir", Path: filepath.Join(home, "missing"), SourceLocations: []string{fmt.Sprintf(report.StaticPathSource, path, 1)}}}}
	snap := Snapshot{Report: r}
	p, err := s.PrepareFix(context.Background(), snap, FixOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Groups[0].Rows) != 1 || len(p.Groups[1].Rows) != 1 || !p.Groups[0].Rows[0].DefaultSelected || p.Groups[1].Rows[0].DefaultSelected || p.Groups[1].Rows[0].Risk != "medium" {
		t.Fatalf("bad rows: %+v", p.Groups)
	}
	p, err = s.PrepareFix(context.Background(), snap, FixOptions{Only: map[string]bool{"path": true}})
	if err != nil || len(p.Groups[0].Rows) != 0 || len(p.Groups[1].Rows) != 1 || len(p.Groups[2].Rows) != 0 {
		t.Fatalf("filter %+v %v", p, err)
	}
}
func TestRemoveFixture(t *testing.T) {
	s, home := fixture(t)
	prefix := filepath.Join(home, "node")
	npm := filepath.Join(prefix, "bin/npm")
	id := "npm-global:" + filepath.Join(prefix, "lib/node_modules/foo")
	unit := model.InstallUnit{ID: id, Kind: "npm-global", Root: filepath.Join(prefix, "lib/node_modules/foo"), OwnerDetail: "foo", Copies: []model.UnitCopy{{Name: "foo", Path: filepath.Join(prefix, "bin/foo")}}}
	version := "1.2.3"
	snap := Snapshot{Managers: model.Managers{NPM: map[string]string{prefix: npm}}, Report: model.Report{Units: []model.InstallUnit{unit}, Tools: []model.Tool{{Name: "foo", Copies: []model.Copy{{UnitID: id, Resolution: "active", Level: "active", Version: &version}}}}}}
	p, err := s.PrepareRemove(context.Background(), snap, "foo", RemoveOptions{All: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Groups[0].Rows) != 1 {
		t.Fatalf("rows %+v", p.Groups)
	}
	r := p.Groups[0].Rows[0]
	if !r.Eligible || !r.RequiresForce || r.RequiresTypedID != id || !r.DefaultSelected {
		t.Fatalf("row %+v", r)
	}
	if _, err = Start(p, Approval{Selected: []ActionID{r.ID}}); err == nil {
		t.Fatal("high risk accepted")
	}
}
func TestUndoLegacyPreviewFixture(t *testing.T) {
	s, home := fixture(t)
	dir := filepath.Join(home, "Library", "Application Support", "muster")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, id := range []string{"aaaaaaaa000000000000000000000001", "aaaaaaaa000000000000000000000002"} {
		for _, status := range []string{"pending", "done"} {
			record := model.HistoryEntry{Schema: 1, ID: id, Status: status, Undo: model.Undo{Action: "restore-trash"}}
			b, _ := json.Marshal(record)
			lines = append(lines, string(b))
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "history.jsonl"), []byte(strings.Join(lines, "\n")+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := s.PrepareUndo(context.Background(), UndoOptions{})
	if err != nil || len(p.Groups[0].Rows) != 2 {
		t.Fatalf("%+v %v", p, err)
	}
	if _, err = s.PrepareUndo(context.Background(), UndoOptions{ID: "aaaaaaaa"}); err == nil || err.Error() != report.UndoAmbiguous {
		t.Fatalf("ambiguity: %v", err)
	}
	if _, err = os.Stat(filepath.Join(home, "Library", "Application Support", "beaver")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("preview migrated state")
	}
}
func TestRunDriftFixture(t *testing.T) {
	s, _ := fixture(t)
	a := model.Action{Action: "trash-path", UnitID: "x"}
	p := Plan{engine: s.Engine, Groups: []PlanGroup{{Rows: []PlanRow{{ID: "x", Eligible: true, action: a, refresh: func(model.Action) (model.Action, apply.Managers, error) {
		return model.Action{}, apply.Managers{}, apply.ErrChanged
	}}}}}}
	r, err := Start(p, Approval{Selected: []ActionID{"x"}})
	if err != nil {
		t.Fatal(err)
	}
	result, _ := r.Step(context.Background())
	if result.Phase != Changed {
		t.Fatalf("%+v", result)
	}
}

var _ = rules.Digest

func TestRCStepsAndRollbackFixture(t *testing.T) {
	for _, rollback := range []bool{false, true} {
		t.Run(fmt.Sprint("rollback=", rollback), func(t *testing.T) {
			s, home := fixture(t)
			path := filepath.Join(home, ".zshrc")
			lines := []string{`export PATH="$PATH:/missing-one"`, `export PATH="$PATH:/missing-two"`}
			body := []byte(strings.Join(lines, "\n") + "\n")
			if err := os.WriteFile(path, body, 0600); err != nil {
				t.Fatal(err)
			}
			probes := 0
			s.Engine.Reader = fakeRunner(func(_ string, _ ...string) run.Result {
				probes++
				dirs := home
				if rollback && probes == 2 {
					dirs = ""
				}
				return run.Result{Stdout: run.TracePathMarker + dirs + "\n__MUSTER_RESOLUTION_END__\n", Stderr: fmt.Sprintf("+%s:1> export 'PATH=/missing-one'\n+%s:2> export 'PATH=/missing-two'\n", path, path)}
			})
			var rows []PlanRow
			for i, line := range lines {
				a := model.Action{UnitID: path, Action: "rc-disable-line", Path: path, Before: model.Before{Path: path}, Risk: "medium", Edit: model.RCEdit{Line: i + 1, Text: line, Reason: "path-missing-dir", Directory: fmt.Sprintf("/missing-%s", []string{"one", "two"}[i]), Digest: rules.Digest(body)}}
				refresh := func(_ model.Action) (model.Action, apply.Managers, error) {
					current, err := os.ReadFile(path)
					if err != nil {
						return model.Action{}, apply.Managers{}, err
					}
					a.Edit.Digest = rules.Digest(current)
					return a, apply.Managers{}, nil
				}
				rows = append(rows, PlanRow{ID: ActionID(fmt.Sprint(i)), Eligible: true, Risk: "medium", action: a, refresh: refresh})
			}
			p := Plan{engine: s.Engine, Groups: []PlanGroup{{Rows: rows}}}
			r, err := Start(p, Approval{Selected: []ActionID{"0", "1"}, MediumConfirmed: true})
			if err != nil {
				t.Fatal(err)
			}
			first, _ := r.Step(context.Background())
			if rollback {
				if first.Phase != RolledBack || !first.Entry.RolledBack {
					t.Fatalf("rollback %+v", first)
				}
				return
			}
			if first.Phase != Done {
				t.Fatalf("first %+v", first)
			}
			second, _ := r.Step(context.Background())
			if second.Phase != Done {
				t.Fatalf("second %+v", second)
			}
			final, err := os.ReadFile(path)
			if err != nil || strings.Count(string(final), "disabled") != 2 {
				t.Fatalf("final %q %v", final, err)
			}
		})
	}
}

type confinedFS struct {
	root string
	scan.OSFS
}

func (f confinedFS) allowed(p string) bool {
	return p == f.root || strings.HasPrefix(p, f.root+string(filepath.Separator))
}
func (f confinedFS) ReadFile(p string) ([]byte, error) {
	if !f.allowed(p) {
		return nil, os.ErrNotExist
	}
	return f.OSFS.ReadFile(p)
}
func (f confinedFS) ReadHead(p string, n int) ([]byte, error) {
	if !f.allowed(p) {
		return nil, os.ErrNotExist
	}
	return f.OSFS.ReadHead(p, n)
}
func (f confinedFS) ReadDir(p string) ([]os.DirEntry, error) {
	if !f.allowed(p) {
		return nil, os.ErrNotExist
	}
	return f.OSFS.ReadDir(p)
}
func (f confinedFS) Stat(p string) (os.FileInfo, error) {
	if !f.allowed(p) {
		return nil, os.ErrNotExist
	}
	return f.OSFS.Stat(p)
}
func (f confinedFS) EvalSymlinks(p string) (string, error) {
	if !f.allowed(p) {
		return "", os.ErrNotExist
	}
	return f.OSFS.EvalSymlinks(p)
}
func (f confinedFS) Glob(p string) ([]string, error) {
	if !f.allowed(p) {
		return nil, nil
	}
	return f.OSFS.Glob(p)
}
func TestUpgradeFixture(t *testing.T) {
	s, home := fixture(t)
	s.Config.FS = confinedFS{root: home}
	prefix := filepath.Join(home, "node")
	npm := filepath.Join(prefix, "bin/npm")
	s.Config.Runner = fakeRunner(func(name string, _ ...string) run.Result {
		if name == npm {
			return run.Result{Stdout: `{"patch":{"current":"1.0.0","latest":"1.0.1"},"minor":{"current":"1.0.0","latest":"1.1.0"},"major":{"current":"1.0.0","latest":"2.0.0"}}`}
		}
		if name == "/opt/homebrew/bin/mas" {
			return run.Result{Stdout: "12345678 Sample (1.0 → 1.1)\n"}
		}
		return run.Result{}
	})
	snap := Snapshot{Managers: model.Managers{NPM: map[string]string{prefix: npm}, Mas: "/opt/homebrew/bin/mas"}}
	p, err := s.PrepareUpgrade(context.Background(), snap, UpgradeOptions{Live: true, All: true})
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]PlanRow{}
	for _, g := range p.Groups {
		for _, r := range g.Rows {
			found[r.Title] = r
		}
	}
	for _, name := range []string{"patch", "minor"} {
		if !found[name].Eligible || !found[name].DefaultSelected {
			t.Fatalf("%s %+v", name, found[name])
		}
	}
	if !found["major"].Eligible || found["major"].DefaultSelected {
		t.Fatalf("major %+v", found["major"])
	}
	if found["Sample"].Eligible || found["Sample"].DisabledReason == "" {
		t.Fatalf("mas %+v", found["Sample"])
	}
	p, err = s.PrepareUpgrade(context.Background(), snap, UpgradeOptions{Live: true, All: true, Names: []string{"major"}})
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, g := range p.Groups {
		for _, r := range g.Rows {
			count++
			if r.Title != "major" {
				t.Fatal(r.Title)
			}
		}
	}
	if count != 1 {
		t.Fatalf("count %d", count)
	}
}

func TestBrewObservedAndBlockedFixture(t *testing.T) {
	s, home := fixture(t)
	s.Config.FS = confinedFS{root: home}
	brew := "/opt/homebrew/bin/brew"
	s.Config.Runner = fakeRunner(func(_ string, args ...string) run.Result {
		switch args[0] {
		case "outdated":
			return run.Result{Stdout: `{"formulae":[{"name":"sample","installed_versions":["1.0"],"current_version":"1.1"},{"name":"other/tap/widget","installed_versions":["1.0"],"current_version":"1.1"}],"casks":[]}`}
		case "info":
			return run.Result{Stdout: `{"formulae":[{"name":"sample","tap":"homebrew/core","installed":[{"installed_on_request":true}]},{"name":"widget","tap":"other/tap","installed":[{"installed_on_request":true}]}],"casks":[]}`}
		case "trust":
			return run.Result{Stdout: `{"taps":[],"formulae":[]}`}
		}
		return run.Result{}
	})
	p, err := s.PrepareUpgrade(context.Background(), Snapshot{Managers: model.Managers{Brew: brew}}, UpgradeOptions{Live: true, All: true})
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]PlanRow{}
	for _, g := range p.Groups {
		for _, r := range g.Rows {
			rows[r.Title] = r
		}
	}
	if !rows["sample"].Eligible || rows["sample"].ObservedVersionNote != report.TUIBadgeObservedVersion {
		t.Fatalf("brew row: %+v", rows["sample"])
	}
	if rows["widget"].Eligible || rows["widget"].DisabledReason == "" {
		t.Fatalf("blocked row: %+v", rows["widget"])
	}
}
func TestUnsupportedRemoveFixture(t *testing.T) {
	s, _ := fixture(t)
	for _, kind := range []string{"manual", "pkg"} {
		t.Run(kind, func(t *testing.T) {
			id := kind + ":/fixture/foo"
			snap := Snapshot{Report: model.Report{Units: []model.InstallUnit{{ID: id, Kind: kind, Root: "/fixture/foo", Copies: []model.UnitCopy{{Name: "foo", Path: "/fixture/foo"}}}}, Tools: []model.Tool{{Name: "foo", Copies: []model.Copy{{UnitID: id, Path: "/fixture/foo"}}}}}}
			p, err := s.PrepareRemove(context.Background(), snap, "foo", RemoveOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if len(p.Groups[0].Rows) != 1 || p.Groups[0].Rows[0].Eligible || p.Groups[0].Rows[0].DisabledReason == "" {
				t.Fatalf("rows %+v", p.Groups)
			}
		})
	}
}
