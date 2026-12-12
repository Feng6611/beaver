package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Feng6611/beaver/internal/apply"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/run"
	"github.com/Feng6611/beaver/internal/scan"
)

func TestRemovedNamesGuidanceAndExit2(t *testing.T) {
	for name, want := range map[string]string{"clean": report.TODO_RemovedClean, "outdated": report.TODO_RemovedOutdated, "update": report.TODO_RemovedUpdate, "history": report.TODO_RemovedHistory} {
		var out, errout bytes.Buffer
		x := execution{out: &out, err: &errout}
		if code := runCLI([]string{name}, scan.Config{}, x); code != 2 || out.Len() != 0 || strings.TrimSpace(errout.String()) != want {
			t.Fatalf("%s code=%d out=%q err=%q", name, code, out.String(), errout.String())
		}
	}
}
func TestOverviewDoctorAliasAndJSON(t *testing.T) {
	cfg := scan.Config{FS: emptyFS{}, Runner: emptyRunner{}, Home: "/fixture"}
	f := historyFixture{tree: nil}
	run := func(args ...string) (int, string, string) {
		var o, e bytes.Buffer
		x := execution{out: &o, err: &e, engine: apply.Engine{Home: "/fixture", FS: f}}
		code := runCLI(args, cfg, x)
		return code, o.String(), e.String()
	}
	a, ao, ae := run()
	b, bo, be := run("doctor")
	if a != b || ao != bo || ae != be || !strings.Contains(ao, report.TODO_OverviewEmpty) {
		t.Fatalf("overview %d %q %q doctor %d %q %q", a, ao, ae, b, bo, be)
	}
	c, out, _ := run("--json")
	if c != 0 || !json.Valid([]byte(out)) {
		t.Fatalf("code=%d %q", c, out)
	}
}

type failReader struct{}

func (failReader) Read([]byte) (int, error) { return 0, errors.New("stdin was read") }
func TestNonTTYWriteCommandsRequirePlanOrYesWithoutReadingStdin(t *testing.T) {
	cfg, x, _, _, errout := versionCLI(t)
	x.in = bufio.NewReader(failReader{})
	for _, args := range [][]string{{"fix"}, {"remove", "patch"}, {"upgrade"}, {"undo"}} {
		errout.Reset()
		if code := runCLI(args, cfg, x); code != 2 {
			t.Fatalf("%v code %d: %s", args, code, errout)
		}
	}
}
func TestSubcommandHelp(t *testing.T) {
	for _, name := range []string{"list", "why", "fix", "remove", "upgrade", "undo"} {
		var out bytes.Buffer
		x := execution{out: &out, err: io.Discard}
		if code := runCLI([]string{name, "--help"}, scan.Config{}, x); code != 0 || !strings.Contains(out.String(), "Usage:") || !strings.Contains(out.String(), "Example:") {
			t.Fatalf("%s: %d %q", name, code, out.String())
		}
	}
}

func TestFixNonTTYYesSkipsPATHAndReturnsPartial(t *testing.T) {
	cfg, x, runner, _, errout := versionCLI(t)
	cfg.Path = "/fixture/missing"
	cfg.FS.(versionFixtureFS).tree["fixture/.zshrc"] = &fstest.MapFile{Data: []byte("export PATH=\"$HOME/missing:$PATH\"\n")}
	if code := runCLI([]string{"fix", "--yes", "--only", "path"}, cfg, x); code != 11 || len(runner.writes) != 0 || !strings.Contains(errout.String(), report.TODO_SkippedPath) {
		t.Fatalf("code=%d writes=%v err=%s", code, runner.writes, errout)
	}
}

func TestFixOnlyFlagCombinationsAndInvalidValues(t *testing.T) {
	for _, only := range []string{"links", "path", "units", "links,path", "links,units", "path,units", "links,path,units"} {
		cfg, x, _, out, errout := versionCLI(t)
		code := runCLI([]string{"fix", "--plan", "--only", only, "--json"}, cfg, x)
		if code != 0 || !json.Valid(out.Bytes()) {
			t.Fatalf("%s code=%d out=%s err=%s", only, code, out, errout)
		}
	}
	for _, only := range []string{"", "links,bad", "links,links"} {
		cfg, x, _, _, _ := versionCLI(t)
		if code := runCLI([]string{"fix", "--plan", "--only", only}, cfg, x); code != 2 {
			t.Fatalf("%q code=%d", only, code)
		}
	}
}

type timeoutFixtureRunner struct{ emptyRunner }

func (timeoutFixtureRunner) Run(name string, args ...string) run.Result {
	if name == "ps" {
		return run.Result{TimedOut: true}
	}
	return run.Result{}
}
func TestOverviewExitCodeMatrixAndListIgnoresFindings(t *testing.T) {
	f := historyFixture{tree: fstest.MapFS{"fixture": {Mode: fs.ModeDir | 0700}}}
	for _, tc := range []struct {
		name, path string
		runner     run.Runner
		want       int
	}{
		{"clear", "", emptyRunner{}, 0}, {"findings", "/fixture/missing", emptyRunner{}, 10}, {"partial", "/fixture/missing", timeoutFixtureRunner{}, 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := scan.Config{Home: "/fixture", Path: tc.path, FS: emptyFS{}, Runner: tc.runner}
			var out, errout bytes.Buffer
			x := execution{out: &out, err: &errout, engine: apply.Engine{Home: cfg.Home, FS: f}}
			if code := runCLI(nil, cfg, x); code != tc.want {
				t.Fatalf("overview %d out=%s err=%s", code, &out, &errout)
			}
			out.Reset()
			errout.Reset()
			wantList := 0
			if tc.want == 11 {
				wantList = 11
			}
			if code := runCLI([]string{"list", "--json"}, cfg, x); code != wantList || !json.Valid(out.Bytes()) || strings.Contains(out.String(), "path-missing-dir") {
				t.Fatalf("list %d out=%s err=%s", code, &out, &errout)
			}
		})
	}
}

func TestCompletionScriptsAndUnsupportedShell(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var out bytes.Buffer
		x := execution{out: &out, err: io.Discard}
		if code := runCLI([]string{"completion", shell}, scan.Config{}, x); code != 0 || !strings.Contains(out.String(), "beaver") || !strings.Contains(out.String(), "upgrade") {
			t.Fatalf("%s code=%d %s", shell, code, &out)
		}
	}
	var out bytes.Buffer
	x := execution{out: &out, err: io.Discard}
	if code := runCLI([]string{"completion", "other"}, scan.Config{}, x); code != 2 {
		t.Fatal(code)
	}
}

func TestListSourceFilterAndInvalidSource(t *testing.T) {
	cfg, x, _, out, errout := versionCLI(t)
	cfg.Path = "/fixture/bin:/fixture/missing"
	cfg.FS.(versionFixtureFS).tree["fixture/bin/tool"] = &fstest.MapFile{Mode: 0755, Data: []byte("#!/bin/sh\n")}
	if code := runCLI([]string{"list", "--source", "manual", "--json"}, cfg, x); code != 0 {
		t.Fatalf("code=%d err=%s", code, errout)
	}
	var r model.Report
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Findings) != 0 {
		t.Fatal(r.Findings)
	}
	if len(r.Tools) == 0 {
		t.Fatal("manual fixture tool missing")
	}
	for _, tool := range r.Tools {
		for _, copy := range tool.Copies {
			if copy.Channel != "manual" {
				t.Fatalf("unexpected copy %+v", copy)
			}
		}
	}
	out.Reset()
	errout.Reset()
	if code := runCLI([]string{"list", "--source", "invalid"}, cfg, x); code != 2 {
		t.Fatalf("code=%d out=%s err=%s", code, out, errout)
	}
}

func TestWhyMissingReturnsOneAndJSONKeepsDiagnosticsOnStderr(t *testing.T) {
	cfg, x, _, out, errout := versionCLI(t)
	if code := runCLI([]string{"why", "not-found", "--json"}, cfg, x); code != 1 || !json.Valid(out.Bytes()) || !strings.Contains(errout.String(), "not-found") || strings.Contains(out.String(), "Tool not found") {
		t.Fatalf("code=%d out=%s err=%s", code, out, errout)
	}
}

func TestFixPathPlanIncludesDuplicateAndNonDirectoryDeclarations(t *testing.T) {
	cfg, x, _, out, errout := versionCLI(t)
	cfg.Path = "/fixture/bin:/fixture/bin:/fixture/file"
	tree := cfg.FS.(versionFixtureFS).tree
	tree["fixture/bin"] = &fstest.MapFile{Mode: fs.ModeDir | 0755}
	tree["fixture/file"] = &fstest.MapFile{Data: []byte("file"), Mode: 0644}
	tree["fixture/.zshrc"] = &fstest.MapFile{Data: []byte("export PATH=\"$HOME/bin:$PATH\"\nexport PATH=\"$HOME/bin:$PATH\"\nexport PATH=\"$HOME/file:$PATH\"\n")}
	if code := runCLI([]string{"fix", "--plan", "--only", "path", "--json"}, cfg, x); code != 0 {
		t.Fatalf("code=%d err=%s", code, errout)
	}
	var view struct {
		Actions []model.Action `json:"actions"`
	}
	if err := json.Unmarshal(out.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	reasons := map[string]bool{}
	for _, a := range view.Actions {
		reasons[a.Edit.Reason] = true
	}
	if !reasons["path-duplicate"] || !reasons["path-not-a-dir"] {
		t.Fatalf("actions=%+v", view.Actions)
	}
}

type failingFixProbe struct{ calls int }

func (p *failingFixProbe) Run(name string, args ...string) run.Result {
	p.calls++
	if p.calls > 1 {
		return run.Result{Err: errors.New("fixture shell failure")}
	}
	return run.Result{Stdout: run.TracePathMarker + "/usr/bin:/bin:/fixture/missing\n__MUSTER_RESOLUTION_END__\n", Stderr: "+/fixture/.zshrc:1> export 'PATH=/usr/bin:/bin:/fixture/missing'\n"}
}
func TestFixRCShellVerificationFailureRollsBackAndReturnsOne(t *testing.T) {
	cfg, x, runner, _, errout := versionCLI(t)
	cfg.Path = "/fixture/missing"
	original := []byte("export PATH=\"$HOME/missing:$PATH\"\n")
	cfg.FS.(versionFixtureFS).tree["fixture/.zshrc"] = &fstest.MapFile{Data: bytes.Clone(original), Mode: 0644}
	x.tty = true
	x.in = bufio.NewReader(strings.NewReader("y\n"))
	probe := &failingFixProbe{}
	x.engine.Reader = probe
	if code := runCLI([]string{"fix", "--only", "path"}, cfg, x); code != 1 || len(runner.writes) != 0 {
		t.Fatalf("code=%d writes=%v err=%s", code, runner.writes, errout)
	}
	after, err := cfg.FS.ReadFile("/fixture/.zshrc")
	if err != nil || !bytes.Equal(original, after) || probe.calls != 2 || !strings.Contains(errout.String(), report.RCRolledBack) {
		t.Fatalf("rollback=%q err=%v probes=%d output=%s", after, err, probe.calls, errout)
	}
}

func TestBeaverProfileForConsolidatedFixPlanGoesToStderr(t *testing.T) {
	t.Setenv("BEAVER_PROFILE", "1")
	cfg, x, _, out, errout := versionCLI(t)
	if code := runCLI([]string{"fix", "--plan", "--json"}, cfg, x); code != 0 || !json.Valid(out.Bytes()) || !strings.Contains(errout.String(), "profile stage=") {
		t.Fatalf("code=%d out=%s err=%s", code, out, errout)
	}
}

func TestListHidesSystemByDefaultButRetainsSourceCounts(t *testing.T) {
	for _, tc := range []struct {
		args   []string
		system bool
	}{{[]string{"list", "--json"}, false}, {[]string{"list", "--all", "--json"}, true}, {[]string{"list", "--source", "system", "--json"}, true}} {
		cfg, x, _, out, errout := versionCLI(t)
		cfg.Path = "/fixture/bin:/usr/bin"
		tree := cfg.FS.(versionFixtureFS).tree
		tree["fixture/bin/user-tool"] = &fstest.MapFile{Mode: 0755}
		tree["usr/bin/system-tool"] = &fstest.MapFile{Mode: 0755}
		if code := runCLI(tc.args, cfg, x); code != 0 {
			t.Fatalf("%v code=%d err=%s", tc.args, code, errout)
		}
		var r model.Report
		if err := json.Unmarshal(out.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, tool := range r.Tools {
			if tool.Name == "system-tool" {
				found = true
			}
		}
		if found != tc.system || r.SourceCounts["system"] == 0 {
			t.Fatalf("%v found=%v counts=%v", tc.args, found, r.SourceCounts)
		}
	}
}
