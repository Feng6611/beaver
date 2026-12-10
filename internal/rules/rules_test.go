package rules

import (
	"github.com/Feng6611/muster/internal/model"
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
func TestPlanSafety(t *testing.T) {
	r := model.Report{Tools: []model.Tool{{Copies: []model.Copy{{ID: "safe", Level: "protected", Channel: "system"}, {ID: "pkg", Level: "review", Channel: "pkg"}, {ID: "npm", Level: "removable", Channel: "npm-global", OwnerDetail: "a'b", RealPath: "/node/lib/node_modules/a'b/bin"}}}}}
	a := Plan(r)
	if len(a) != 2 || a[0].Command != "" || a[1].Command != "npm --prefix '/node' uninstall --global 'a'\"'\"'b'" {
		t.Fatalf("%+v", a)
	}
}
