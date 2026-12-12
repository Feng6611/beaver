package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/run"
)

const caskBinary = "/opt/homebrew/Caskroom/claude-code/2.1.274/claude"
const caskMetadata = "opt/homebrew/Caskroom/claude-code/.metadata/"

type caskFixtureFS struct{ versionFixtureFS }

func (f caskFixtureFS) EvalSymlinks(path string) (string, error) {
	if path == "/opt/homebrew/bin/claude" {
		return caskBinary, nil
	}
	return f.versionFixtureFS.EvalSymlinks(path)
}

func (f caskFixtureFS) Glob(pattern string) ([]string, error) {
	found, err := fs.Glob(f.tree, strings.TrimPrefix(pattern, "/"))
	for i := range found {
		found[i] = "/" + found[i]
	}
	return found, err
}

type removalFixtureRunner struct {
	emptyRunner
	artifacts string
}

func (r removalFixtureRunner) Run(name string, args ...string) run.Result {
	switch args[0] {
	case "--prefix":
		return run.Result{Stdout: "/opt/homebrew\n"}
	case "list":
		return run.Result{Stdout: "claude-code\n"}
	case "info":
		return run.Result{Stdout: fmt.Sprintf(`{"formulae":[],"casks":[{"token":"claude-code","name":["Claude Code"],"tap":"homebrew/cask","artifacts":%s}]}`, r.artifacts)}
	default:
		return r.emptyRunner.Run(name, args...)
	}
}

func TestCaskRemovalMatchesPreview(t *testing.T) {
	const binary = `[{"binary":["claude"]},{"zap":[{"trash":["~/.cache/claude"],"rmdir":"~/.claude"}]}]`
	for _, tc := range []struct {
		name, available, installed string
		flight, allowed            bool
	}{
		{"binary with data-only zap", binary, binary, false, true},
		{"app with relocated target", `[{"app":["Claude.app"],"target":"/Applications/Claude.app"}]`, `[{"app":["Claude.app"]}]`, false, true},
		{"pkg", `[{"binary":["claude"]},{"pkg":["payload.pkg"]}]`, binary, false, false},
		{"installer script", `[{"binary":["claude"]},{"installer":[{"script":{"executable":"install.sh"}}]}]`, binary, false, false},
		{"installed uninstall script", binary, `[{"binary":["claude"]},{"uninstall":[{"script":{"executable":"remove.sh"}}]}]`, false, false},
		{"zap script", binary, `[{"binary":["claude"]},{"zap":[{"script":{"executable":"zap.sh"}}]}]`, false, false},
		{"uninstall flight", binary, binary, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, x, runner, out, errout := versionCLI(t)
			f := caskFixtureFS{cfg.FS.(versionFixtureFS)}
			cfg.FS, x.engine.FS = f, f
			cfg.Runner = removalFixtureRunner{artifacts: tc.available}
			cfg.Path = "/fixture/active/bin:/opt/homebrew/bin"
			f.tree["fixture/active/bin/claude"] = &fstest.MapFile{Mode: 0755}
			f.tree["opt/homebrew/bin/claude"] = &fstest.MapFile{Mode: 0755}
			f.tree[strings.TrimPrefix(caskBinary, "/")] = &fstest.MapFile{Mode: 0755}
			f.tree[caskMetadata+"2.1.274/20260926/Casks/claude-code.json"] = &fstest.MapFile{Data: []byte(`{}`)}
			f.tree[caskMetadata+"INSTALL_RECEIPT.json"] = &fstest.MapFile{Data: []byte(fmt.Sprintf(
				`{"uninstall_flight_blocks":%t,"uninstall_artifacts":%s}`, tc.flight, tc.installed))}
			if code := runCLI([]string{"fix", "--plan", "claude"}, cfg, x); code != 0 ||
				strings.Contains(out.String(), "uninstall --cask claude-code") != tc.allowed {
				t.Fatalf("preview code %d\n%s\n%s", code, out, errout)
			}
			out.Reset()
			if code := runCLI([]string{"remove", "claude", "--unit", "brew-cask:claude-code", "--yes"}, cfg, x); (code != 0) != !tc.allowed ||
				(len(runner.writes) == 1) != tc.allowed || strings.Contains(out.String()+errout.String(), report.CaskInstaller) == tc.allowed {
				t.Fatalf("remove code %d, writes %v\n%s\n%s", code, runner.writes, out, errout)
			}
		})
	}
}

func TestRemoveHighRiskRequiresForceAndExactUnitConfirmation(t *testing.T) {
	for _, tc := range []struct {
		name       string
		tty, force bool
		input      string
		want       int
	}{
		{"nonTTY", false, false, "", 2}, {"TTYMissingForce", true, false, "", 2}, {"TTYWrongUnit", true, true, "y\nwrong\n", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, x, runner, out, errout := versionCLI(t)
			f := caskFixtureFS{cfg.FS.(versionFixtureFS)}
			cfg.FS, x.engine.FS = f, f
			cfg.Runner = removalFixtureRunner{artifacts: `[{"binary":["claude"]}]`}
			cfg.Path = "/opt/homebrew/bin"
			f.tree["opt/homebrew/bin/claude"] = &fstest.MapFile{Mode: 0755}
			f.tree[strings.TrimPrefix(caskBinary, "/")] = &fstest.MapFile{Mode: 0755}
			f.tree[caskMetadata+"2.1.274/20260926/Casks/claude-code.json"] = &fstest.MapFile{Data: []byte(`{}`)}
			f.tree[caskMetadata+"INSTALL_RECEIPT.json"] = &fstest.MapFile{Data: []byte(`{"uninstall_flight_blocks":false,"uninstall_artifacts":[{"binary":["claude"]}]}`)}
			x.tty = tc.tty
			x.in = bufio.NewReader(strings.NewReader(tc.input))
			args := []string{"remove", "claude", "--unit", "brew-cask:claude-code", "--yes"}
			if tc.force {
				args = append(args, "--force")
			}
			code := runCLI(args, cfg, x)
			if code != tc.want || len(runner.writes) != 0 {
				t.Fatalf("code=%d writes=%v out=%s err=%s", code, runner.writes, out, errout)
			}
		})
	}
}

func TestRemoveTTYSelectsShadowedLowRiskUnit(t *testing.T) {
	cfg, x, runner, out, errout := versionCLI(t)
	f := caskFixtureFS{cfg.FS.(versionFixtureFS)}
	cfg.FS, x.engine.FS = f, f
	cfg.Runner = removalFixtureRunner{artifacts: `[{"binary":["claude"]}]`}
	cfg.Path = "/fixture/active/bin:/opt/homebrew/bin"
	f.tree["fixture/active/bin/claude"] = &fstest.MapFile{Mode: 0755}
	f.tree["opt/homebrew/bin/claude"] = &fstest.MapFile{Mode: 0755}
	f.tree[strings.TrimPrefix(caskBinary, "/")] = &fstest.MapFile{Mode: 0755}
	f.tree[caskMetadata+"2.1.274/20260926/Casks/claude-code.json"] = &fstest.MapFile{Data: []byte(`{}`)}
	f.tree[caskMetadata+"INSTALL_RECEIPT.json"] = &fstest.MapFile{Data: []byte(`{"uninstall_flight_blocks":false,"uninstall_artifacts":[{"binary":["claude"]}]}`)}
	x.tty = true
	x.in = bufio.NewReader(strings.NewReader("1\ny\n"))
	if code := runCLI([]string{"remove", "claude"}, cfg, x); code != 0 || len(runner.writes) != 1 {
		t.Fatalf("code=%d writes=%v out=%s err=%s", code, runner.writes, out, errout)
	}
	if !strings.Contains(out.String(), "brew-cask:claude-code") || !strings.Contains(out.String(), "[low]") {
		t.Fatal(out.String())
	}
}

func TestRemoveUnknownUnitReturnsOne(t *testing.T) {
	cfg, x, runner, out, errout := versionCLI(t)
	f := caskFixtureFS{cfg.FS.(versionFixtureFS)}
	cfg.FS, x.engine.FS = f, f
	cfg.Runner = removalFixtureRunner{artifacts: `[{"binary":["claude"]}]`}
	cfg.Path = "/opt/homebrew/bin"
	f.tree["opt/homebrew/bin/claude"] = &fstest.MapFile{Mode: 0755}
	f.tree[strings.TrimPrefix(caskBinary, "/")] = &fstest.MapFile{Mode: 0755}
	if code := runCLI([]string{"remove", "claude", "--unit", "not-a-unit", "--yes"}, cfg, x); code != 1 || len(runner.writes) != 0 {
		t.Fatalf("code=%d writes=%v out=%s err=%s", code, runner.writes, out, errout)
	}
}

func TestFixNonTTYExecutesLowAndSkipsPATH(t *testing.T) {
	cfg, x, runner, out, errout := versionCLI(t)
	f := caskFixtureFS{cfg.FS.(versionFixtureFS)}
	cfg.FS, x.engine.FS = f, f
	cfg.Runner = removalFixtureRunner{artifacts: `[{"binary":["claude"]}]`}
	cfg.Path = "/fixture/active/bin:/opt/homebrew/bin:/fixture/missing"
	f.tree["fixture/active/bin/claude"] = &fstest.MapFile{Mode: 0755}
	f.tree["opt/homebrew/bin/claude"] = &fstest.MapFile{Mode: 0755}
	f.tree[strings.TrimPrefix(caskBinary, "/")] = &fstest.MapFile{Mode: 0755}
	f.tree["fixture/.zshrc"] = &fstest.MapFile{Data: []byte("export PATH=\"$HOME/missing:$PATH\"\n")}
	f.tree[caskMetadata+"2.1.274/20260926/Casks/claude-code.json"] = &fstest.MapFile{Data: []byte(`{}`)}
	f.tree[caskMetadata+"INSTALL_RECEIPT.json"] = &fstest.MapFile{Data: []byte(`{"uninstall_flight_blocks":false,"uninstall_artifacts":[{"binary":["claude"]}]}`)}
	if code := runCLI([]string{"fix", "--yes"}, cfg, x); code != 11 || len(runner.writes) != 1 || !strings.Contains(errout.String(), report.TODO_SkippedPath) {
		t.Fatalf("code=%d writes=%v out=%s err=%s", code, runner.writes, out, errout)
	}
}
