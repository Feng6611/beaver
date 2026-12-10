package scan

import (
	"os"
	"strings"
	"testing"
)

func TestTraceOrigins(t *testing.T) {
	b, e := os.ReadFile("../../testdata/trace/startup.txt")
	if e != nil {
		t.Fatal(e)
	}
	sources, path := parseShellTrace(string(b), "/home", "/usr/bin:/bin")
	for dir, want := range map[string]string{"/usr/bin": "inherited", "/global/bin": "inherited", "/opt/homebrew/bin": "/home/.zprofile:4", "/with space/bin": "/home/.zprofile:4", "/usr/bin/python": "/home/.zshrc:9", "/home/.local/bin": "/home/.zshrc:12", "/another space/bin": "/home/.zshrc:12"} {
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
			if call != "zsh -xlic exit" {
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
