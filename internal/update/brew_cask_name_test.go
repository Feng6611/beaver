package update

import (
	"encoding/json"
	"testing"
)

// brew info --json=v2 gives casks a list of display names, formulae a string.
func TestBrewInfoAcceptsCaskNameList(t *testing.T) {
	data := `{"formulae":[{"name":"git","tap":"homebrew/core","installed":[]}],"casks":[{"token":"claude-code","name":["Claude Code"],"tap":"homebrew/cask","installed":"2.1.274","auto_updates":null,"artifacts":[]}]}`
	var installed struct{ Formulae, Casks []brewInstalled }
	if err := json.Unmarshal([]byte(data), &installed); err != nil {
		t.Fatal(err)
	}
	if installed.Formulae[0].shortName() != "git" || installed.Casks[0].shortName() != "claude-code" {
		t.Fatalf("%+v", installed)
	}
}
