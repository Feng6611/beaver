package scan

import (
	"encoding/json"
	"errors"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/rules"
	"github.com/Feng6611/beaver/internal/run"
	"os"
	"strings"
	"testing"
)

func TestPythonShebangFixtures(t *testing.T) {
	b, e := os.ReadFile("../../testdata/pip-scripts/cases.json")
	if e != nil {
		t.Fatal(e)
	}
	var cases []struct {
		File        string `json:"file"`
		Interpreter string `json:"interpreter"`
	}
	if e = json.Unmarshal(b, &cases); e != nil {
		t.Fatal(e)
	}
	for _, tt := range cases {
		t.Run(tt.File, func(t *testing.T) {
			head, e := os.ReadFile("../../testdata/pip-scripts/" + tt.File)
			if e != nil {
				t.Fatal(e)
			}
			if got := pythonScriptInterpreter(head); got != tt.Interpreter {
				t.Fatalf("got %q want %q", got, tt.Interpreter)
			}
		})
	}
}
func TestPipScriptHasConservativeOwnerAndNoAction(t *testing.T) {
	cfg, r := fixture(t)
	cfg.Why = "pymupdf"
	got := Scan(cfg)
	if len(got.Tools) != 1 || len(got.Tools[0].Copies) != 1 {
		t.Fatal(got.Tools)
	}
	c := got.Tools[0].Copies[0]
	if c.Channel != "pip-script" || c.OwnerDetail != "/opt/homebrew/opt/python@3.13/bin/python3.13" || c.UpdateBy != "pip" || c.Version != nil || c.RealPath != c.Path {
		t.Fatal(c)
	}
	c.Resolution = "shadowed"
	if level, _ := rules.Classify(c); level != "untouched" {
		t.Fatal(level)
	}
	// Even a duplicated inactive pip script is never an automatic removal target.
	got.Tools[0].Copies[0] = c
	other := c
	other.ID = "pymupdf#2"
	other.UnitID = "other"
	got.Tools[0].Copies = append(got.Tools[0].Copies, other)
	if a := rules.Plan(got); len(a) != 0 {
		t.Fatal(a)
	}
	for _, call := range r.calls {
		if strings.HasPrefix(call, "python") || strings.HasPrefix(call, "/opt/homebrew/opt/python") {
			t.Fatal("interpreter executed", call)
		}
	}
}

type pipReceiptRunner struct {
	run.Runner
	failed bool
}

func (r pipReceiptRunner) Run(name string, args ...string) run.Result {
	if name == "pkgutil" {
		if r.failed {
			return run.Result{Err: errors.New("fixture error")}
		}
		switch args[0] {
		case "--pkg-info":
			return run.Result{Stdout: "volume: /\nlocation: /"}
		case "--files":
			return run.Result{Stdout: "opt/homebrew/bin/pymupdf"}
		}
		return run.Result{Stdout: "pkgid: fixture.python-script\npkg-version: 1.0"}
	}
	return r.Runner.Run(name, args...)
}
func TestPipDetectionDoesNotOverrideInstallerOwnership(t *testing.T) {
	for _, tt := range []struct {
		name, path, want string
		pkg, failed      bool
	}{
		{"brew owned", "/opt/homebrew/Cellar/python/3.13.1/bin/package-script", "brew-formula", false, false},
		{"pkg owned", "/opt/homebrew/bin/pymupdf", "pkg", true, false},
		{"pkg lookup failed", "/opt/homebrew/bin/pymupdf", "manual", true, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg, r := fixture(t)
			if tt.pkg {
				cfg.Runner = pipReceiptRunner{Runner: r, failed: tt.failed}
			}
			s := Scanner{Config: cfg, brewPrefix: "/opt/homebrew", pkgReceipts: map[string]map[string]string{}}
			c := model.Copy{Path: tt.path, RealPath: tt.path, Channel: "manual", UpdateBy: "unknown"}
			s.classify(&c)
			if c.Channel != tt.want {
				t.Fatal(c)
			}
		})
	}
}
