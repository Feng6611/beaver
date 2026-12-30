package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Feng6611/beaver/internal/apply"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/run"
	"github.com/Feng6611/beaver/internal/scan"
	"github.com/Feng6611/beaver/internal/update"
)

type versionFixtureFS struct {
	emptyFS
	historyFixture
}

func (f versionFixtureFS) Stat(p string) (fs.FileInfo, error)    { return f.Lstat(p) }
func (f versionFixtureFS) EvalSymlinks(p string) (string, error) { _, err := f.Stat(p); return p, err }
func (f versionFixtureFS) ReadFile(p string) ([]byte, error)     { return f.historyFixture.ReadFile(p) }
func (f versionFixtureFS) ReadDir(p string) ([]fs.DirEntry, error) {
	return f.tree.ReadDir(strings.TrimPrefix(p, "/"))
}
func (f versionFixtureFS) Mkdir(p string, mode fs.FileMode) error {
	return f.Create(p, nil, mode|fs.ModeDir)
}
func (f versionFixtureFS) Lock(_ string) (func(), error) { return func() {}, nil }
func (f versionFixtureFS) Append(p string, b []byte) error {
	old, _ := f.ReadFile(p)
	return f.Replace(p, old, append(old, b...), 0600)
}
func (f versionFixtureFS) Create(p string, b []byte, mode fs.FileMode) error {
	if _, err := f.Stat(p); err == nil {
		return fs.ErrExist
	}
	f.tree[strings.TrimPrefix(p, "/")] = &fstest.MapFile{Mode: mode, Data: bytes.Clone(b)}
	return nil
}
func (f versionFixtureFS) Replace(p string, old, data []byte, mode fs.FileMode) error {
	got, _ := f.ReadFile(p)
	if !bytes.Equal(got, old) {
		return fs.ErrExist
	}
	f.tree[strings.TrimPrefix(p, "/")] = &fstest.MapFile{Mode: mode, Data: bytes.Clone(data)}
	return nil
}

type fixtureUpdates struct {
	queries int
	writes  [][]string
}

func (r *fixtureUpdates) Run(_ string, args ...string) run.Result {
	switch args[0] {
	case "--prefix":
		return run.Result{Stdout: "/opt/homebrew\n"}
	case "outdated":
		r.queries++
		return run.Result{Stdout: `{"formulae":[
			{"name":"major","installed_versions":["1.2.0"],"current_version":"2.0.0"},
			{"name":"pinned","installed_versions":["1.2.0"],"current_version":"1.2.1","pinned":true},
			{"name":"patch","installed_versions":["1.2.0"],"current_version":"1.2.1"},
			{"name":"zlib","installed_versions":["1.2.0"],"current_version":"1.3.0"},
			{"name":"aom","installed_versions":["1.2.0"],"current_version":"1.3.0"},
			{"name":"unknown-origin","installed_versions":["1.2.0"],"current_version":"1.3.0"}],"casks":[]}`}
	case "info":
		return run.Result{Stdout: `{"formulae":[
			{"name":"patch","tap":"homebrew/core","installed":[{"installed_on_request":true}]},
			{"name":"major","tap":"homebrew/core","installed":[{"installed_on_request":true}]},
			{"name":"pinned","tap":"homebrew/core","installed":[{"installed_on_request":true}]},
			{"name":"aom","tap":"homebrew/core","installed":[{"installed_on_request":false}]},
			{"name":"zlib","tap":"homebrew/core","installed":[{"installed_on_request":false}]},
			{"name":"unknown-origin","tap":"homebrew/core","installed":[{}]}],"casks":[]}`}
	default:
		return run.Result{}
	}
}
func (r *fixtureUpdates) WriteCommand(args []string) run.Result {
	r.writes = append(r.writes, slices.Clone(args))
	return run.Result{}
}

func versionCLI(t *testing.T) (scan.Config, execution, *fixtureUpdates, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	// Scripted TTY tests feed line prompts through execution.in. Bubble Tea
	// reads the real terminal and has separate coverage in interactive_test.go.
	t.Setenv("TERM", "dumb")
	f := versionFixtureFS{historyFixture: historyFixture{tree: fstest.MapFS{
		"fixture": {Mode: fs.ModeDir | 0700}, "opt/homebrew/bin/brew": {Mode: 0755},
	}}}
	r := &fixtureUpdates{}
	out, errout := &bytes.Buffer{}, &bytes.Buffer{}
	cfg := scan.Config{FS: f, Runner: r, Home: "/fixture"}
	x := execution{out: out, err: errout, in: bufio.NewReader(strings.NewReader("y\n")),
		engine: apply.Engine{Home: cfg.Home, FS: f, Writer: r, Now: func() time.Time { return time.Unix(1000, 0) }}}
	return cfg, x, r, out, errout
}

func TestUpgradeApplyDoesNotUpgradeMajorByDefault(t *testing.T) {
	cfg, x, r, out, errout := versionCLI(t)
	if code := runCLI([]string{"upgrade", "--yes"}, cfg, x); code != 11 || len(r.writes) != 1 || r.writes[0][3] != "patch" || r.queries != 2 {
		t.Fatalf("code %d, writes %+v queries %d\nout %q\nerr %q", code, r.writes, r.queries, out, errout)
	}
	if code := runCLI([]string{"upgrade", "--yes", "major"}, cfg, x); code != 11 || len(r.writes) != 1 {
		t.Fatalf("major accepted outside tty: code %d, writes %+v", code, r.writes)
	}

}

func TestOutdatedCacheAndRefresh(t *testing.T) {
	cfg, x, r, out, errout := versionCLI(t)
	for i, args := range [][]string{{"upgrade", "--plan", "--json"}, {"upgrade", "--plan", "--json"}, {"upgrade", "--plan", "--json", "--refresh"}} {
		out.Reset()
		if code := runCLI(args, cfg, x); code != 0 || r.queries != []int{1, 1, 2}[i] || !strings.Contains(out.String(), `"scan_status":"complete"`) {
			t.Fatalf("case %d code %d queries %d out %q err %q", i, code, r.queries, out, errout)
		}
	}
	if len(r.writes) != 0 {
		t.Fatal(r.writes)
	}
	cached := filepath.Join(cfg.Home, "Library", "Caches", "beaver", "outdated.json")
	if _, err := cfg.FS.Stat(cached); err != nil {
		t.Fatal(err)
	}
}

func TestOutdatedExpandsDependencyInventoryOnlyWithAll(t *testing.T) {
	cfg, x, _, out, errout := versionCLI(t)
	cfg.Path = "/fixture/.nvm/versions/node/v22.22.1/bin"
	cfg.FS.(versionFixtureFS).tree[strings.TrimPrefix(cfg.Path, "/")+"/node"] = &fstest.MapFile{Mode: 0755}
	for _, all := range []bool{false, true} {
		args := []string{"upgrade", "--plan"}
		if all {
			args = append(args, "--all")
		}
		out.Reset()
		if code := runCLI(args, cfg, x); code != 0 {
			t.Fatalf("code %d, out %s err %s", code, out, errout)
		}
		got := out.String()
		if strings.Contains(got, "brew-formula:/") || strings.Contains(got, "nvm-node:") || !strings.Contains(got, "  brew  ") {
			t.Fatalf("expected channel instead of IDs:\n%s", got)
		}
		if !(strings.Index(got, "patch") < strings.Index(got, "Major updates") &&
			strings.Index(got, "Major updates") < strings.Index(got, "pinned") &&
			strings.HasSuffix(got, "Managed by nvm; update with nvm.  v22.22.1\n")) {
			t.Fatalf("wrong group or nvm note location:\n%s", got)
		}
		if all {
			if !(strings.Index(got, "aom") >= 0 && strings.Index(got, "aom") < strings.Index(got, "patch") &&
				strings.Index(got, "patch") < strings.Index(got, "unknown-origin") && strings.Index(got, "unknown-origin") < strings.Index(got, "zlib")) ||
				strings.Contains(got, "folded") {
				t.Fatalf("expanded order:\n%s", got)
			}
		} else if strings.Contains(got, "aom") || strings.Contains(got, "zlib") || strings.Contains(got, "unknown-origin") ||
			!strings.Contains(got, fmt.Sprintf(report.HiddenDependencies, 2)) {
			t.Fatalf("dependency summary:\n%s", got)
		}

		out.Reset()
		if code := runCLI(append(args, "--json"), cfg, x); code != 0 {
			t.Fatalf("code %d, out %s err %s", code, out, errout)
		}
		var result update.Result
		if err := json.Unmarshal(out.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if all && (len(result.Updates) != 7 || result.HiddenDependencies != 0) ||
			!all && (len(result.Updates) != 4 || result.HiddenDependencies != 2 || result.HiddenUnknownInstalls != 1) {
			t.Fatalf("all=%t unexpected JSON: %+v", all, result)
		}
	}
}

func TestUpdateNumberingMatchesVisibleChoices(t *testing.T) {
	cfg, x, r, out, errout := versionCLI(t)
	x.tty = true
	x.in = bufio.NewReader(strings.NewReader("3\n1 2\n\ny\n"))
	cfg.Path = "/fixture/.nvm/versions/node/v22.22.1/bin"
	cfg.FS.(versionFixtureFS).tree[strings.TrimPrefix(cfg.Path, "/")+"/node"] = &fstest.MapFile{Mode: 0755}
	if code := runCLI([]string{"upgrade"}, cfg, x); code != 0 || len(r.writes) != 1 || r.writes[0][3] != "major" || !strings.Contains(errout.String(), report.InvalidSelection) {
		t.Fatalf("code %d, commands %v\n%s\n%s", code, r.writes, out, errout)
	}
}

func TestUpgradePlanOnlyShowsRequestedActions(t *testing.T) {
	cfg, x, r, out, errout := versionCLI(t)
	if code := runCLI([]string{"upgrade", "--plan", "patch"}, cfg, x); code != 0 || len(r.writes) != 0 {
		t.Fatalf("code %d, writes %v\n%s\n%s", code, r.writes, out, errout)
	}
	got := out.String()
	for _, want := range []string{"Available updates", "patch", "1.2.0", "1.2.1"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q:\n%s", want, got)
		}
	}
	for _, unexpected := range []string{"major", "pinned", "unknown-origin"} {
		if strings.Contains(got, unexpected) {
			t.Fatalf("unexpected %q:\n%s", unexpected, got)
		}
	}
}

func TestUpdateTextFoldsOnlyNvmBundledPackages(t *testing.T) {
	const prefix = "/fixture/.nvm/versions/node/v20.9.0"
	rows, opts := updateText(update.Result{Updates: []model.Update{
		{Name: "npm", Kind: "npm-global", Scope: prefix, Blocked: report.NvmUpdate},
		{Name: "corepack", Kind: "npm-global", Scope: prefix, Blocked: report.NvmUpdate},
		{Name: "npm", Kind: "npm-global", Scope: "/usr/local", Blocked: report.NvmUpdate},
		{Name: "gemini-cli", Kind: "npm-global", Scope: prefix},
		{Name: "v20.9.0", Kind: "nvm-node", Path: prefix},
	}})
	if len(rows) != 2 || rows[0].Scope != "/usr/local" || rows[1].Name != "gemini-cli" ||
		!slices.Equal(opts.NvmVersions, []string{"v20.9.0"}) || !slices.Equal(opts.NvmHelpers, []string{"corepack", "npm"}) {
		t.Fatalf("rows=%+v opts=%+v", rows, opts)
	}
}

type partialUpgradeRunner struct{ fixtureUpdates }

func (r *partialUpgradeRunner) Run(name string, args ...string) run.Result {
	if len(args) > 0 && args[0] == "outdated" {
		r.queries++
		return run.Result{Stdout: `{"formulae":[{"name":"one","installed_versions":["1.0.0"],"current_version":"1.0.1"},{"name":"two","installed_versions":["1.0.0"],"current_version":"1.0.1"}],"casks":[]}`}
	}
	if len(args) > 0 && args[0] == "info" {
		return run.Result{Stdout: `{"formulae":[{"name":"one","tap":"homebrew/core","installed":[{"installed_on_request":true}]},{"name":"two","tap":"homebrew/core","installed":[{"installed_on_request":true}]}],"casks":[]}`}
	}
	return r.fixtureUpdates.Run(name, args...)
}
func (r *partialUpgradeRunner) WriteCommand(args []string) run.Result {
	r.writes = append(r.writes, slices.Clone(args))
	if len(r.writes) == 2 {
		return run.Result{Err: errors.New("fixture write failed")}
	}
	return run.Result{}
}
func TestUpgradePartialFailureReturnsEleven(t *testing.T) {
	cfg, x, _, out, errout := versionCLI(t)
	runner := &partialUpgradeRunner{}
	cfg.Runner = runner
	x.engine.Writer = runner
	if code := runCLI([]string{"upgrade", "--yes"}, cfg, x); code != 11 || len(runner.writes) != 2 {
		t.Fatalf("code=%d writes=%v out=%s err=%s", code, runner.writes, out, errout)
	}
}

func TestUpgradePlanMatchesFormerOutdatedOutput(t *testing.T) {
	cfgA, xA, _, outA, errA := versionCLI(t)
	cfgB, xB, _, outB, errB := versionCLI(t)
	codeA := xA.outdated(cfgA, []string{"--json", "--all"})
	codeB := runCLI([]string{"upgrade", "--plan", "--json", "--all"}, cfgB, xB)
	var a, b update.Result
	if codeA != codeB || json.Unmarshal(outA.Bytes(), &a) != nil || json.Unmarshal(outB.Bytes(), &b) != nil || !reflect.DeepEqual(a, b) {
		t.Fatalf("old=%d %s %s new=%d %s %s", codeA, outA, errA, codeB, outB, errB)
	}
}

type upgradePolicyRunner struct{ fixtureUpdates }

func (r *upgradePolicyRunner) Run(name string, args ...string) run.Result {
	if filepath.Base(name) == "mas" && len(args) > 0 && args[0] == "outdated" {
		return run.Result{Stdout: "  12345678  Sample App (1.2 → 1.3)\n"}
	}
	if len(args) > 0 && args[0] == "outdated" {
		r.queries++
		return run.Result{Stdout: `{"formulae":[{"name":"patch","installed_versions":["1.0.0"],"current_version":"1.0.1"},{"name":"minor","installed_versions":["1.0.0"],"current_version":"1.1.0"},{"name":"major","installed_versions":["1.0.0"],"current_version":"2.0.0"}],"casks":[]}`}
	}
	if len(args) > 0 && args[0] == "info" {
		return run.Result{Stdout: `{"formulae":[{"name":"patch","tap":"homebrew/core","installed":[{"installed_on_request":true}]},{"name":"minor","tap":"homebrew/core","installed":[{"installed_on_request":true}]},{"name":"major","tap":"homebrew/core","installed":[{"installed_on_request":true}]}],"casks":[]}`}
	}
	return r.fixtureUpdates.Run(name, args...)
}
func TestUpgradeNonTTYOnlyPatchMinorAndNeverMASOrMajor(t *testing.T) {
	cfg, x, _, out, errout := versionCLI(t)
	runner := &upgradePolicyRunner{}
	cfg.Runner = runner
	x.engine.Writer = runner
	cfg.FS.(versionFixtureFS).tree["opt/homebrew/bin/mas"] = &fstest.MapFile{Mode: 0755}
	_, _, result := x.checkUpdates(cfg, true, false)
	if !slices.ContainsFunc(result.Updates, func(u model.Update) bool { return u.Kind == "mas" }) {
		t.Fatalf("MAS fixture absent: %+v", result)
	}
	if code := runCLI([]string{"upgrade", "--yes"}, cfg, x); code != 11 || len(runner.writes) != 2 {
		t.Fatalf("code=%d writes=%v out=%s err=%s", code, runner.writes, out, errout)
	}
	for _, argv := range runner.writes {
		if filepath.Base(argv[0]) != "brew" || argv[3] == "major" {
			t.Fatal(argv)
		}
	}
}

func TestRequestedUpdatesAcceptCommandNames(t *testing.T) {
	r := model.Report{Tools: []model.Tool{
		{Name: "claude", Copies: []model.Copy{{UnitID: "code"}}},
		{Name: "gemini", Copies: []model.Copy{{UnitID: "other"}}},
	}}
	rows := []model.Update{{Name: "@anthropic-ai/claude-code", UnitID: "code"}, {Name: "gemini", UnitID: "gemini"}, {Name: "other", UnitID: "other"}}
	for _, tc := range []struct {
		names []string
		want  []string
	}{
		{nil, []string{"code", "gemini", "other"}},
		{[]string{"claude"}, []string{"code"}},
		{[]string{"gemini"}, []string{"gemini"}}, // A package name wins over a command.
		{[]string{"other", "claude"}, []string{"code", "other"}},
	} {
		got, err := requestedUpdates(tc.names, r, rows)
		ids := []string{}
		for _, u := range got {
			ids = append(ids, u.UnitID)
		}
		if err != nil || !slices.Equal(ids, tc.want) {
			t.Errorf("%v: got %v, %v", tc.names, ids, err)
		}
	}
	if _, err := requestedUpdates([]string{"claude", "missing"}, r, rows); err == nil {
		t.Error("unknown name accepted")
	}
}

type npmFixtureFS struct {
	versionFixtureFS
	prefix string
}

func (f npmFixtureFS) EvalSymlinks(p string) (string, error) {
	if p == f.prefix+"/bin/npm" {
		p = f.prefix + "/lib/node_modules/npm/bin/npm-cli.js"
	}
	return f.versionFixtureFS.EvalSymlinks(p)
}

type npmFixtureRunner struct{ fixtureUpdates }

func (r *npmFixtureRunner) Run(name string, args ...string) run.Result {
	if filepath.Base(name) == "npm" {
		return run.Result{ExitCode: 1, Stdout: `{"plain":{"current":"1.0.0","latest":"1.0.1"},"scripted":{"current":"1.0.0","latest":"1.0.1"}}`}
	}
	return r.fixtureUpdates.Run(name, args...)
}

func TestUpgradeYesLeavesInstallScriptPackagesToNpm(t *testing.T) {
	cfg, x, _, out, errout := versionCLI(t)
	const prefix = "/fixture/.nvm/versions/node/v22.22.1"
	base := cfg.FS.(versionFixtureFS)
	for path, body := range map[string]string{
		"bin/node": "", "bin/npm": "", "lib/node_modules/npm/bin/npm-cli.js": "",
		"lib/node_modules/plain/package.json":    `{"name":"plain","version":"1.0.0"}`,
		"lib/node_modules/scripted/package.json": `{"name":"scripted","version":"1.0.0","scripts":{"postinstall":"node install.js"}}`,
	} {
		base.tree[strings.TrimPrefix(prefix, "/")+"/"+path] = &fstest.MapFile{Mode: 0755, Data: []byte(body)}
	}
	r := &npmFixtureRunner{}
	cfg.FS, cfg.Runner, cfg.Path = npmFixtureFS{base, prefix}, r, prefix+"/bin"
	x.engine.Writer = r
	if code := runCLI([]string{"upgrade", "--yes", "plain", "scripted"}, cfg, x); code != 11 || len(r.writes) != 1 || r.writes[0][5] != "plain@1.0.1" {
		t.Fatalf("code %d, writes %v\n%s\n%s", code, r.writes, out, errout)
	}
	out.Reset()
	if code := runCLI([]string{"upgrade", "--plan", "scripted"}, cfg, x); code != 0 || !strings.Contains(out.String(), "Update with npm: npm install -g scripted@latest") {
		t.Fatalf("code %d\n%s\n%s", code, out, errout)
	}
}
