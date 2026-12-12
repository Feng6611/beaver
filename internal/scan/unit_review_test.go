package scan

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/rules"
)

func TestRuntimeReviewAndDoctorShareUnitDecisions(t *testing.T) {
	data, err := os.ReadFile("../../testdata/units/third-review.json")
	if err != nil {
		t.Fatal(err)
	}
	var r model.Report
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	const oldNode = "/home/.nvm/versions/node/v20.9.0"
	const python = "/Library/Frameworks/Python.framework/Versions/3.10"
	const settings = "/home/Library/Application Support/Code/User/settings.json"
	for i := range r.Tools {
		if r.Tools[i].Name == "python3" {
			r.Tools[i].Copies[1].References = []model.Reference{{Kind: "path-reference", Location: settings}}
		}
		if r.Tools[i].Name == "node" {
			r.Tools[i].Copies[1].TakesWithIt = []string{"codex", "npm", "corepack", "pnpm"}
		}
	}
	r.Tools = append(r.Tools,
		model.Tool{Name: "codex", Copies: []model.Copy{{ID: "codex#1", Path: oldNode + "/bin/codex", RealPath: oldNode + "/lib/node_modules/@openai/codex/cli.js", Channel: "npm-global", OwnerDetail: "@openai/codex", Level: "active", Resolution: "active", OnPath: true}}},
		model.Tool{Name: "pip3.10", Copies: []model.Copy{
			{ID: "pip3.10#1", Path: python + "/bin/pip3.10", RealPath: python + "/bin/pip3.10", Channel: "pkg", Resolution: "active", Level: "active", OnPath: true},
			{ID: "pip3.10#2", Path: "/opt/homebrew/Cellar/python@3.10/3.10.16/bin/pip3.10", RealPath: "/opt/homebrew/Cellar/python@3.10/3.10.16/bin/pip3.10", Channel: "brew-formula", OwnerDetail: "python@3.10", Resolution: "not-on-path", Level: "removable"},
		}},
	)
	buildInstallUnits(&r, nil)
	r.Actions = rules.Plan(r)
	want := map[string]bool{
		"python-framework:" + python:                    false,
		"pkg:org.nodejs.node.pkg":                       false,
		"nvm-node:" + oldNode:                           false,
		"nvm-node:/home/.nvm/versions/node/v22.12.0":    false,
		"brew-formula:/opt/homebrew/Cellar/python@3.10": false,
	}
	for _, action := range r.Actions {
		if _, ok := want[action.UnitID]; ok {
			want[action.UnitID] = action.Action == "review" && action.Command == ""
		}
	}
	for id, reviewed := range want {
		if !reviewed {
			t.Errorf("expected review without uninstall for %s", id)
		}
	}
	var out bytes.Buffer
	opts := report.TextOptions{All: true, Home: "/home"}
	if err := report.WriteWithOptions(&out, r, "fix", opts, false); err != nil {
		t.Fatal(err)
	}
	for _, reason := range []string{"referenced by ~/Library/Application Support/Code/User/settings.json", "takes with it: codex, npm, corepack +1", fmt.Sprintf(report.ReasonSoleProvider, "2to3-3.10")} {
		if !strings.Contains(out.String(), reason) {
			t.Errorf("missing %q in plan:\n%s", reason, out.String())
		}
	}
	out.Reset()
	if err := report.WriteWithOptions(&out, r, "doctor", opts, false); err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "pip3.10 ") {
			if !strings.Contains(line, "! 2 review") || strings.Contains(line, "✓") {
				t.Errorf("pip3.10 row disagrees with plan: %s", line)
			}
			return
		}
	}
	t.Errorf("missing pip3.10 row:\n%s", out.String())
}
