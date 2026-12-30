package workflow

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/run"
	"github.com/Feng6611/beaver/internal/scan"
)

// mountedFS exposes fixture directories at absolute host paths and hides
// everything else, so the real Homebrew prefix is never read.
type mountedFS struct {
	scan.OSFS
	mounts map[string]string
}

func (f mountedFS) real(p string) string {
	for at, dir := range f.mounts {
		if p == at || strings.HasPrefix(p, at+"/") {
			return dir + strings.TrimPrefix(p, at)
		}
	}
	return "/nonexistent-beaver-fixture"
}
func (f mountedFS) host(p string) string {
	for at, dir := range f.mounts {
		if p == dir || strings.HasPrefix(p, dir+"/") {
			return at + strings.TrimPrefix(p, dir)
		}
	}
	return p
}
func (f mountedFS) ReadFile(p string) ([]byte, error)        { return f.OSFS.ReadFile(f.real(p)) }
func (f mountedFS) ReadHead(p string, n int) ([]byte, error) { return f.OSFS.ReadHead(f.real(p), n) }
func (f mountedFS) ReadDir(p string) ([]os.DirEntry, error)  { return f.OSFS.ReadDir(f.real(p)) }
func (f mountedFS) Stat(p string) (os.FileInfo, error)       { return f.OSFS.Stat(f.real(p)) }
func (f mountedFS) Readlink(p string) (string, error)        { return f.OSFS.Readlink(f.real(p)) }
func (f mountedFS) EvalSymlinks(p string) (string, error) {
	p, err := f.OSFS.EvalSymlinks(f.real(p))
	return f.host(p), err
}
func (f mountedFS) Glob(p string) ([]string, error) {
	paths, err := f.OSFS.Glob(f.real(p))
	for i := range paths {
		paths[i] = f.host(paths[i])
	}
	return paths, err
}

func TestHomebrewNodePackages(t *testing.T) {
	const claude = "@anthropic-ai/claude-code"
	fixtures, err := filepath.Abs("../../testdata/brew-node")
	if err != nil {
		t.Fatal(err)
	}
	if fixtures, err = filepath.EvalSymlinks(fixtures); err != nil {
		t.Fatal(err)
	}
	for _, prefix := range []string{"/opt/homebrew", "/usr/local"} {
		t.Run(prefix, func(t *testing.T) {
			s, _ := fixture(t)
			npm := prefix + "/bin/npm"
			s.Config.Home = "/home"
			s.Config.Path = prefix + "/bin:/home/.npm-global/bin"
			s.Config.FS = mountedFS{mounts: map[string]string{prefix: fixtures + "/prefix", "/home/.npm-global": fixtures + "/npm-global"}}
			queries := 0
			s.Config.Runner = fakeRunner(func(name string, args ...string) run.Result {
				command := strings.Join(args, " ")
				switch {
				case name == npm:
					if command != "--prefix "+prefix+" outdated --global --json" {
						t.Errorf("unexpected npm query %q", args)
					}
					queries++
					return run.Result{ExitCode: 1, Stdout: `{"` + claude + `":{"current":"2.1.332","latest":"2.1.358"},"scripted":{"current":"1.0.0","latest":"1.0.1"},"npm":{"current":"11.7.0","latest":"11.21.3"}}`}
				case strings.HasSuffix(name, "/npm"):
					t.Errorf("unverified npm %s", name)
				case command == "--prefix":
					return run.Result{Stdout: prefix}
				case strings.HasPrefix(command, "outdated"), strings.HasPrefix(command, "info"):
					return run.Result{Stdout: `{"formulae":[],"casks":[]}`}
				}
				return run.Result{}
			})
			snap, err := s.Inventory(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if len(snap.Managers.NPM) != 1 || snap.Managers.NPM[prefix] != npm {
				t.Fatalf("npm managers: %v", snap.Managers.NPM)
			}

			plan, err := s.PrepareUpgrade(context.Background(), snap, UpgradeOptions{Live: true})
			if err != nil {
				t.Fatal(err)
			}
			rows := map[string]PlanRow{}
			for _, g := range plan.Groups {
				for _, r := range g.Rows {
					rows[r.Title] = r
				}
			}
			update := rows[claude]
			if queries != 1 || !update.Eligible || !slices.Equal(update.action.Argv, []string{npm, "--prefix", prefix, "install", "--global", claude + "@2.1.358"}) {
				t.Fatalf("queries %d, update %+v", queries, update)
			}
			if r := rows["npm"]; r.Eligible || !strings.Contains(r.DisabledReason, "Bundled with Node.js") {
				t.Fatalf("bundled npm: %+v", r)
			}
			// Beaver never runs install scripts, so npm has to update this one.
			if r := rows["scripted"]; r.Eligible || !strings.Contains(r.DisabledReason, "npm install -g scripted@latest") {
				t.Fatalf("package with install script: %+v", r)
			}
			scriptedRemoval, err := s.PrepareRemove(context.Background(), snap, "scripted", RemoveOptions{All: true})
			if err != nil {
				t.Fatal(err)
			}
			if r := scriptedRemoval.Groups[0].Rows[0]; !r.Eligible || r.Reversible || r.action.Undo.Action != "" ||
				!strings.Contains(strings.Join(r.Details, "\n"), "npm install -g scripted@1.0.0") {
				t.Fatalf("removal must not promise a broken undo: %+v", r)
			}
			restored := model.Action{Action: "restore-unit", Path: prefix + "/lib/node_modules/scripted", Argv: []string{npm, "--prefix", prefix, "install", "--global", "scripted@1.0.0"}}
			if err := s.verifyUnit(restored, ""); !errors.Is(err, errUnverified) || !strings.Contains(err.Error(), "install script was not run") {
				t.Fatalf("skipped install script: %v", err)
			}
			// A prefix without its own npm must be named, not dropped.
			if r := rows["tool"]; r.Eligible || r.CurrentVersion != "1.0.0" || !strings.Contains(r.DisabledReason, "/home/.npm-global") {
				t.Fatalf("unchecked package: %+v", r)
			}

			unit := "npm-global:" + prefix + "/lib/node_modules/" + claude
			if source, reason := updateSource(snap, unit); source != "npm:"+prefix || reason != "" {
				t.Fatalf("update source %q %q", source, reason)
			}
			if err := s.verifyUnit(update.action, "2.1.358"); err == nil {
				t.Fatal("old version accepted as upgraded")
			}
			installed := model.Action{Action: "restore-unit", Path: prefix + "/lib/node_modules/" + claude, Argv: []string{npm, "--prefix", prefix, "install", "--global", claude + "@2.1.332"}}
			if err := s.verifyUnit(installed, ""); err != nil {
				t.Fatal(err)
			}

			removal, err := s.PrepareRemove(context.Background(), snap, "claude", RemoveOptions{Unit: unit})
			if err != nil {
				t.Fatal(err)
			}
			r := removal.Groups[0].Rows[0]
			if !r.Eligible || !r.Reversible || !slices.Equal(r.action.Argv, []string{npm, "--prefix", prefix, "uninstall", "--global", claude}) ||
				!slices.Equal(r.action.Undo.Argv, installed.Argv) {
				t.Fatalf("removal: %+v", r)
			}
			for _, name := range []string{"npm", "tool"} {
				p, err := s.PrepareRemove(context.Background(), snap, name, RemoveOptions{All: true})
				if err != nil || slices.ContainsFunc(p.Groups[0].Rows, func(r PlanRow) bool { return r.Eligible }) {
					t.Fatalf("%s must not be removable: %+v %v", name, p, err)
				}
			}
		})
	}
}
