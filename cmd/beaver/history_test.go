package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Feng6611/beaver/internal/apply"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/run"
	"github.com/Feng6611/beaver/internal/scan"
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
		"fixture/Library/Application Support/beaver/history.jsonl": {Data: []byte(`{"schema":1,"id":"` + id + `","action":"uninstall-unit","status":"pending"}` + "\n")},
	}}
	var out, errout bytes.Buffer
	x := execution{out: &out, err: &errout, engine: apply.Engine{Home: "/fixture", FS: f}}
	if code := runCLI([]string{"undo", "--list", "--json"}, scan.Config{}, x); code != 0 || !strings.Contains(errout.String(), id) ||
		!strings.Contains(out.String(), `"status":"pending"`) || strings.Contains(out.String(), "interrupted") {
		t.Fatalf("code %d, out %q, err %q", code, out.String(), errout.String())
	}
}

type undoFixtureRunner struct{ run.Runner }

func (r undoFixtureRunner) Run(name string, args ...string) run.Result {
	if slices.Equal(args, []string{"info", "--json=v2", "--formula", "patch"}) {
		return run.Result{Stdout: `{"formulae":[{"name":"patch","tap":"homebrew/core"}],"casks":[]}`}
	}
	return r.Runner.Run(name, args...)
}

func TestUndoYesUsesRecordedRisk(t *testing.T) {
	for _, tc := range []struct {
		name, risk, input               string
		tty, yes, explicitID, wantWrite bool
		wantCode                        int
		wantMessage                     string
	}{
		{name: "low requires yes outside TTY", risk: "low", wantCode: 2, wantMessage: report.TODO_GlobalHelp},
		{name: "low auto confirms latest", risk: "low", yes: true, explicitID: true, wantWrite: true},
		{name: "low auto confirms named record", risk: "low", yes: true, explicitID: true, wantWrite: true},
		{name: "medium refused outside TTY", risk: "medium", yes: true, explicitID: true, wantCode: 1, wantMessage: report.TTYOnly},
		{name: "legacy refused outside TTY", yes: true, explicitID: true, wantCode: 1, wantMessage: report.TTYOnly},
		{name: "medium prompts even with yes", risk: "medium", tty: true, yes: true, input: "1\nn\n", wantMessage: report.ConfirmPlan},
		{name: "medium accepts terminal confirmation", risk: "medium", tty: true, yes: true, input: "1\ny\n", wantWrite: true, wantMessage: report.ConfirmPlan},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, x, r, out, errout := versionCLI(t)
			cfg.Runner = undoFixtureRunner{r}
			x.tty = tc.tty
			x.in = bufio.NewReader(strings.NewReader(tc.input))
			const brew = "/opt/homebrew/bin/brew"
			const root = "/opt/homebrew/Cellar/patch"
			remove := model.Action{Action: "uninstall-unit", UnitID: "brew-formula:" + root, Path: root, Before: model.Before{Path: root, Version: "1.2.0"},
				Risk: tc.risk, Argv: []string{brew, "uninstall", "--formula", "patch"},
				Undo: model.Undo{Action: "restore-unit", Origin: "homebrew/core", Argv: []string{brew, "install", "--formula", "patch"}}}
			record, err := x.engine.Apply(remove, nil, func(model.Action) (model.Action, apply.Managers, error) {
				return remove, apply.Managers{Brew: brew}, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			r.writes = nil
			args := []string{"undo"}
			if tc.yes {
				args = append(args, "--yes")
			}
			if tc.explicitID {
				args = append(args, record.ID)
			}
			code := runCLI(args, cfg, x)
			if code != tc.wantCode || (len(r.writes) == 1) != tc.wantWrite || !strings.Contains(out.String()+errout.String(), tc.wantMessage) {
				t.Fatalf("code=%d writes=%v\n%s\n%s", code, r.writes, out, errout)
			}
			if tc.wantWrite && !slices.Equal(r.writes[0], remove.Undo.Argv) {
				t.Fatalf("wrong undo argv: %v", r.writes)
			}
		})
	}
}

func TestUndoListJSONEmptyAndInvalidID(t *testing.T) {
	f := historyFixture{tree: fstest.MapFS{"fixture": {Mode: fs.ModeDir | 0700}}}
	var out, errout bytes.Buffer
	x := execution{out: &out, err: &errout, engine: apply.Engine{Home: "/fixture", FS: f}}
	if code := runCLI([]string{"undo", "--list", "--json"}, scan.Config{}, x); code != 0 || !strings.Contains(out.String(), `"records":[]`) {
		t.Fatalf("%d %s %s", code, &out, &errout)
	}
	errout.Reset()
	if code := runCLI([]string{"undo", "ffffffff", "--yes"}, scan.Config{}, x); code != 1 || !strings.Contains(errout.String(), report.TODO_UndoUnavailable) {
		t.Fatalf("invalid ID %d %s", code, &errout)
	}
}
func TestUndoShortPrefixAmbiguityAndUndone(t *testing.T) {
	const one = "abcdefab111111111111111111111111"
	const two = "abcdefab222222222222222222222222"
	const event = "33333333333333333333333333333333"
	line := func(id, status, action, undoID string) string {
		return fmt.Sprintf(`{"schema":1,"id":%q,"status":%q,"action":%q,"undo_id":%q,"undo":{"action":"restore-unit"}}`+"\n", id, status, action, undoID)
	}
	data := line(one, "pending", "uninstall-unit", "") + line(one, "done", "uninstall-unit", "") + line(two, "pending", "uninstall-unit", "") + line(two, "done", "uninstall-unit", "") + line(event, "pending", "restore-unit", one) + line(event, "done", "restore-unit", one)
	f := historyFixture{tree: fstest.MapFS{"fixture/Library/Application Support/beaver/history.jsonl": {Data: []byte(data)}}}
	var out, errout bytes.Buffer
	x := execution{out: &out, err: &errout, engine: apply.Engine{Home: "/fixture", FS: f}}
	if code := runCLI([]string{"undo", "abcdefab", "--yes"}, scan.Config{}, x); code != 1 || !strings.Contains(errout.String(), report.TODO_UndoAmbiguous) {
		t.Fatalf("ambiguous %d %s", code, &errout)
	}
	errout.Reset()
	if code := runCLI([]string{"undo", one, "--yes"}, scan.Config{}, x); code != 1 || !strings.Contains(errout.String(), report.TODO_UndoUnavailable) {
		t.Fatalf("undone %d %s", code, &errout)
	}
	errout.Reset()
	if code := runCLI([]string{"undo", "ffffffff", "--yes"}, scan.Config{}, x); code != 1 || !strings.Contains(errout.String(), report.TODO_UndoUnavailable) {
		t.Fatalf("missing %d %s", code, &errout)
	}
}

func TestUndoLastRestoresRecordedUnit(t *testing.T) {
	cfg, x, runner, _, errout := versionCLI(t)
	cfg.Runner = undoFixtureRunner{runner}
	const brew = "/opt/homebrew/bin/brew"
	const root = "/opt/homebrew/Cellar/patch"
	action := model.Action{Action: "uninstall-unit", UnitID: "brew-formula:" + root, Path: root, Before: model.Before{Path: root, Version: "1.2.0"}, Risk: "low", Argv: []string{brew, "uninstall", "--formula", "patch"}, Undo: model.Undo{Action: "restore-unit", Origin: "homebrew/core", Argv: []string{brew, "install", "--formula", "patch"}}}
	if _, err := x.engine.Apply(action, nil, func(model.Action) (model.Action, apply.Managers, error) {
		return action, apply.Managers{Brew: brew}, nil
	}); err != nil {
		t.Fatal(err)
	}
	runner.writes = nil
	if code := runCLI([]string{"undo", "last", "--yes"}, cfg, x); code != 0 || len(runner.writes) != 1 || !slices.Equal(runner.writes[0], action.Undo.Argv) {
		t.Fatalf("code=%d writes=%v err=%s", code, runner.writes, errout)
	}
}
