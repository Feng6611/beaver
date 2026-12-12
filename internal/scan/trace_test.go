package scan

import (
	"encoding/json"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/run"
	"os"
	"strings"
	"testing"
)

func TestTraceOrigins(t *testing.T) {
	b, e := os.ReadFile("../../testdata/trace/startup.txt")
	if e != nil {
		t.Fatal(e)
	}
	sources, path := parseShellTrace(string(b), "/usr/bin:/bin", nil)
	for dir, want := range map[string]string{"/usr/bin": "", "/global/bin": "/etc/zshenv:2", "/opt/homebrew/bin": "/home/.zprofile:4", "/with space/bin": "/home/.zprofile:4", "/usr/bin/python": "/home/.zshrc:9", "/home/.local/bin": "/home/.zshrc:12", "/another space/bin": "/home/.zshrc:12"} {
		if sources[dir] != want {
			t.Errorf("%s: got %q want %q", dir, sources[dir], want)
		}
	}
	if !strings.HasPrefix(path, "/home/.local/bin:") {
		t.Fatal(path)
	}
}
func TestDefaultDoesNotRunShell(t *testing.T) {
	cfg, r := fixture(t)
	cfg.Why = "node"
	got := Scan(cfg)
	if got.ScanStatus != "complete" {
		t.Fatal(got.SkippedSources)
	}
	for _, call := range r.calls {
		if strings.HasPrefix(call, "zsh ") {
			t.Fatal(call)
		}
	}
}
func TestTraceIsExplicitAndTimeoutIsPartial(t *testing.T) {
	cfg, r := fixture(t)
	cfg.Why = "node"
	cfg.TraceShell = true
	Scan(cfg)
	count := 0
	for _, call := range r.calls {
		if strings.HasPrefix(call, "zsh ") {
			count++
			if call != "zsh -xlic "+run.TraceScript {
				t.Fatal(call)
			}
		}
	}
	if count != 1 {
		t.Fatal(r.calls)
	}
}

func TestTraceFailuresArePartial(t *testing.T) {
	for _, timeout := range []bool{false, true} {
		cfg, r := fixture(t)
		cfg.Why = "node"
		cfg.TraceShell = true
		r.traceTimeout = timeout
		r.traceFailure = !timeout
		got := Scan(cfg)
		if got.ScanStatus != "partial" || len(got.SkippedSources) == 0 {
			t.Fatal("trace failure concealed")
		}
	}
}

func TestCleanShellSourcesAndSessionDifference(t *testing.T) {
	cfg, r := fixture(t)
	b, e := os.ReadFile("../../testdata/trace/clean/comparison.json")
	if e != nil {
		t.Fatal(e)
	}
	var want struct {
		Current   string            `json:"current_path"`
		Clean     string            `json:"clean_path"`
		Sources   map[string]string `json:"sources"`
		NewPath   string            `json:"new_path"`
		NewSource string            `json:"new_source"`
	}
	if e = json.Unmarshal(b, &want); e != nil {
		t.Fatal(e)
	}
	trace, e := os.ReadFile("../../testdata/trace/clean/startup.txt")
	if e != nil {
		t.Fatal(e)
	}
	cfg.Path = want.Current
	cfg.Why = "python3"
	cfg.TraceShell = true
	r.traceText = string(trace)
	r.tracePath = want.Clean
	got := Scan(cfg)
	if got.ScanStatus != "complete" {
		t.Fatal(got.SkippedSources)
	}
	s := Scanner{Config: cfg, report: got}
	s.compareCleanTrace(string(trace), want.Clean)
	for dir, source := range want.Sources {
		if s.sources[dir] != source {
			t.Errorf("%s: got %q want %q", dir, s.sources[dir], source)
		}
	}
	if s.Path != want.Current {
		t.Fatal("trace changed current-session resolution")
	}
	count := 0
	for _, f := range got.Findings {
		if f.Kind == "path-not-in-current-session" {
			count++
			if f.Path != want.NewPath || f.Source != want.NewSource {
				t.Fatal(f)
			}
		}
		if f.Path == "/logout-only/bin" {
			t.Fatal("logout file contaminated startup path")
		}
	}
	if count != 1 {
		t.Fatal(got.Findings)
	}
}
func TestCleanTraceRetainsCurrentActiveCopy(t *testing.T) {
	cfg, r := fixture(t)
	cfg.Why = "node"
	cfg.TraceShell = true
	r.tracePath = "/usr/local/bin"
	r.traceText = "+/home/.zprofile:2> PATH=/usr/local/bin"
	got := Scan(cfg)
	for _, tool := range got.Tools {
		for _, c := range tool.Copies {
			if c.Resolution == "active" {
				if c.Path != "/home/.nvm/versions/node/v22.22.1/bin/node" || c.PathSource != "inherited" {
					t.Fatal(c)
				}
				return
			}
		}
	}
	t.Fatal("active node disappeared")
}
func TestTraceMissingFinalPathIsPartial(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.Why = "node"
	cfg.TraceShell = true
	cfg.Runner = missingMarkerRunner{}
	if got := Scan(cfg); got.ScanStatus != "partial" {
		t.Fatal(got.ScanStatus)
	}
}

type missingMarkerRunner struct{}

func (missingMarkerRunner) Run(string, ...string) run.Result { return run.Result{} }

func TestDuplicateTraceRequiresAnEarlierExecutedLine(t *testing.T) {
	const file = "/fixture/.zshrc"
	const first = "+/fixture/.zshrc:9> export PATH=/bin:/valid\n"
	const later = "+/fixture/.zshrc:12> export PATH=/bin:/valid:/valid\n"
	earlier := []model.RCLocation{{Path: file, Line: 9}}
	if !TraceHasPathExport(first+later, file, 12, "/valid", earlier) {
		t.Fatal("executed duplicate was not verified")
	}
	if TraceHasPathExport(later+first, file, 12, "/valid", earlier) || TraceHasPathExport(later, file, 12, "/valid", earlier) {
		t.Fatal("accepted the first effective line as a duplicate")
	}
}

func TestWhyTraceIgnoresCommentedAssignmentsAndKeepsLine(t *testing.T) {
	b, err := os.ReadFile("../../testdata/trace/commented.txt")
	if err != nil {
		t.Fatal(err)
	}
	origins, _ := parseShellTrace(string(b), "/usr/bin:/bin", nil)
	if origins["/ignored/bin"] != "" || origins["/valid/bin"] != "/home/.zshrc:4" {
		t.Fatal(origins)
	}
}
