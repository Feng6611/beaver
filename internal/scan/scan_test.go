package scan

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/run"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// mappedFS keeps all absolute host paths inside the checked-in fake host.
type mappedFS struct {
	OSFS
	root string
}

func (f mappedFS) p(p string) string                       { return filepath.Join(f.root, strings.TrimPrefix(p, "/")) }
func (f mappedFS) Readlink(p string) (string, error)       { return os.Readlink(f.p(p)) }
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
func (f mappedFS) ReadHead(p string, n int) ([]byte, error) { return f.OSFS.ReadHead(f.p(p), n) }
func (f mappedFS) Glob(p string) ([]string, error) {
	a, e := filepath.Glob(f.p(p))
	for i, v := range a {
		rel, _ := filepath.Rel(f.root, v)
		a[i] = "/" + rel
	}
	return a, e
}

type fakeRunner struct {
	mu           sync.Mutex
	noReceipt    bool
	calls        []string
	timeout      bool
	traceTimeout bool
	traceFailure bool
	traceText    string
	tracePath    string
}

func (f *fakeRunner) Run(n string, a ...string) run.Result {
	f.mu.Lock()
	defer f.mu.Unlock()
	if n == "pkgutil" && f.noReceipt {
		return run.Result{Stdout: "volume: /\npath: fixture"}
	}
	key := filepath.Base(n) + " " + strings.Join(a, " ")
	f.calls = append(f.calls, key)
	if n == "zsh" && f.traceTimeout {
		return run.Result{TimedOut: true, Err: errors.New("timeout")}
	}
	if n == "zsh" && f.traceFailure {
		return run.Result{Err: errors.New("startup failed")}
	}
	if f.timeout && n == "ps" {
		return run.Result{Err: errors.New("timeout"), TimedOut: true}
	}
	switch key {
	case "zsh -lic print -r -- $PATH":
		return run.Result{Stdout: "/home/.nvm/versions/node/v22.22.1/bin:/opt/homebrew/bin:/usr/local/bin:/usr/bin:/manual/bin:/manual/bin:/missing:/usr/bin/python3"}
	case "zsh -xlic " + run.TraceScript:
		text := f.traceText
		if text == "" {
			text = "+/home/.zshrc:9> export PATH=/home/.nvm/versions/node/v22.22.1/bin:/opt/homebrew/bin"
		}
		return run.Result{Stdout: run.TracePathMarker + f.tracePath + "\n", Stderr: text}
	case "ps -axo pid=,comm=":
		return run.Result{Stdout: "42 /Applications/Claude.app/Contents/Resources/claude\n43 /usr/local/bin/node-extra"}
	case "brew --prefix":
		return run.Result{Stdout: "/opt/homebrew"}
	case "pkgutil --file-info Library/Frameworks/Python.framework/Versions/3.10/bin/python3":
		return run.Result{Stdout: "pkgid: org.python.Python.PythonFramework-3.10\npkg-version: v3.10.4"}
	case "pkgutil --pkg-info org.nodejs.node.pkg":
		return run.Result{Stdout: "volume: /\nlocation: /usr/local"}
	case "pkgutil --files org.nodejs.node.pkg":
		return run.Result{Stdout: "bin/node"}
	case "pkgutil --pkg-info org.python.Python.PythonFramework-3.10":
		return run.Result{Stdout: "volume: /\nlocation: /"}
	case "pkgutil --files org.python.Python.PythonFramework-3.10":
		return run.Result{Stdout: strings.TrimPrefix(frameworkPython, "/")}
	case "pkgutil --file-info /usr/local/bin/node":
		return run.Result{Stdout: "pkgid: org.nodejs.node.pkg\npkg-version: v20.5.1"}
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
	return Config{FS: mappedFS{root: root}, Runner: r, Home: "/home", Path: "/home/.nvm/versions/node/v22.22.1/bin:/opt/homebrew/bin:/usr/local/bin:/usr/bin:/manual/bin:/manual/bin:/missing:/usr/bin/python3"}, r
}
func TestAdaptersAndResolution(t *testing.T) {
	cfg, r := fixture(t)
	got := Scan(cfg)
	if got.ScanStatus != "complete" {
		t.Fatal(got.SkippedSources)
	}
	for _, name := range []string{"claude", "store", "worker"} {
		c := cfg
		c.Why = name
		extra := Scan(c)
		got.Tools = append(got.Tools, extra.Tools...)
	}
	seen := map[string]bool{}
	for _, tool := range got.Tools {
		for _, c := range tool.Copies {
			seen[c.Channel] = true
			if len(got.ReferencesChecked) == 0 || len(got.ReferencesNotChecked) != 4 {
				t.Fatal("missing report reference scope")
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
	cfg.TraceShell = false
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
	cfg.TraceShell = false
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

type resourceFS struct {
	FS
	resource os.DirEntry
	count    int
	appReads int
}

func (f *resourceFS) ReadDir(p string) ([]os.DirEntry, error) {
	if strings.HasPrefix(p, "/Applications") {
		f.appReads++
	}
	if p == "/Applications/Claude.app/Contents/Resources" {
		es := make([]os.DirEntry, f.count)
		for i := range es {
			es[i] = namedResource{DirEntry: f.resource, name: fmt.Sprintf("preset-%d.lrtemplate", i)}
		}
		return es, nil
	}
	return f.FS.ReadDir(p)
}

type namedResource struct {
	os.DirEntry
	name string
}

func (e namedResource) Name() string { return e.name }
func TestDoctorDoesNotEnumerateAppResources(t *testing.T) {
	cfg, _ := fixture(t)
	var scenario struct {
		Count int    `json:"count"`
		Name  string `json:"name"`
	}
	b, e := os.ReadFile("../../testdata/resources/scenario.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &scenario); e != nil {
		t.Fatal(e)
	}
	es, e := os.ReadDir("../../testdata/resources")
	if e != nil {
		t.Fatal(e)
	}
	var resource os.DirEntry
	for _, e := range es {
		if e.Name() == scenario.Name {
			resource = e
		}
	}
	if resource == nil {
		t.Fatal("missing fixture")
	}
	f := &resourceFS{FS: cfg.FS, resource: resource, count: scenario.Count}
	cfg.FS = f
	got := Scan(cfg)
	if f.appReads != 0 {
		t.Fatalf("broad scan enumerated %d application directories", f.appReads)
	}
	for _, tool := range got.Tools {
		if strings.HasSuffix(tool.Name, ".lrtemplate") {
			t.Fatal("resource admitted as a tool")
		}
	}
	var text, js bytes.Buffer
	if e := report.Write(&text, got, "doctor", false, false); e != nil {
		t.Fatal(e)
	}
	if e := report.Write(&js, got, "doctor", false, true); e != nil {
		t.Fatal(e)
	}
	if text.Len() > 200000 || js.Len() > 200000 {
		t.Fatalf("oversized report: text=%d json=%d", text.Len(), js.Len())
	}
}
func TestExecutableHeaders(t *testing.T) {
	cfg, _ := fixture(t)
	s := Scanner{Config: cfg}
	if !s.executableHeader("/Applications/Claude.app/Contents/Resources/claude") {
		t.Fatal("shebang rejected")
	}
	if s.executableHeader("/Applications/Claude.app/Contents/Info.plist") {
		t.Fatal("data accepted")
	}
}

func TestNormalizedVersions(t *testing.T) {
	for _, v := range []string{"20.5.1", "v20.5.1", " vv20.5.1 "} {
		if got := normalizedVersion(v); got != "20.5.1" {
			t.Fatal(got)
		}
	}
}

func TestFrameworkReceiptUsesRealVolumeRelativePath(t *testing.T) {
	cfg, r := fixture(t)
	cfg.Why = "python3"
	got := Scan(cfg)
	for _, tool := range got.Tools {
		for _, c := range tool.Copies {
			if strings.Contains(c.RealPath, "Python.framework/") && c.Channel != "pkg" {
				t.Fatalf("Framework was not pkg: %+v", c)
			}
		}
	}
	absolute, relative := false, false
	for _, call := range r.calls {
		if call == "pkgutil --file-info /Library/Frameworks/Python.framework/Versions/3.10/bin/python3" {
			absolute = true
		}
		if call == "pkgutil --file-info Library/Frameworks/Python.framework/Versions/3.10/bin/python3" {
			relative = true
		}
		if call == "pkgutil --file-info /usr/local/bin/python3" {
			t.Fatal("queried symlink spelling")
		}
	}
	if !absolute || !relative {
		t.Fatal(r.calls)
	}
}

func TestRealPathSharesStrictestLevelAndReferences(t *testing.T) {
	ref := model.Reference{Kind: "path-reference", Location: "/fixture/config"}
	r := model.Report{Tools: []model.Tool{{Name: "python3", Copies: []model.Copy{{RealPath: "/framework/python3", Channel: "pkg", Level: "review"}, {RealPath: "/framework/python3", Level: "in-use", References: []model.Reference{ref}}}}, {Name: "python3.10", Copies: []model.Copy{{RealPath: "/framework/python3", Level: "removable"}}}}}
	synchronizeCopies(&r)
	for _, tool := range r.Tools {
		for _, c := range tool.Copies {
			if c.Level != "in-use" || len(c.References) != 1 || c.References[0] != ref {
				t.Fatal(c)
			}
		}
	}
	// Active and system precedence still win exactly as in rules.Classify.
	r.Tools[0].Copies[0].Channel = "system"
	synchronizeCopies(&r)
	if r.Tools[1].Copies[0].Level != "protected" {
		t.Fatal("precedence changed")
	}
}

func TestAssociatedPackagesExcludeHiddenEntries(t *testing.T) {
	cfg, _ := fixture(t)
	s := Scanner{Config: cfg}
	c := model.Copy{}
	s.nodePackages(&c, "/usr/local")
	if len(c.TakesWithIt) != 1 || c.TakesWithIt[0] != "pnpm" {
		t.Fatal(c.TakesWithIt)
	}
}

func TestActiveLevelBelongsOnlyToResolvedEntry(t *testing.T) {
	r := model.Report{Tools: []model.Tool{{Name: "2to3", Copies: []model.Copy{{RealPath: "/framework/2to3", Channel: "pkg", Resolution: "active"}, {RealPath: "/framework/2to3", Channel: "pkg", Resolution: "shadowed"}, {RealPath: "/framework/2to3", Channel: "pkg", Resolution: "not-on-path"}}}}}
	synchronizeCopies(&r)
	copies := r.Tools[0].Copies
	if copies[0].Level != "active" || copies[1].Level != "in-use" || copies[2].Level != "in-use" {
		t.Fatal(copies)
	}
}

func TestFrameworkWithoutReceiptUsesLayoutEvidence(t *testing.T) {
	cfg, r := fixture(t)
	r.noReceipt = true
	cfg.Why = "python3"
	got := Scan(cfg)
	found := false
	for _, tool := range got.Tools {
		for _, c := range tool.Copies {
			if strings.HasPrefix(c.RealPath, "/Library/Frameworks/Python.framework/Versions/") {
				found = true
				if c.Channel != "manual" || c.OwnerDetail != report.FrameworkLayoutOwner || c.ChannelEvidence != report.FrameworkLayoutEvidence {
					t.Fatal(c)
				}
			}
		}
	}
	if !found {
		t.Fatal("missing Framework fixture")
	}
}

func TestOverviewActiveUsesFirstPATHMatch(t *testing.T) {
	cfg, _ := fixture(t)
	r := Scan(cfg)
	for _, tool := range r.Tools {
		if tool.Name != "node" {
			continue
		}
		var active *model.Copy
		minIndex := int(^uint(0) >> 1)
		for i := range tool.Copies {
			c := &tool.Copies[i]
			if c.OnPath && c.PathIndex < minIndex {
				minIndex = c.PathIndex
			}
			if c.Resolution == "active" {
				active = c
			}
		}
		if active == nil || active.PathIndex != minIndex || active.Path != "/home/.nvm/versions/node/v22.22.1/bin/node" {
			t.Fatalf("active=%+v copies=%+v", active, tool.Copies)
		}
		return
	}
	t.Fatal("node fixture missing")
}
