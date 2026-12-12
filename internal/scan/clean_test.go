package scan

import (
	"path/filepath"
	"testing"

	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/rules"
)

func TestCleanFactsFixture(t *testing.T) {
	root, err := filepath.Abs("../../testdata/clean")
	if err != nil {
		t.Fatal(err)
	}
	f := mappedFS{root: root}
	body, err := f.ReadFile("/fixture/.zshrc")
	if err != nil {
		t.Fatal(err)
	}
	s := Scanner{Config: Config{FS: f, Home: "/fixture", Path: "/fixture/bin"}, dirs: []string{"/fixture/bin"}, brewPrefix: "/fixture/brew", configs: map[string]string{"/fixture/.zshrc": string(body)}, report: model.Report{Tools: []model.Tool{{Name: "node", Copies: []model.Copy{{Channel: "nvm-node", RealPath: "/fixture/node/bin/node"}}}}}}
	s.cleanFacts()
	found := map[string]string{}
	for _, f := range s.report.Findings {
		found[f.Path] = f.Kind
	}
	for p, kind := range map[string]string{"/fixture/bin/orphan": "path-broken-link", "/fixture/bin/brew-owned": "path-broken-brew", "/fixture/bin/npm-owned": "path-broken-npm", "/fixture/missing-rc": "path-missing-dir", "/fixture/missing-system": "path-missing-dir"} {
		if found[p] != kind {
			t.Errorf("%s: got %q want %q", p, found[p], kind)
		}
	}
	actions := rules.RCActionList(s.report, f.ReadFile, "/fixture", "")
	if len(actions) != 1 || actions[0].Edit.Reason != "path-missing-dir" {
		t.Fatalf("rc actions: %+v", actions)
	}
}
