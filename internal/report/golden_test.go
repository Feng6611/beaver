package report

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Feng6611/muster/internal/model"
)

var update = flag.Bool("update", false, "update text golden files")

func textFixture() model.Report {
	v := func(s string) *string { return &s }
	copies := []model.Copy{
		{ID: "node#1", UnitID: "active", Path: "/fixture/.nvm/versions/node/v22/bin/node", Channel: "nvm-node", Version: v("22.1"), OnPath: true, Resolution: "active", Level: "active", Running: true, PathSource: "/fixture/.zshrc:3", References: []model.Reference{{Kind: "path-reference", Location: "/fixture/Library/LaunchAgents/gateway.plist"}, {Kind: "version-selector", Location: "/fixture/project/.nvmrc"}}},
		{ID: "node#2", UnitID: "pkg", Path: "/usr/local/bin/node", Channel: "pkg", Version: v("20.5"), OnPath: true, Resolution: "shadowed", Level: "review", TakesWithIt: []string{"pnpm", "mcp-remote", "context7", "other"}, References: []model.Reference{{Location: "/fixture/a.json"}, {Location: "/fixture/b.json"}, {Location: "/fixture/c.json"}, {Location: "/fixture/d.json"}}, PathSource: "/etc/paths"},
		{ID: "node#3", UnitID: "old", Path: "/fixture/.nvm/versions/node/very-long-version-directory-with-emoji-猫-and-more-path-components/bin/node", Channel: "nvm-node", Version: v("18.1"), OnPath: true, Resolution: "shadowed", Level: "removable", PathSource: "inherited"},
		{ID: "node#4", UnitID: "app", Path: "/Applications/Example.app/Contents/MacOS/node", Channel: "app-bundled", Version: v("20"), Level: "app-bundled", Resolution: "not-on-path"},
		{ID: "node#5", UnitID: "unlinked", Path: "/fixture/unlinked/bin/node", Channel: "manual", Level: "untouched", Resolution: "not-on-path"},
	}
	r := model.Report{Schema: 1, ScanStatus: "complete", Tools: []model.Tool{{Name: "node", ActiveCopyID: "node#1", Copies: copies}, {Name: "solo", Copies: []model.Copy{{ID: "solo#1", UnitID: "solo", Path: "/usr/bin/solo", Channel: "system", Level: "protected", OnPath: true, Resolution: "active"}}}}, SourceCounts: map[string]int{"nvm-node": 2, "pkg": 1, "manual": 1, "system": 1, "app-bundled": 1}, Findings: []model.Finding{
		{Kind: "path-duplicate", Path: "/fixture/.local/bin", Source: "/fixture/.zshrc:9", SourceLocations: []string{"/fixture/.zshrc:9", "/fixture/.zprofile:2"}},
		{Kind: "path-duplicate", Path: "/fixture/.local/bin", Source: "/fixture/.zshrc:12"},
		{Kind: "path-not-a-dir", Path: "/usr/bin/python", Source: "/fixture/.zshrc:9", SourceLocations: []string{fmt.Sprintf(StaticPathSource, "/fixture/.zshrc", 9)}},
		{Kind: "path-not-a-dir", Path: "/usr/bin/python", Source: "/fixture/.zshrc:10"},
		{Kind: "path-not-a-dir", Path: "/usr/bin/python", Source: "/fixture/.zshrc:11"},
		{Kind: "path-not-a-dir", Path: "/usr/bin/python", Source: "/fixture/.zshrc:12"},
		{Kind: "path-duplicate", Path: "/usr/bin/python", Source: "/fixture/.zshrc:10"},
		{Kind: "path-duplicate", Path: "/usr/bin/python", Source: "/fixture/.zshrc:11"},
		{Kind: "path-duplicate", Path: "/usr/bin/python", Source: "/fixture/.zshrc:12"},
		{Kind: "path-missing-dir", Path: "/opt/pmk", Source: "/etc/paths.d/pmk:1", SourceLocations: []string{fmt.Sprintf(StaticPathSource, "/etc/paths.d/pmk", 1)}},
		{Kind: "path-duplicate", Path: "/opt/pmk", Source: "/etc/paths.d/pmk:1"},
		{Kind: "path-missing-dir", Path: "/System/cryptex", Source: "/etc/paths:3", SourceLocations: []string{fmt.Sprintf(StaticPathSource, "/etc/paths", 3)}},
		{Kind: "path-missing-dir", Path: "/fixture/a-very-long-directory-name/another-long-directory-name/yet-another-directory/missing", Source: "/fixture/.zshrc:20"},
	}}
	for _, c := range copies {
		r.Units = append(r.Units, model.InstallUnit{ID: c.UnitID, Root: filepath.Dir(c.Path), Kind: c.Channel, Copies: []model.UnitCopy{{Name: "node", ID: c.ID, Path: c.Path}}})
	}
	r.Units[0].Notes = []string{UnitUsed}
	r.Units[3].Notes = []string{UnitProtected}
	r.Units[4].Notes = []string{ReasonNoOwner}
	r.Actions = []model.Action{
		{UnitID: "old", Command: "npm --prefix '/fixture/prefix with space' uninstall --global '@scope/pkg'", Reversible: true, Copies: []model.UnitCopy{{Name: "node", Path: copies[2].Path}}},
		{UnitID: "pkg", Action: "review", Path: "/usr/local/bin", TakesWithIt: copies[1].TakesWithIt},
	}
	r.UnitAssessments = map[string]model.UnitAssessment{
		"active":   {InPlan: true, KeptReason: UnitUsed},
		"pkg":      {InPlan: true, ReferenceLocation: "/fixture/a.json", Action: &r.Actions[1]},
		"old":      {InPlan: true, Action: &r.Actions[0]},
		"app":      {InPlan: true, Protected: true, KeptReason: UnitProtected},
		"unlinked": {InPlan: true},
	}
	return r
}
func TestTextGolden(t *testing.T) {
	t.Setenv("COLUMNS", "100")
	t.Setenv("NO_COLOR", "")
	for _, tc := range []struct {
		name, command         string
		all, verbose, partial bool
	}{
		{"why_summary", "why", false, false, false}, {"why", "why", false, false, false}, {"why_all", "why", true, false, false},
		{"doctor_attention", "doctor", false, false, false}, {"doctor_attention_all", "doctor", true, false, false}, {"doctor_clean", "doctor", false, false, false}, {"doctor", "doctor", false, false, false}, {"doctor_verbose", "doctor", false, true, false},
		{"list", "list", false, false, false}, {"list_all", "list", true, false, false},
		{"fix_plan_references", "fix", false, true, false}, {"fix_plan", "fix", false, false, false}, {"fix_plan_verbose", "fix", false, true, false},
		{"why_partial", "why", false, false, true}, {"doctor_clear", "doctor", false, false, false}, {"doctor_updates", "doctor", false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := textFixture()
			if strings.HasPrefix(tc.name, "doctor_attention") {
				r = attentionFixture()
				t.Setenv("COLUMNS", "110")
			}
			if tc.name == "fix_plan_references" {
				r = planReviewFixture()
			}
			if tc.name == "why_summary" {
				r = whySummaryFixture()
			}
			if tc.command == "why" {
				r.Tools = r.Tools[:1]
			}
			if tc.partial {
				r.ScanStatus = "partial"
				r.SkippedSources = []string{"one", "two", "three", "four", "five"}
			}
			if tc.name == "doctor_updates" {
				r.Findings = append(r.Findings, model.Finding{Kind: "tap-untrusted", Path: "example-tool"})
			}
			if tc.name == "doctor_clean" {
				fixture, err := os.ReadFile("../../testdata/units/clean.json")
				if err != nil {
					t.Fatal(err)
				}
				r = model.Report{}
				if err = json.Unmarshal(fixture, &r); err != nil {
					t.Fatal(err)
				}
			}
			if tc.name == "doctor_clear" {
				r = model.Report{ScanStatus: "complete"}
			}
			var b bytes.Buffer
			if err := WriteWithOptions(&b, r, tc.command, TextOptions{All: tc.all, Verbose: tc.verbose, Home: "/fixture"}, false); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join("../../testdata/golden", tc.name+".txt")
			if *update {
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, b.Bytes(), 0644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(want, b.Bytes()) {
				t.Fatalf("golden mismatch; run go test ./internal/report -update\n%s", b.String())
			}
			if strings.Contains(b.String(), "\x1b") || strings.Contains(b.String(), "/fixture/") && tc.command != "fix" {
				t.Fatal("color or unabbreviated HOME")
			}
		})
	}
}
func TestTextPresentationBoundaries(t *testing.T) {
	t.Setenv("COLUMNS", "100")
	t.Setenv("NO_COLOR", "")
	r := textFixture()
	var b bytes.Buffer
	_ = WriteWithOptions(&b, r, "why", TextOptions{Home: "/fixture"}, false)
	text := b.String()
	if strings.Count(text, "↳") != 5 {
		t.Fatalf("evidence limit: %s", text)
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "bin/node") && !strings.Contains(line, "↳") && utf8.RuneCountInString(line) > 100 {
			t.Fatalf("row width: %s", line)
		}
	}
	if !strings.Contains(text, "…") || !strings.Contains(text, "+1") || !strings.Contains(text, "2 off-PATH") {
		t.Fatal(text)
	}
	b.Reset()
	_ = WriteWithOptions(&b, r, "doctor", TextOptions{Home: "/fixture"}, false)
	text = b.String()
	if strings.Count(text, "duplicate") != 2 || !strings.Contains(text, "×3") || !strings.Contains(text, "~/.zshrc:9-12") || strings.Contains(text, "/opt/pmk") {
		t.Fatal(text)
	}
	for _, cmd := range []string{"why", "doctor", "list", "fix"} {
		var a, b bytes.Buffer
		_ = WriteWithOptions(&a, r, cmd, TextOptions{}, true)
		_ = WriteWithOptions(&b, r, cmd, TextOptions{Verbose: true, Home: "/other"}, true)
		if !bytes.Equal(a.Bytes(), b.Bytes()) {
			t.Fatalf("presentation changed JSON: %s", cmd)
		}
	}
}
func TestWidthAndStyles(t *testing.T) {
	if got := middle("abcdef猫hijk", 7); got != "abc…ijk" {
		t.Fatal(got)
	}
	p := textRenderer{color: true}
	if p.style("●", "1") != "\x1b[1m●\x1b[0m" {
		t.Fatal("style")
	}
	p.color = false
	if p.style("●", "1") != "●" {
		t.Fatal("plain")
	}
}

func TestColorRequiresTTYAndAbsentNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	if textColor(os.ModeCharDevice, true) {
		t.Fatal("empty NO_COLOR must disable color")
	}
	if err := os.Unsetenv("NO_COLOR"); err != nil {
		t.Fatal(err)
	}
	if !textColor(os.ModeCharDevice, true) || textColor(0, true) || textColor(os.ModeCharDevice, false) {
		t.Fatal("TTY/stdout color gating")
	}
}

func TestUpdateTextGolden(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	rows := []model.Update{
		{Name: "@google/gemini-cli", Kind: "npm-global", UnitID: "npm-global:internal", Current: "0.20.0", Latest: "0.21.0", Change: "minor", Selected: true, NodeVersion: "20.9.0"},
		{Name: "@google/gemini-cli", Kind: "npm-global", Current: "0.20.1", Latest: "0.21.0", Change: "minor", Selected: true, NodeVersion: "22.22.1"},
		{Name: "jq", Kind: "brew-formula", UnitID: "brew-formula:internal", Current: "1.7.0", Latest: "1.7.1", Change: "patch", Selected: true},
		{Name: "ripgrep", Kind: "brew-formula", Current: "14.0.0", Latest: "15.0.0", Change: "major"},
		{Name: "Dia", Kind: "sparkle", Current: "1.4.0", Blocked: SelfUpdating},
		{Name: "Editor", Kind: "brew-cask", Current: "1.4.0", Latest: "1.5.0", Blocked: SelfUpdating},
		{Name: "Pinned package", Kind: "brew-formula", Current: "1.0.0", Latest: "2.0.0", Blocked: BrewPinned},
		{Name: "Viewer", Kind: "mas", Current: "3.0.0", Latest: "3.1.0", Blocked: MasPrivileges},
		{Name: "widget", Kind: "brew-formula", Current: "1.0.0", Latest: "1.2.0", Blocked: TapUntrusted},
	}
	for _, tc := range []struct {
		name     string
		choosing bool
	}{
		{"outdated", false},
		{"update_selection", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var b bytes.Buffer
			opts := UpdateTextOptions{Choosing: tc.choosing, HiddenDependencies: 98, NvmVersions: []string{"v20.9.0", "v22.22.1"}, NvmHelpers: []string{"corepack", "npm"}}
			if err := WriteUpdates(&b, rows, opts); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join("../../testdata/golden", tc.name+".txt")
			if *update {
				if err := os.WriteFile(path, b.Bytes(), 0644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(want, b.Bytes()) {
				t.Fatalf("golden mismatch\n%s", b.String())
			}
		})
	}
}
