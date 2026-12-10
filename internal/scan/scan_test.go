package scan

import (
	"errors"
	"github.com/Feng6611/muster/internal/run"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mappedFS keeps all absolute host paths inside the checked-in fake host.
type mappedFS struct {
	OSFS
	root string
}

func (f mappedFS) p(p string) string                       { return filepath.Join(f.root, strings.TrimPrefix(p, "/")) }
func (f mappedFS) ReadFile(p string) ([]byte, error)       { return os.ReadFile(f.p(p)) }
func (f mappedFS) ReadDir(p string) ([]os.DirEntry, error) { return os.ReadDir(f.p(p)) }
func (f mappedFS) Stat(p string) (os.FileInfo, error)      { return os.Stat(f.p(p)) }
func (f mappedFS) EvalSymlinks(p string) (string, error) {
	v, e := filepath.EvalSymlinks(f.p(p))
	if e != nil {
		return "", e
	}
	rel, e := filepath.Rel(f.root, v)
	return "/" + rel, e
}
func (f mappedFS) Glob(p string) ([]string, error) {
	a, e := filepath.Glob(f.p(p))
	for i, v := range a {
		rel, _ := filepath.Rel(f.root, v)
		a[i] = "/" + rel
	}
	return a, e
}

type fakeRunner struct {
	calls   []string
	timeout bool
}

func (f *fakeRunner) Run(n string, a ...string) run.Result {
	key := filepath.Base(n) + " " + strings.Join(a, " ")
	f.calls = append(f.calls, key)
	if f.timeout && n == "ps" {
		return run.Result{Err: errors.New("timeout"), TimedOut: true}
	}
	switch key {
	case "zsh -lic print -r -- $PATH":
		return run.Result{Stdout: "/home/.nvm/versions/node/v22.22.1/bin:/opt/homebrew/bin:/usr/local/bin:/usr/bin:/manual/bin:/manual/bin:/missing:/usr/bin/python3"}
	case "zsh -xlic exit":
		return run.Result{Stderr: "+/home/.zshrc:9> export PATH=/home/.nvm/versions/node/v22.22.1/bin:/opt/homebrew/bin"}
	case "ps -axo pid=,comm=":
		return run.Result{Stdout: "42 /Applications/Claude.app/Contents/Resources/claude\n43 /usr/local/bin/node-extra"}
	case "brew --prefix":
		return run.Result{Stdout: "/opt/homebrew"}
	case "pkgutil --file-info /usr/local/bin/node":
		return run.Result{Stdout: "pkgid: org.nodejs.node.pkg\npkg-version: 20.5.1"}
	}
	return run.Result{}
}
func fixture(t *testing.T) (Config, *fakeRunner) {
	t.Helper()
	root, e := filepath.Abs("../../testdata/host")
	if e != nil {
		t.Fatal(e)
	}
	r := &fakeRunner{}
	return Config{FS: mappedFS{root: root}, Runner: r, Home: "/home", Path: "/usr/bin", SafeShell: true}, r
}
func TestAdaptersAndResolution(t *testing.T) {
	cfg, r := fixture(t)
	got := Scan(cfg)
	if got.ScanStatus != "complete" {
		t.Fatal(got.SkippedSources)
	}
	seen := map[string]bool{}
	for _, tool := range got.Tools {
		for _, c := range tool.Copies {
			seen[c.Channel] = true
			if len(c.ReferencesChecked) == 0 || len(c.ReferencesNotChecked) != 4 {
				t.Fatal(c)
			}
			switch c.Path {
			case "/home/.nvm/versions/node/v22.22.1/bin/claude":
				if c.Channel != "npm-global" || c.Version == nil || *c.Version != "2.1.295" {
					t.Fatal(c)
				}
			case "/home/.nvm/versions/node/v22.22.1/bin/node":
				if c.Resolution != "active" || len(c.References) == 0 {
					t.Fatal(c)
				}
			case "/usr/local/bin/node":
				if c.Level != "review" || c.Running || len(c.TakesWithIt) == 0 {
					t.Fatal(c)
				}
			case "/usr/local/bin/python3":
				if c.SameFileAs == "" || c.Version == nil || *c.Version != "3.10.4" {
					t.Fatal(c)
				}
			case "/Applications/Claude.app/Contents/Resources/claude":
				if !c.Running || c.UpdateBy != "self-updating(Sparkle)" {
					t.Fatal(c)
				}
			}
		}
	}
	for _, channel := range []string{"brew-formula", "brew-cask", "npm-global", "nvm-node", "pkg", "mas", "app-bundled", "system", "manual"} {
		if !seen[channel] {
			t.Errorf("missing adapter %s", channel)
		}
	}
	for _, call := range r.calls {
		if strings.Contains(call, "--version") {
			t.Fatal(call)
		}
	}
	if len(got.Findings) < 3 {
		t.Fatal(got.Findings)
	}
}
func TestPartialAndSafeStartup(t *testing.T) {
	cfg, r := fixture(t)
	cfg.SafeShell = false
	r.timeout = true
	got := Scan(cfg)
	if got.ScanStatus != "partial" {
		t.Fatal(got)
	}
	for _, call := range r.calls {
		if strings.HasPrefix(call, "zsh ") {
			t.Fatal("unsafe startup", call)
		}
	}
}
func TestWhyAndNoTrace(t *testing.T) {
	cfg, r := fixture(t)
	cfg.Why = "node"
	cfg.NoShellTrace = true
	got := Scan(cfg)
	if len(got.Tools) != 1 || got.Tools[0].Name != "node" {
		t.Fatal(got.Tools)
	}
	for _, c := range r.calls {
		if strings.Contains(c, "-xlic") {
			t.Fatal(c)
		}
	}
}
