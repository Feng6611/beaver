package scan

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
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
	if found["/fixture/bin/valid-link"] != "" {
		t.Fatal("valid symlink was marked for cleanup")
	}
	for p, kind := range map[string]string{"/fixture/bin/orphan": "path-broken-link", "/fixture/bin/absent-package": "path-broken-link", "/fixture/bin/.codex-temp": "path-broken-link", "/fixture/bin/absent-brew": "path-broken-link", "/fixture/bin/brew-owned": "path-broken-brew", "/fixture/bin/npm-owned": "path-broken-npm", "/fixture/bin/codex": "path-broken-npm", "/fixture/missing-rc": "path-missing-dir", "/fixture/missing-system": "path-missing-dir"} {
		if found[p] != kind {
			t.Errorf("%s: got %q want %q", p, found[p], kind)
		}
	}
	for _, f := range s.report.Findings {
		if f.Path == "/fixture/bin/codex" && f.Owner != "@openai/codex" {
			t.Fatalf("scoped npm owner: %+v", f)
		}
		if f.Path == "/fixture/bin/npm-owned" && f.Owner != "missing" {
			t.Fatalf("npm owner: %+v", f)
		}
	}
	actions := rules.RCActionList(s.report, f.ReadFile, "/fixture", "")
	if len(actions) != 1 || actions[0].Edit.Reason != "path-missing-dir" {
		t.Fatalf("rc actions: %+v", actions)
	}
}

func TestCleanFactsSuppressesRepairedAndDuplicatePaths(t *testing.T) {
	root, _ := filepath.Abs("../../testdata/clean")
	s := Scanner{Config: Config{FS: mappedFS{root: root}, Home: "/fixture"}, brewPrefix: "/fixture/brew", configs: map[string]string{}, report: model.Report{
		PathRestartPending: []string{"/fixture/fixed"},
		Findings:           []model.Finding{{Kind: "path-missing-dir", Path: "/fixture/fixed", Source: "unknown"}, {Kind: "path-missing-dir", Path: "/fixture/duplicate", Source: "unknown"}, {Kind: "path-missing-dir", Path: "/fixture/duplicate", Source: "unknown"}, {Kind: "path-missing-dir", Path: "/var/run/com.apple.security.cryptexd/example", Source: "/etc/paths.d/10-cryptex:1"}},
	}}
	s.cleanFacts()
	counts := map[string]int{}
	for _, f := range s.report.Findings {
		if f.Kind == "path-missing-dir" {
			counts[f.Path]++
		}
	}
	if counts["/fixture/fixed"] != 0 || counts["/fixture/duplicate"] != 1 || counts["/var/run/com.apple.security.cryptexd/example"] != 0 {
		t.Fatal(counts)
	}
}

func TestScannedBinaryWithSideEffectIsNeverExecuted(t *testing.T) {
	root, err := filepath.Abs("../../testdata/clean")
	if err != nil {
		t.Fatal(err)
	}
	f := mappedFS{root: root}
	runner := &fakeRunner{}
	report := Scan(Config{FS: f, Runner: runner, Home: "/fixture", Path: "/fixture/bin"})
	found := false
	for _, tool := range report.Tools {
		if tool.Name == "side-effect-canary" {
			found = true
		}
	}
	if !found {
		t.Fatal("canary not scanned")
	}
	for _, call := range runner.calls {
		if strings.Contains(call, "side-effect-canary") {
			t.Fatalf("scanned binary executed: %s", call)
		}
	}
	if _, err := f.Stat("/fixture/executed-canary"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("side effect exists: %v", err)
	}
}
