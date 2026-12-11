package update

import (
	"errors"
	"testing"

	messages "github.com/Feng6611/muster/internal/report"
	"github.com/Feng6611/muster/internal/rules"
	"github.com/Feng6611/muster/internal/run"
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
		got[3].Blocked != messages.TODO_SelfUpdating {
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
	if !ok || len(rows) != 1 || rows[0].UnitID != "mas:12345678" || rows[0].Blocked != messages.TODO_MasPrivileges {
		t.Fatalf("%+v %t", rows, ok)
	}
}

func TestRegistryFailureIsPartial(t *testing.T) {
	r := fakeRunner(func(_ string, _ ...string) run.Result {
		return run.Result{Stdout: `{}`, Stderr: "npm error code ENOTFOUND", Err: errors.New("exit"), ExitCode: 1}
	})
	if _, ok := npm(r, "/fixture/bin/npm", "/fixture"); ok {
		t.Fatal("registry error treated as an empty successful result")
	}
}
