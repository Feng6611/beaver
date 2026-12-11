package scan

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Feng6611/muster/internal/model"
)

func TestPathStaticLocationsAndJSONCompatibility(t *testing.T) {
	s := Scanner{Config: Config{Home: "/fixture"}, configs: map[string]string{
		"/fixture/.zshrc":    "export PATH=$HOME/.local/bin:$PATH\n# PATH=~/.local/bin\nexport PATH=~/.local/bin:$PATH\n",
		"/fixture/.zprofile": "export PATH=$HOME/.local/bin:$PATH\n",
	}}
	got := s.pathSourceLocations("/fixture/.local/bin")
	if len(got) != 3 || !strings.Contains(got[0], ".zprofile:1") || !strings.Contains(got[2], ".zshrc:3") {
		t.Fatal(got)
	}
	before := model.Finding{Kind: "path-duplicate", Path: "/fixture/.local/bin", Source: "unknown"}
	after := before
	after.SourceLocations = got
	a, _ := json.Marshal(before)
	b, _ := json.Marshal(after)
	if string(a) != string(b) {
		t.Fatal("text evidence changed JSON")
	}
}

func TestFrameworkRootReference(t *testing.T) {
	root := "/Library/Frameworks/Python.framework/Versions/3.10"
	location := "/fixture/Library/Application Support/Code/User/settings.json"
	s := Scanner{Config: Config{Home: "/fixture"}, configs: map[string]string{location: `{"python.defaultInterpreterPath":"` + root + `"}`}}
	c := model.Copy{Path: root + "/bin/python3.10", RealPath: root + "/bin/python3.10", Channel: "pkg"}
	s.references(&c)
	if len(c.References) != 1 || c.References[0].Location != location {
		t.Fatal(c.References)
	}
}
