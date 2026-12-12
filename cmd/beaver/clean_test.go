package main

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/Feng6611/beaver/internal/apply"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/scan"
)

func TestCleanPlanUsesSharedFindings(t *testing.T) {
	home, err := filepath.Abs("../../testdata/clean/fixture")
	if err != nil {
		t.Fatal(err)
	}
	rc := filepath.Join(home, ".zshrc")
	missing := filepath.Join(home, "missing-rc")
	orphan := filepath.Join(home, "bin/orphan")
	r := model.Report{ScanStatus: "complete", Findings: []model.Finding{
		{Kind: "path-missing-dir", Path: missing, SourceLocations: []string{fmt.Sprintf(report.StaticPathSource, rc, 1)}},
		{Kind: "path-missing-dir", Path: "/missing-system", Source: "/etc/paths:1"},
		{Kind: "path-broken-link", Path: orphan},
		{Kind: "path-broken-brew", Path: filepath.Join(home, "bin/brew-owned")},
		{Kind: "path-broken-npm", Path: filepath.Join(home, "bin/npm-owned")},
	}}
	cfg := scan.Config{FS: scan.OSFS{}, Home: home}
	x := execution{engine: apply.New(home)}
	actions := x.cleanPlan(cfg)(r, model.Managers{})
	if len(actions) != 2 {
		t.Fatalf("actions=%+v", actions)
	}
	seen := map[string]string{}
	for _, a := range actions {
		seen[a.Path] = a.Action
	}
	if seen[orphan] != "trash-path" || seen[rc] != "rc-disable-line" {
		t.Fatalf("actions=%+v", actions)
	}
}

func TestFixOnlyCombinationsAndTargetIsolation(t *testing.T) {
	home, err := filepath.Abs("../../testdata/clean/fixture")
	if err != nil {
		t.Fatal(err)
	}
	rc := filepath.Join(home, ".zshrc")
	orphan := filepath.Join(home, "bin/orphan")
	r := model.Report{ScanStatus: "complete", Findings: []model.Finding{
		{Kind: "path-missing-dir", Path: filepath.Join(home, "missing-rc"), SourceLocations: []string{fmt.Sprintf(report.StaticPathSource, rc, 1)}},
		{Kind: "path-broken-link", Path: orphan},
	}}
	cfg := scan.Config{FS: scan.OSFS{}, Home: home}
	x := execution{engine: apply.New(home)}
	for _, tc := range []struct {
		only   map[string]bool
		target string
		want   int
		kind   string
	}{
		{map[string]bool{"links": true}, "", 1, "trash-path"}, {map[string]bool{"path": true}, "", 1, "rc-disable-line"},
		{map[string]bool{"links": true, "path": true}, "", 2, ""}, {map[string]bool{"links": true, "path": true}, "orphan", 1, "trash-path"},
		{map[string]bool{"links": true, "path": true}, "other", 0, ""}, {map[string]bool{"units": true}, "", 0, ""},
	} {
		actions := x.fixPlanner(cfg, tc.only, tc.target)(r, model.Managers{})
		if len(actions) != tc.want || tc.kind != "" && actions[0].Action != tc.kind {
			t.Fatalf("%+v: %+v", tc, actions)
		}
	}
}
