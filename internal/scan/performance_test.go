package scan

import (
	"encoding/json"
	"fmt"
	"github.com/Feng6611/beaver/internal/run"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"
)

type performanceScenario struct {
	PkgFiles      int `json:"pkg_files"`
	BrewFormulas  int `json:"brew_formulas"`
	Aliases       int `json:"aliases_per_file"`
	ManagerDelay  int `json:"manager_delay_ms"`
	MetadataDelay int `json:"metadata_delay_ms"`
}
type performanceFS struct {
	files fstest.MapFS
	real  map[string]string
	delay time.Duration
}

func (f *performanceFS) ReadFile(p string) ([]byte, error) {
	b, e := fs.ReadFile(f.files, strings.TrimPrefix(p, "/"))
	if e == nil {
		time.Sleep(f.delay)
	}
	return b, e
}
func (f *performanceFS) ReadHead(p string, n int) ([]byte, error) {
	b, e := f.ReadFile(p)
	if len(b) > n {
		b = b[:n]
	}
	return b, e
}
func (f *performanceFS) ReadDir(p string) ([]os.DirEntry, error) {
	return fs.ReadDir(f.files, strings.TrimPrefix(p, "/"))
}
func (f *performanceFS) Stat(p string) (os.FileInfo, error) {
	return fs.Stat(f.files, strings.TrimPrefix(p, "/"))
}
func (f *performanceFS) EvalSymlinks(p string) (string, error) {
	if real := f.real[p]; real != "" {
		return real, nil
	}
	return p, nil
}
func (f *performanceFS) Glob(p string) ([]string, error) {
	v, e := fs.Glob(f.files, strings.TrimPrefix(p, "/"))
	for i := range v {
		v[i] = "/" + v[i]
	}
	return v, e
}

type performanceRunner struct {
	delay  time.Duration
	mu     sync.Mutex
	counts map[string]int
}

func (r *performanceRunner) Run(n string, a ...string) run.Result {
	name := filepath.Base(n)
	r.mu.Lock()
	r.counts[name]++
	r.mu.Unlock()
	if name == "pkgutil" {
		time.Sleep(r.delay)
		switch a[0] {
		case "--pkg-info":
			return run.Result{Stdout: "volume: /\nlocation: /usr/local/lib"}
		case "--files":
			var files []string
			for i := range 40 {
				files = append(files, fmt.Sprintf("pkg%d", i))
			}
			return run.Result{Stdout: strings.Join(files, "\n")}
		}
		return run.Result{Stdout: "pkgid: fixture.package\npkg-version: 1.0"}
	}
	if name == "brew" {
		time.Sleep(r.delay)
		if len(a) == 1 {
			return run.Result{Stdout: "/opt/homebrew"}
		}
	}
	return run.Result{}
}
func performanceFixture(tb testing.TB) (Config, *performanceRunner) {
	tb.Helper()
	b, e := os.ReadFile("../../testdata/performance/scenario.json")
	if e != nil {
		tb.Fatal(e)
	}
	var scenario performanceScenario
	if e = json.Unmarshal(b, &scenario); e != nil {
		tb.Fatal(e)
	}
	f := &performanceFS{files: fstest.MapFS{}, real: map[string]string{}, delay: time.Duration(scenario.MetadataDelay) * time.Millisecond}
	add := func(p string) {
		f.files[strings.TrimPrefix(p, "/")] = &fstest.MapFile{Data: []byte("#!/bin/sh\n"), Mode: 0755}
	}
	add("/opt/homebrew/bin/brew")
	for i := 0; i < scenario.PkgFiles; i++ {
		real := fmt.Sprintf("/usr/local/lib/pkg%d", i)
		add(real)
		for j := 0; j < scenario.Aliases; j++ {
			p := fmt.Sprintf("/usr/local/bin/pkg%d-a%d", i, j)
			add(p)
			f.real[p] = real
		}
	}
	for i := 0; i < scenario.BrewFormulas; i++ {
		real := fmt.Sprintf("/opt/homebrew/Cellar/f%d/1/bin/brew%d", i, i)
		add(real)
		f.files[fmt.Sprintf("opt/homebrew/Cellar/f%d/1/INSTALL_RECEIPT.json", i)] = &fstest.MapFile{Data: []byte(`{"installed_on_request":true,"runtime_dependencies":[]}`)}
		for j := 0; j < scenario.Aliases; j++ {
			p := fmt.Sprintf("/opt/homebrew/bin/brew%d-a%d", i, j)
			add(p)
			f.real[p] = real
		}
	}
	r := &performanceRunner{delay: time.Duration(scenario.ManagerDelay) * time.Millisecond, counts: map[string]int{}}
	return Config{FS: f, Runner: r, Home: "/home", Path: "/usr/local/bin:/opt/homebrew/bin"}, r
}
func TestProfileFixture(t *testing.T) {
	cfg, runner := performanceFixture(t)
	cfg.Profile = func(stage string, d time.Duration) { t.Logf("stage=%s elapsed=%s", stage, d.Round(time.Microsecond)) }
	started := time.Now()
	r := Scan(cfg)
	t.Logf("total=%s commands=%v tools=%d", time.Since(started).Round(time.Microsecond), runner.counts, len(r.Tools))
	if r.ScanStatus != "complete" {
		t.Fatal(r.SkippedSources)
	}
}
func BenchmarkScanFixture(b *testing.B) {
	for i := 0; i < b.N; i++ {
		cfg, _ := performanceFixture(b)
		Scan(cfg)
	}
}

type countingMetadataFS struct {
	FS
	mu    sync.Mutex
	reads map[string]int
}

func (f *countingMetadataFS) ReadFile(p string) ([]byte, error) {
	f.mu.Lock()
	f.reads[p]++
	f.mu.Unlock()
	return f.FS.ReadFile(p)
}
func TestMetadataAndManagerCachesIgnoreAliases(t *testing.T) {
	cfg, r := performanceFixture(t)
	cfg.FS.(*performanceFS).delay = 0
	r.delay = 0
	f := &countingMetadataFS{FS: cfg.FS, reads: map[string]int{}}
	cfg.FS = f
	Scan(cfg)
	receipts := 0
	for p, n := range f.reads {
		if strings.HasSuffix(p, "/INSTALL_RECEIPT.json") {
			receipts++
			if n != 1 {
				t.Fatalf("receipt %s read %d times", p, n)
			}
		}
	}
	if receipts != 24 || r.counts["pkgutil"] != 42 || r.counts["brew"] != 2 {
		t.Fatalf("cache misses: receipts=%d calls=%v", receipts, r.counts)
	}
}
