package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Feng6611/beaver/internal/apply"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/scan"
)

func TestDoctorReportsVerifiedPATHRepairUntilShellRestart(t *testing.T) {
	const local = "/fixture/.local/bin"
	const invalid = "/usr/bin/python"
	const stalePath = local + ":" + local + ":" + local + ":" + invalid + ":" + invalid + ":" + invalid + ":" + invalid

	for _, tc := range []struct {
		name, path, profile string
		history             bool
		wantCode, pending   int
	}{
		{"old shell", stalePath, "export PATH=\"$HOME/.local/bin:$PATH\"\n", true, 0, 2},
		{"new shell", local, "export PATH=\"$HOME/.local/bin:$PATH\"\n", true, 0, 0},
		{"two live declarations on one line", stalePath, "export PATH=\"$HOME/.local/bin:$HOME/.local/bin:$PATH\"\n", true, 10, 1},
		{"similarly named directory", stalePath, "export PATH=\"$HOME/.local/bin:$PATH:/usr/bin/python3\"\n", true, 0, 2},
		{"without a verified repair", stalePath, "export PATH=\"$HOME/.local/bin:$PATH\"\n", false, 10, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := versionFixtureFS{historyFixture: historyFixture{tree: fstest.MapFS{
				"fixture/.local/bin": {Mode: fs.ModeDir | 0755},
				"fixture/.zprofile":  {Data: []byte(tc.profile)},
				"fixture/.zshrc": {Data: []byte("# muster: disabled 2026-12-11T10:00:00Z path-duplicate :: export PATH=$PATH:$HOME/.local/bin\n" +
					"# muster: disabled 2026-12-11T10:01:00Z path-duplicate :: export PATH=$PATH:$HOME/.local/bin\n")},
			}}}
			if tc.history {
				// The invalid directory's old declaration was deleted entirely.
				var journal bytes.Buffer
				encoder := json.NewEncoder(&journal)
				for id, line := range map[string]string{
					"11111111111111111111111111111111": "export PATH=$PATH:$HOME/.local/bin",
					"22222222222222222222222222222222": "export PATH=$PATH:/usr/bin/python",
				} {
					record := model.HistoryEntry{Schema: 1, ID: id, Action: "rc-disable-line", Before: model.Before{Path: "/fixture/.zshrc"},
						Undo: model.Undo{Action: "restore-rc", Original: line}, Status: "pending"}
					if err := encoder.Encode(record); err != nil {
						t.Fatal(err)
					}
					record.Status = "done"
					if err := encoder.Encode(record); err != nil {
						t.Fatal(err)
					}
				}
				f.tree["fixture/Library/Application Support/beaver/history.jsonl"] = &fstest.MapFile{Data: journal.Bytes()}
			}
			cfg := scan.Config{Home: "/fixture", Path: tc.path, FS: f, Runner: emptyRunner{}}
			var out, errout bytes.Buffer
			x := execution{out: &out, err: &errout, engine: apply.Engine{Home: cfg.Home, FS: f}}
			if code := runCLI([]string{"doctor"}, cfg, x); code != tc.wantCode ||
				strings.Count(out.String(), report.FixedNeedsNewShell) != tc.pending {
				t.Fatalf("exit %d; out %q; err %q", code, out.String(), errout.String())
			}
			if tc.pending == 2 {
				for _, want := range []string{"· ~/.local/bin  " + report.FixedNeedsNewShell, "· " + invalid + "  " + report.FixedNeedsNewShell, fmt.Sprintf(report.SummaryIssuesPlural, 0)} {
					if !strings.Contains(out.String(), want) {
						t.Fatalf("missing %q in %s", want, out.String())
					}
				}
				for _, stale := range []string{"×3", "×4", ".zprofile:1", ".zshrc:"} {
					if strings.Contains(out.String(), stale) {
						t.Fatalf("stale %q in %s", stale, out.String())
					}
				}
			}
			out.Reset()
			if code := runCLI([]string{"fix", "--only", "links,path", "--plan", "--json"}, cfg, x); code != 0 {
				t.Fatalf("clean exit %d: %s", code, errout.String())
			}
			var cleanReport model.Report
			if err := json.Unmarshal(out.Bytes(), &cleanReport); err != nil {
				t.Fatal(err)
			}
			if tc.pending > 0 {
				for _, f := range cleanReport.Findings {
					for _, fixed := range cleanReport.PathRestartPending {
						if f.Kind == "path-missing-dir" && f.Path == fixed {
							t.Fatalf("fixed path in clean: %+v", f)
						}
					}
				}
			}
			out.Reset()
			if code := runCLI([]string{"doctor", "--json"}, cfg, x); code != tc.wantCode {
				t.Fatalf("json exit %d; out %q; err %q", code, out.String(), errout.String())
			}
			var result model.Report
			if err := json.Unmarshal(out.Bytes(), &result); err != nil || len(result.PathRestartPending) != tc.pending ||
				tc.wantCode == 0 && len(result.Findings) != 0 || tc.wantCode == 10 && len(result.Findings) == 0 {
				t.Fatalf("json: %s; %v", out.String(), err)
			}
		})
	}
}
