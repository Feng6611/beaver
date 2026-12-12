package scan

import (
	"encoding/json"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/rules"
	"os"
	"strings"
	"testing"
)

func TestInstallUnitIdentity(t *testing.T) {
	for _, tt := range []struct {
		name       string
		c          model.Copy
		kind, root string
	}{
		{"nvm node", model.Copy{RealPath: "/home/.nvm/versions/node/v20.9.0/bin/node", Channel: "nvm-node"}, "nvm-node", "/home/.nvm/versions/node/v20.9.0"},
		{"npm package in node prefix", model.Copy{RealPath: "/home/.nvm/versions/node/v20.9.0/lib/node_modules/pkg/cli.js", Channel: "npm-global", OwnerDetail: "pkg"}, "npm-global", "/home/.nvm/versions/node/v20.9.0/lib/node_modules/pkg"},
		{"brew formula", model.Copy{RealPath: "/opt/homebrew/Cellar/python@3.10/3.10/bin/python3", Channel: "brew-formula"}, "brew-formula", "/opt/homebrew/Cellar/python@3.10"},
		{"brew cask", model.Copy{RealPath: "/opt/homebrew/Caskroom/claude/2/claude", Channel: "brew-cask"}, "brew-cask", "/opt/homebrew/Caskroom/claude"},
		{"pkg", model.Copy{RealPath: "/usr/local/bin/node", Channel: "pkg", OwnerDetail: "org.nodejs.node.pkg"}, "pkg", "/usr/local"},
		{"framework", model.Copy{RealPath: "/Library/Frameworks/Python.framework/Versions/3.10/bin/python3", Channel: "manual"}, "python-framework", "/Library/Frameworks/Python.framework/Versions/3.10"},
		{"MAS app", model.Copy{RealPath: "/Applications/Test.app/Contents/MacOS/Test", Channel: "mas"}, "mas", "/Applications/Test.app"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			k, _, root := unitIdentity(tt.c)
			if k != tt.kind || root != tt.root {
				t.Fatalf("%s %s", k, root)
			}
		})
	}
}
func TestRuntimeComponentsShareRuntimeUnit(t *testing.T) {
	for _, name := range []string{"npm", "npx", "corepack"} {
		t.Run(name, func(t *testing.T) {
			pkg := "npm"
			if name == "corepack" {
				pkg = "corepack"
			}
			r := model.Report{Tools: []model.Tool{{Name: "node", Copies: []model.Copy{{ID: "node#1", Path: "/home/.nvm/versions/node/v20.9.0/bin/node", RealPath: "/home/.nvm/versions/node/v20.9.0/bin/node", Channel: "nvm-node"}}}, {Name: name, Copies: []model.Copy{{ID: name + "#1", Path: "/home/.nvm/versions/node/v20.9.0/bin/" + name, RealPath: "/home/.nvm/versions/node/v20.9.0/lib/node_modules/" + pkg + "/bin/cli.js", Channel: "npm-global", OwnerDetail: pkg, Level: "removable"}}}}}
			buildInstallUnits(&r, nil)
			if len(r.Units) != 1 || !r.Tools[1].Copies[0].RuntimeComponent || r.Tools[0].Copies[0].UnitID != r.Tools[1].Copies[0].UnitID || len(rules.Plan(r)) != 0 {
				t.Fatal(r)
			}
		})
	}
}
func TestPythonRuntimeComponents(t *testing.T) {
	for _, name := range []string{"pip3", "pip3.10", "idle3", "pydoc3", "2to3", "2to3-3.10", "python3-config", "python3.10-config"} {
		t.Run(name, func(t *testing.T) {
			r := model.Report{Tools: []model.Tool{{Name: name, Copies: []model.Copy{{RealPath: "/opt/homebrew/Cellar/python@3.10/3.10/bin/" + name, Channel: "brew-formula", Level: "removable"}}}}}
			buildInstallUnits(&r, nil)
			if !r.Tools[0].Copies[0].RuntimeComponent || len(rules.Plan(r)) != 0 {
				t.Fatal(r)
			}
		})
	}
}
func TestPymupdfAliasesAreOneInstallation(t *testing.T) {
	real := "/opt/homebrew/Cellar/pymupdf/1/bin/pymupdf"
	r := model.Report{Tools: []model.Tool{{Name: "pymupdf", Copies: []model.Copy{{ID: "pymupdf#1", Path: "/opt/homebrew/bin/pymupdf", RealPath: real, Channel: "brew-formula", OnPath: true, Resolution: "shadowed", Level: "removable"}, {ID: "pymupdf#2", Path: real, RealPath: real, Channel: "brew-formula", Level: "removable"}}}}}
	buildInstallUnits(&r, nil)
	if model.ProviderCount(r.Tools[0]) != 1 || len(r.Units) != 1 || len(rules.Plan(r)) != 0 {
		t.Fatal(r)
	}
}
func TestPythonFormulaWithActiveHelperRequiresReview(t *testing.T) {
	r := model.Report{Tools: []model.Tool{{Name: "python3", Copies: []model.Copy{{ID: "old", RealPath: "/opt/homebrew/Cellar/python@3.10/3.10/bin/python3", Channel: "brew-formula", OnPath: true, Resolution: "shadowed", Level: "removable"}, {ID: "new", RealPath: "/opt/homebrew/Cellar/python@3.13/3.13/bin/python3", Channel: "brew-formula", OnPath: true, Resolution: "active"}}}, {Name: "2to3-3.10", Copies: []model.Copy{{ID: "helper", RealPath: "/opt/homebrew/Cellar/python@3.10/3.10/bin/2to3-3.10", Channel: "brew-formula", OnPath: true, Resolution: "active"}}}}}
	buildInstallUnits(&r, nil)
	if actions := rules.PlanFor(r, "python3"); len(actions) != 1 || actions[0].Action != "review" || actions[0].Command != "" {
		t.Fatal(actions)
	}
	if len(r.Units[0].Notes) == 0 {
		t.Fatal("blocked unit lacks explanation")
	}
}

func TestLookalikePathsDoNotCreateManagerUnits(t *testing.T) {
	for _, p := range []string{"/tmp/Cellar/package/1/bin/tool", "/tmp/.nvm/versions/node/v20/bin/node"} {
		k, _, _ := unitIdentity(model.Copy{RealPath: p, Channel: "manual"})
		if k != "manual" {
			t.Fatal("invented manager ownership", k, p)
		}
	}
}
func TestCaskBundleAndEmbeddedHelperShareUnit(t *testing.T) {
	r := model.Report{Tools: []model.Tool{{Name: "main", Copies: []model.Copy{{Channel: "brew-cask", OwnerDetail: "test-cask", RealPath: "/Applications/Test.app/Contents/MacOS/Test"}}}, {Name: "helper", Copies: []model.Copy{{Channel: "app-bundled", RealPath: "/Applications/Test.app/Contents/Resources/helper"}}}}}
	buildInstallUnits(&r, nil)
	if len(r.Units) != 1 || r.Units[0].Kind != "brew-cask" {
		t.Fatal(r.Units)
	}
}

func TestThirdReviewInstallationPlanRegression(t *testing.T) {
	b, e := os.ReadFile("../../testdata/units/third-review.json")
	if e != nil {
		t.Fatal(e)
	}
	var r model.Report
	if e = json.Unmarshal(b, &r); e != nil {
		t.Fatal(e)
	}
	buildInstallUnits(&r, nil)
	actions := rules.Plan(r)
	if len(actions) != 7 {
		t.Fatalf("want two uninstall and five review units, got %+v", actions)
	}
	seen := map[string]bool{}
	uninstall, review := 0, 0
	for _, a := range actions {
		if seen[a.UnitID] {
			t.Fatal("duplicate action for unit", a.UnitID)
		}
		seen[a.UnitID] = true
		if len(a.Copies) == 0 {
			t.Fatal("missing involved copies")
		}
		switch a.Action {
		case "uninstall":
			uninstall++
			if !strings.HasPrefix(a.UnitID, "npm-global:") && a.UnitID != "brew-cask:claude-code" {
				t.Fatal("unexpected uninstall", a)
			}
		case "review":
			review++
			if a.Command != "" {
				t.Fatal("review has executable command", a)
			}
		}
		if strings.Contains(a.UnitID, "pymupdf") || strings.HasSuffix(a.UnitID, "/npm") || strings.HasSuffix(a.UnitID, "/corepack") {
			t.Fatal("unsafe component/alias action", a)
		}
	}
	if uninstall != 2 || review != 5 {
		t.Fatal(actions)
	}
	if targeted := rules.PlanFor(r, "claude"); len(targeted) != 2 {
		t.Fatal(targeted)
	}
}

func TestBuiltinAssociationUsesPhysicalRuntimePrefix(t *testing.T) {
	r := model.Report{Tools: []model.Tool{{Name: "node", Copies: []model.Copy{{Path: "/usr/local/bin/node", RealPath: "/home/.nvm/versions/node/v20.9.0/bin/node", Channel: "nvm-node"}}}, {Name: "npm", Copies: []model.Copy{{Path: "/usr/local/bin/npm", RealPath: "/usr/local/lib/node_modules/npm/bin/npm-cli.js", Channel: "npm-global", OwnerDetail: "npm"}}}}}
	buildInstallUnits(&r, nil)
	if r.Tools[0].Copies[0].UnitID == r.Tools[1].Copies[0].UnitID {
		t.Fatal("PATH alias incorrectly proves runtime ownership")
	}
	if !r.Tools[1].Copies[0].RuntimeComponent || len(rules.Plan(r)) != 0 {
		t.Fatal(r)
	}
}
func TestMASBundleHelpersBelongToMASUnit(t *testing.T) {
	r := model.Report{Tools: []model.Tool{{Name: "helper", Copies: []model.Copy{{RealPath: "/Applications/Store.app/Contents/Resources/helper", Channel: "app-bundled", UpdateBy: "mas"}}}, {Name: "store", Copies: []model.Copy{{RealPath: "/Applications/Store.app/Contents/MacOS/store", Channel: "mas", UpdateBy: "mas"}}}}}
	buildInstallUnits(&r, nil)
	if len(r.Units) != 1 || r.Units[0].Kind != "mas" {
		t.Fatal(r.Units)
	}
}

func TestPkgRuntimeDoesNotOwnUnlistedNpm(t *testing.T) {
	const id = "org.nodejs.node.pkg"
	const listed = "/usr/local/lib/node_modules/npm/bin/npm-cli.js"
	for _, test := range []struct{ path, unit string }{
		{listed, "pkg:" + id},
		{"/usr/local/lib/node_modules/npm/bin/npx-cli.js", "npm-global:/usr/local/lib/node_modules/npm"},
	} {
		r := model.Report{Tools: []model.Tool{
			{Name: "node", Copies: []model.Copy{{RealPath: "/usr/local/bin/node", Channel: "pkg", OwnerDetail: id}}},
			{Name: "npm", Copies: []model.Copy{{RealPath: test.path, Channel: "npm-global", OwnerDetail: "npm"}}},
		}}
		buildInstallUnits(&r, func(receipt, path string) bool { return receipt == id && path == listed })
		if got := r.Tools[1].Copies[0].UnitID; got != test.unit {
			t.Errorf("%s: got %s, want %s", test.path, got, test.unit)
		}
	}
}
