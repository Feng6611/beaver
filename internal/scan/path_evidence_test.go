package scan

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
)

func TestPathStaticLocationsAndJSONCompatibility(t *testing.T) {
	s := Scanner{Config: Config{Home: "/fixture"}, configs: map[string]string{
		"/fixture/.zshrc":    "export PATH=$HOME/.local/bin:$PATH\n# PATH=~/.local/bin\nexport PATH=~/.local/bin:$PATH\n",
		"/fixture/.zprofile": "export PATH=$HOME/.local/bin:$PATH\n",
	}}
	got, count := s.pathSourceLocations("/fixture/.local/bin")
	if count != 3 || len(got) != 3 || !strings.Contains(got[0], ".zprofile:1") || !strings.Contains(got[2], ".zshrc:3") {
		t.Fatal(got)
	}
	before := model.Finding{Kind: "path-duplicate", Path: "/fixture/.local/bin", Source: "unknown"}
	after := before
	after.SourceLocations = got
	a, _ := json.Marshal(before)
	b, _ := json.Marshal(after)
	if string(a) != string(b) {
		t.Fatal("text evidence changed JSON")
	}
}

func TestFrameworkRootReference(t *testing.T) {
	root := "/Library/Frameworks/Python.framework/Versions/3.10"
	location := "/fixture/Library/Application Support/Code/User/settings.json"
	s := Scanner{Config: Config{Home: "/fixture"}, configs: map[string]string{location: `{"python.defaultInterpreterPath":"` + root + `"}`}}
	c := model.Copy{Path: root + "/bin/python3.10", RealPath: root + "/bin/python3.10", Channel: "pkg"}
	s.references(&c)
	if len(c.References) != 1 || c.References[0].Location != location {
		t.Fatal(c.References)
	}
}

func TestDoctorFoldsMissingSystemPathsFromStaticFiles(t *testing.T) {
	cfg, runner := fixture(t)
	t.Setenv("COLUMNS", "180")
	systemMissing := []struct{ path, origin string }{
		{"/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/local/bin", "/etc/paths.d/10-cryptex:1"},
		{"/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/bin", "/etc/paths.d/10-cryptex:2"},
		{"/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/appleinternal/bin", "/etc/paths.d/10-cryptex:3"},
		{"/opt/pmk/bin", "/etc/paths.d/10-pmk-global:1"},
	}
	for _, entry := range systemMissing {
		cfg.Path += ":" + entry.path
	}
	cfg.Path += ":/opt/pmk/bin:/Library/Apple/usr/bin:/home/missing-user-bin"
	r := Scan(cfg)
	missing := map[string]string{}
	sources := map[string]string{}
	for _, finding := range r.Findings {
		if finding.Kind == "path-missing-dir" {
			missing[finding.Path] = finding.Source
		}
		if finding.Path == "/Library/Apple/usr/bin" {
			t.Errorf("existing rvictl directory reported as a finding: %+v", finding)
		}
	}
	for _, tool := range r.Tools {
		for _, c := range tool.Copies {
			sources[c.Path] = c.PathSource
		}
	}
	if sources["/Library/Apple/usr/bin/rvictl"] != "/etc/paths.d/100-rvictl:1" || sources["/usr/bin/python3"] != "/etc/paths:1" {
		t.Errorf("sources for rvictl and system python = %q, %q", sources["/Library/Apple/usr/bin/rvictl"], sources["/usr/bin/python3"])
	}
	for _, entry := range systemMissing {
		if strings.Contains(entry.origin, "10-cryptex") {
			if missing[entry.path] != "" {
				t.Errorf("cryptex should be excluded: %s", entry.path)
			}
			continue
		}
		if missing[entry.path] != entry.origin {
			t.Errorf("%s source = %q, want %q", entry.path, missing[entry.path], entry.origin)
		}
	}
	var normal, verbose bytes.Buffer
	if err := report.WriteWithOptions(&normal, r, "doctor", report.TextOptions{Home: cfg.Home}, false); err != nil {
		t.Fatal(err)
	}
	if err := report.WriteWithOptions(&verbose, r, "doctor", report.TextOptions{Home: cfg.Home, Verbose: true}, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(normal.String(), fmt.Sprintf(report.SystemMissingPathsCount, 5)) ||
		!strings.Contains(normal.String(), "~/missing-user-bin") {
		t.Errorf("default doctor:\n%s", normal.String())
	}
	for _, entry := range systemMissing {
		if strings.Contains(entry.origin, "10-cryptex") {
			if strings.Contains(verbose.String(), entry.path) {
				t.Errorf("cryptex visible: %s", entry.path)
			}
			continue
		}
		if strings.Contains(normal.String(), entry.path) ||
			!strings.Contains(verbose.String(), entry.path) ||
			!strings.Contains(verbose.String(), entry.origin) {
			t.Errorf("wrong visibility or source for %s", entry.path)
		}
	}
	for _, call := range runner.calls {
		if strings.HasPrefix(call, "zsh ") {
			t.Fatalf("static scan started a shell: %s", call)
		}
	}
}
