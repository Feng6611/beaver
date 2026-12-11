package apply

import (
	"strings"
	"testing"

	"github.com/Feng6611/muster/internal/model"
	"github.com/Feng6611/muster/internal/run"
)

func TestManagerOutputRedactsNetworkValuesBeforeHistory(t *testing.T) {
	const brew = "/opt/homebrew/bin/brew"
	const token = "fixture_github_token"
	const proxy = "https://fixture-user:proxy%2Fsecret@proxy.invalid:443"
	_, secrets := run.ManagerEnvironment(brew, []string{
		"HOMEBREW_GITHUB_API_TOKEN=" + token, "HTTPS_PROXY=" + proxy,
	}, true)
	capture := newManagerCapture(secrets)
	out, errOut := capture.tail(), capture.tail()
	for _, chunk := range []string{"token " + token[:8], token[8:] + " proxy " + proxy + "\n"} {
		_, _ = out.Write([]byte(chunk))
	}
	_, _ = errOut.Write([]byte("credential: fixture-user:proxy/secret\ninstall complete"))
	engine, _ := fixtureEngine(t)
	engine.Writer = fixtureWriter(func([]string) run.Result {
		return run.Result{Stdout: capture.clean(out), Stderr: capture.clean(errOut)}
	})
	action := model.Action{UnitID: "fixture", Action: "upgrade-unit", Argv: []string{brew, "upgrade", "--formula", "fixture"}}
	if _, err := engine.Apply(action, nil, stable(action, Managers{Brew: brew})); err != nil {
		t.Fatal(err)
	}
	journal, err := engine.FS.ReadFile(engine.historyPath())
	if err != nil {
		t.Fatal(err)
	}
	for _, credential := range []string{token, proxy, "proxy%2Fsecret", "proxy/secret", "fixture-user"} {
		if strings.Contains(string(journal), credential) {
			t.Fatal("manager network credential entered history")
		}
	}
	if !strings.Contains(string(journal), "install complete") {
		t.Fatal("ordinary manager output was lost")
	}
}

func TestManagerOutputMasksSecretAcrossTailBoundary(t *testing.T) {
	const secret = "fixture-token-crossing-cut"
	const visibleSuffix = "cut"
	capture := newManagerCapture([]string{secret})
	out := capture.tail()
	_, _ = out.Write([]byte(strings.Repeat("x", tailSize) + secret))
	_, _ = out.Write([]byte(strings.Repeat("y", tailSize-len(visibleSuffix))))
	want := strings.Repeat("*", len(visibleSuffix)) + strings.Repeat("y", tailSize-len(visibleSuffix))
	if got := capture.clean(out); got != want {
		t.Fatal("truncated output retained part of a credential or changed the tail length")
	}
}
