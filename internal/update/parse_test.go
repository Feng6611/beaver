package update

import (
	"errors"
	"slices"
	"testing"

	"github.com/Feng6611/beaver/internal/model"
	messages "github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/rules"
	"github.com/Feng6611/beaver/internal/run"
)

type fakeRunner func(string, ...string) run.Result

func (r fakeRunner) Run(name string, args ...string) run.Result { return r(name, args...) }

func TestBrewPolicyMetadata(t *testing.T) {
	r := fakeRunner(func(_ string, args ...string) run.Result {
		switch args[0] {
		case "outdated":
			return run.Result{Stdout: `{"formulae":[
				{"name":"sample","installed_versions":["1.1.1","2.1.0"],"current_version":"2.1.1"},
				{"name":"someone/tap/widget","installed_versions":["1.1"],"current_version":"1.2"}],
				"casks":[{"name":"trusted","installed_versions":["1.1"],"current_version":"1.2"}]}`}
		case "info":
			return run.Result{Stdout: `{"formulae":[{"name":"sample","tap":"homebrew/core"},{"name":"widget","tap":"someone/tap"}],
				"casks":[{"token":"trusted","tap":"other/tap","artifacts":[{"app":["Trusted App.app"]}]},
				{"token":"auto","tap":"homebrew/cask","version":"1.2","installed":"1.1","auto_updates":true}]}`}
		case "trust":
			return run.Result{Stdout: `{"taps":[],"casks":["other/tap/trusted"]}`}
		}
		t.Fatalf("unexpected query %q", args)
		return run.Result{}
	})
	got, ok := brew(r, "/opt/homebrew/bin/brew")
	if !ok || len(got) != 4 || rules.Change(got[0].Current, got[0].Latest) != "major" ||
		got[1].Blocked != messages.TapUntrusted || got[2].Blocked != "" || got[2].Path != "/Applications/Trusted App.app" ||
		got[3].Blocked != messages.SelfUpdating {
		t.Fatalf("ok=%v %+v", ok, got)
	}
}

func TestNpmAndMasResults(t *testing.T) {
	r := fakeRunner(func(name string, args ...string) run.Result {
		if name == "mas" {
			return run.Result{Stdout: "  12345678  Sample App (1.2 → 1.3)\n"}
		}
		return run.Result{Stdout: `{"@test/pkg":{"current":"1.1.0","latest":"1.2.0"}}`, Err: errors.New("exit"), ExitCode: 1}
	})
	rows, ok := npm(r, "/fixture/bin/npm", "/fixture")
	if !ok || len(rows) != 1 || rows[0].UnitID != "npm-global:/fixture/lib/node_modules/@test/pkg" {
		t.Fatalf("%+v %t", rows, ok)
	}
	rows, ok = mas(r, "mas")
	if !ok || len(rows) != 1 || rows[0].UnitID != "mas:12345678" || rows[0].Blocked != messages.MasPrivileges {
		t.Fatalf("%+v %t", rows, ok)
	}
}

func TestNpmOutdatedResultStatus(t *testing.T) {
	const report = `{"@anthropic-ai/claude-code":{"current":"2.1.7","latest":"2.1.8"},"@google/gemini-cli":{"current":"0.20.0","latest":"0.21.0"},"incomplete":{"wanted":"1.0.0"}}`
	for _, tc := range []struct {
		name   string
		result run.Result
		ok     bool
		count  int
	}{
		{"updates with stderr", run.Result{ExitCode: 1, Err: errors.New("exit status 1"), Stdout: report, Stderr: "npm error code ENOTFOUND"}, true, 2},
		{"empty object at exit 1", run.Result{ExitCode: 1, Err: errors.New("exit status 1"), Stdout: "{}"}, true, 0},
		{"empty object at exit 0", run.Result{Stdout: "{}"}, true, 0},
		{"malformed data", run.Result{ExitCode: 1, Stdout: "npm error"}, false, 0},
		{"array", run.Result{ExitCode: 1, Stdout: "[]"}, false, 0},
		{"null", run.Result{ExitCode: 1, Stdout: "null"}, false, 0},
		{"other exit code", run.Result{ExitCode: 2, Stdout: report}, false, 0},
		{"timeout", run.Result{ExitCode: 1, TimedOut: true, Stdout: report}, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const prefix = "/fixture/.nvm/versions/node/v22.22.1"
			executable := prefix + "/bin/npm"
			r := fakeRunner(func(name string, args ...string) run.Result {
				if name != executable || !slices.Equal(args, []string{"--prefix", prefix, "outdated", "--global", "--json"}) {
					t.Fatalf("unexpected query %s %q", name, args)
				}
				return tc.result
			})
			rows, ok := npm(r, executable, prefix)
			if ok != tc.ok || len(rows) != tc.count {
				t.Fatalf("ok=%t rows=%+v", ok, rows)
			}
			if tc.count == 2 && (!slices.ContainsFunc(rows, func(u model.Update) bool { return u.Name == "@anthropic-ai/claude-code" }) ||
				!slices.ContainsFunc(rows, func(u model.Update) bool { return u.Name == "@google/gemini-cli" })) {
				t.Fatalf("missing npm updates: %+v", rows)
			}
		})
	}
}

func TestBrewInstallRequestUsesReceiptEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, installed  string
		known, requested bool
	}{
		{"direct", `[{"installed_on_request":true}]`, true, true},
		{"dependency", `[{"installed_on_request":false}]`, true, false},
		{"any direct receipt", `[{"installed_on_request":false},{"installed_on_request":true}]`, true, true},
		{"unknown receipt", `[{"installed_on_request":false},{}]`, false, false},
		{"missing receipts", `[]`, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			meta := brewInstalled{Installed: []byte(tc.installed)}
			got := meta.installedOnRequest()
			if (got != nil) != tc.known || got != nil && *got != tc.requested {
				t.Fatalf("installed on request = %v", got)
			}
		})
	}
}

func TestNpmNodeVersionsUseScannedPrefixes(t *testing.T) {
	const nvm = "/fixture/.nvm/versions/node/v20.9.0"
	const pkg = "/usr/local"
	const brew = "/opt/homebrew"
	nvmVersion, pkgVersion, brewVersion := "20.9.0", "22.22.1", "25.3.0"
	r := model.Report{Tools: []model.Tool{{Name: "node", Copies: []model.Copy{
		{RealPath: nvm + "/bin/node", Version: &nvmVersion},
		{RealPath: pkg + "/bin/node", Version: &pkgVersion},
		{Path: brew + "/bin/node", RealPath: brew + "/Cellar/node/25.3.0/bin/node", Version: &brewVersion},
	}}}}
	m := model.Managers{NPM: map[string]string{nvm: nvm + "/bin/npm", pkg: pkg + "/bin/npm"}}
	if got := npmNodeVersions(r, m); len(got) != 2 {
		t.Fatalf("version without a verified npm: %v", got)
	}
	m.NPM[brew] = brew + "/bin/npm"
	got := npmNodeVersions(r, m)
	if len(got) != 3 || got[brew] != brewVersion || got[nvm] != nvmVersion || got[pkg] != pkgVersion {
		t.Fatalf("node versions: %v", got)
	}
}
