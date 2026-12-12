package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/run"
	"github.com/Feng6611/beaver/internal/scan"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

// emptyFS deliberately exposes no host files, including the developer's HOME.
type emptyFS struct{}

func (emptyFS) ReadHead(string, int) ([]byte, error)  { return nil, os.ErrNotExist }
func (emptyFS) ReadFile(string) ([]byte, error)       { return nil, os.ErrNotExist }
func (emptyFS) ReadDir(string) ([]os.DirEntry, error) { return nil, os.ErrNotExist }
func (emptyFS) Stat(string) (os.FileInfo, error)      { return nil, os.ErrNotExist }
func (emptyFS) EvalSymlinks(string) (string, error)   { return "", os.ErrNotExist }
func (emptyFS) Glob(string) ([]string, error)         { return nil, nil }

type emptyRunner struct{}

func (emptyRunner) Run(n string, args ...string) run.Result {
	if n == "zsh" {
		return run.Result{Stdout: run.TracePathMarker + "\n"}
	}
	return run.Result{}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("closed output") }
func TestCLI(t *testing.T) {
	for _, tt := range []struct {
		args []string
		code int
	}{
		{nil, 2}, {[]string{"fix"}, 2}, {[]string{"why"}, 2}, {[]string{"why", "x;exit"}, 2}, {[]string{"doctor", "--all"}, 2},
		{[]string{"list", "--unknown"}, 2}, {[]string{"--version"}, 0}, {[]string{"--help"}, 0},
		{[]string{"why", "node", "--all"}, 1}, {[]string{"doctor", "--verbose"}, 0}, {[]string{"fix", "--plan", "--verbose"}, 0}, {[]string{"list", "--verbose"}, 2},
		{[]string{"list", "--json"}, 0}, {[]string{"why", "node", "--trace-shell", "--json"}, 1}, {[]string{"fix", "--plan", "node"}, 0},
	} {
		var out, errout bytes.Buffer
		cfg := scan.Config{FS: emptyFS{}, Runner: emptyRunner{}, Home: "/fixture"}
		if got := execute(tt.args, &out, &errout, cfg); got != tt.code {
			t.Errorf("%v: got %d want %d", tt.args, got, tt.code)
		}
	}
}
func TestOutputFailure(t *testing.T) {
	cfg := scan.Config{FS: emptyFS{}, Runner: emptyRunner{}, Home: "/fixture"}
	if execute([]string{"list"}, brokenWriter{}, io.Discard, cfg) != 1 {
		t.Fatal("write failure must exit 1")
	}
}
func TestWhyMultipleCopiesExits10(t *testing.T) {
	r := model.Report{ScanStatus: "complete", Tools: []model.Tool{{Copies: []model.Copy{{UnitID: "one", Level: "active"}, {UnitID: "two", Level: "in-use"}}}}}
	if got := exitCode(r, "why"); got != 0 {
		t.Fatal(got)
	}
	r.ScanStatus = "partial"
	if got := exitCode(r, "why"); got != 11 {
		t.Fatal(got)
	}
}
func TestExitPrecedence(t *testing.T) {
	for _, tt := range []struct {
		r    model.Report
		cmd  string
		want int
	}{
		{model.Report{ScanStatus: "partial", Findings: []model.Finding{{Kind: "path-duplicate"}}}, "doctor", 11},
		{model.Report{ScanStatus: "complete", Findings: []model.Finding{{Kind: "path-duplicate"}}}, "doctor", 10},
		{model.Report{ScanStatus: "complete", Tools: []model.Tool{{Copies: []model.Copy{{Level: "review"}}}}}, "why", 0},
		{model.Report{ScanStatus: "complete", Tools: []model.Tool{{Copies: []model.Copy{{Level: "protected"}}}}}, "why", 0},
		{model.Report{ScanStatus: "complete", Findings: []model.Finding{{Kind: "path-duplicate"}}}, "list", 0},
	} {
		if got := exitCode(tt.r, tt.cmd); got != tt.want {
			t.Fatalf("got %d want %d", got, tt.want)
		}
	}
}

func TestProfileUsesStderrAndPreservesJSON(t *testing.T) {
	t.Setenv("BEAVER_PROFILE", "1")
	var out, errout bytes.Buffer
	cfg := scan.Config{FS: emptyFS{}, Runner: emptyRunner{}, Home: "/fixture"}
	if code := execute([]string{"list", "--json"}, &out, &errout, cfg); code != 0 {
		t.Fatal(code)
	}
	if !json.Valid(out.Bytes()) || !strings.Contains(errout.String(), "profile stage=discovery_metadata") || !strings.Contains(errout.String(), "profile stage=plan_render") {
		t.Fatal("profiling corrupted output or omitted stages")
	}
}

func TestWhyAliasesDoNotCountAsDuplicates(t *testing.T) {
	r := model.Report{ScanStatus: "complete", Tools: []model.Tool{{Copies: []model.Copy{{UnitID: "same", Level: "active"}, {UnitID: "same", Level: "in-use"}}}}}
	if got := exitCode(r, "why"); got != 0 {
		t.Fatal(got)
	}
}

func TestProfileStaysOnStderrForEveryCommand(t *testing.T) {
	for _, args := range [][]string{{"why", "node"}, {"list"}, {"doctor"}, {"fix", "--plan"}, {"why", "node", "--json"}, {"list", "--json"}, {"doctor", "--json"}, {"fix", "--plan", "--json"}} {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			t.Setenv("BEAVER_PROFILE", "1")
			var stdout, stderr bytes.Buffer
			injectedCalled := false
			cfg := scan.Config{FS: emptyFS{}, Runner: emptyRunner{}, Home: "/fixture", Profile: func(string, time.Duration) { injectedCalled = true; stdout.WriteString("profile leak") }}
			if code := execute(args, &stdout, &stderr, cfg); code != 0 && !(args[0] == "why" && code == 1) {
				t.Fatal(code)
			}
			if injectedCalled || strings.Contains(stdout.String(), "profile ") || !strings.Contains(stderr.String(), "profile stage=") {
				t.Fatalf("stdout=%s stderr=%s", stdout.String(), stderr.String())
			}
			if args[len(args)-1] == "--json" && !json.Valid(stdout.Bytes()) {
				t.Fatal("stdout is not JSON")
			}
		})
	}
}
func TestProfileDisabledByDefault(t *testing.T) {
	t.Setenv("BEAVER_PROFILE", "")
	var out, errout bytes.Buffer
	cfg := scan.Config{FS: emptyFS{}, Runner: emptyRunner{}, Home: "/fixture"}
	execute([]string{"list"}, &out, &errout, cfg)
	if strings.Contains(out.String(), "profile ") || errout.Len() != 0 {
		t.Fatal("unexpected diagnostics")
	}
}

func TestNeedsMigration(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want bool
	}{
		{[]string{"list"}, false}, {[]string{"history"}, false}, {[]string{"clean", "--plan"}, false},
		{[]string{"fix", "--plan"}, false}, {[]string{"upgrade", "--plan"}, false},
		{[]string{"fix"}, true}, {[]string{"clean"}, false}, {[]string{"undo"}, true},
		{[]string{"upgrade", "--apply"}, true}, {[]string{"remove", "--help"}, false},
	} {
		if got := needsMigration(tc.args); got != tc.want {
			t.Errorf("%v: %v", tc.args, got)
		}
	}
}

func TestLegacyMusterProfileIsIgnored(t *testing.T) {
	t.Setenv("BEAVER_PROFILE", "")
	t.Setenv("MUSTER_PROFILE", "1")
	var out, errout bytes.Buffer
	cfg := scan.Config{FS: emptyFS{}, Runner: emptyRunner{}, Home: "/fixture"}
	if code := execute([]string{"list"}, &out, &errout, cfg); code != 0 || strings.Contains(errout.String(), "profile stage=") {
		t.Fatalf("code=%d err=%s", code, &errout)
	}
}

func TestVersionDefaultsToDev(t *testing.T) {
	var out, errout bytes.Buffer
	cfg := scan.Config{FS: emptyFS{}, Runner: emptyRunner{}, Home: "/fixture"}
	if code := execute([]string{"--version"}, &out, &errout, cfg); code != 0 || out.String() != "beaver dev\n" {
		t.Fatalf("code=%d out=%q err=%q", code, out.String(), errout.String())
	}
}
