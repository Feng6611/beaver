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
