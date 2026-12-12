package rules

import (
	"github.com/Feng6611/beaver/internal/model"
	"testing"
)

func TestPriority(t *testing.T) {
	for _, tt := range []struct {
		name string
		c    model.Copy
		want string
	}{
		{"system wins", model.Copy{Channel: "system", Resolution: "active", Running: true}, "protected"},
		{"bundle wins", model.Copy{Channel: "app-bundled", Resolution: "active"}, "app-bundled"},
		{"active wins", model.Copy{Channel: "pkg", Resolution: "active", Running: true}, "active"},
		{"running wins", model.Copy{Channel: "pkg", Running: true}, "in-use"},
		{"references win", model.Copy{Channel: "manual", References: []model.Reference{{Location: "config"}}}, "in-use"},
		{"associated packages", model.Copy{Channel: "nvm-node", TakesWithIt: []string{"npm"}}, "review"},
		{"pkg", model.Copy{Channel: "pkg"}, "review"},
		{"framework", model.Copy{Channel: "manual", RealPath: "/Library/Frameworks/Python.framework/Versions/3.10/bin/python3"}, "review"},
		{"formula", model.Copy{Channel: "brew-formula"}, "removable"},
		{"cask", model.Copy{Channel: "brew-cask"}, "removable"},
		{"npm", model.Copy{Channel: "npm-global"}, "removable"},
		{"nvm", model.Copy{Channel: "nvm-node"}, "removable"},
		{"manual", model.Copy{Channel: "manual"}, "untouched"},
		{"pip script", model.Copy{Channel: "pip-script"}, "untouched"},
		{"unknown", model.Copy{Channel: "unknown"}, "untouched"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, reasons := Classify(tt.c)
			if got != tt.want || len(reasons) == 0 {
				t.Fatalf("%s %v", got, reasons)
			}
		})
	}
}

func TestPipScriptUsesManualClassificationRules(t *testing.T) {
	for _, c := range []model.Copy{{}, {Resolution: "active"}, {Running: true}, {References: []model.Reference{{Location: "fixture"}}}, {TakesWithIt: []string{"impact"}}} {
		c.Channel = "manual"
		want, _ := Classify(c)
		c.Channel = "pip-script"
		got, _ := Classify(c)
		if got != want {
			t.Fatalf("manual=%s pip-script=%s", want, got)
		}
	}
}
