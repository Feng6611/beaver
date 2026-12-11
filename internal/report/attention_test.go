package report

import (
	"fmt"
	"github.com/Feng6611/muster/internal/model"
	"testing"
)

func TestAttentionUnitSets(t *testing.T) {
	r := model.Report{UnitAssessments: map[string]model.UnitAssessment{
		"b":   {InPlan: true, Action: &model.Action{Command: "uninstall"}},
		"s":   {InPlan: true, Protected: true, KeptReason: UnitProtected},
		"dep": {InPlan: true, Protected: true, KeptReason: TODO_Dependency},
	}}
	for _, name := range []string{"corepack", "node", "npm", "npx"} {
		r.Tools = append(r.Tools, model.Tool{Name: name, Copies: []model.Copy{{UnitID: "a", Level: "active"}, {UnitID: "b", Level: "removable"}}})
	}
	r.Tools = append(r.Tools, model.Tool{Name: "git", Copies: []model.Copy{{UnitID: "s", Level: "protected"}, {UnitID: "dep", Channel: "brew-formula", Level: "review", ChannelEvidence: "INSTALL_RECEIPT.json installed_on_request=false"}}})
	r.Units = []model.InstallUnit{{ID: "dep", Kind: "brew-formula"}}
	got, hidden := attentionTools(r, false)
	if len(got) != 1 || got[0].Name != "node +3" || hidden != 1 {
		t.Fatalf("%+v hidden=%d", got, hidden)
	}
	got, _ = attentionTools(r, true)
	if len(got) != 5 {
		t.Fatal(got)
	}
}

func attentionFixture() model.Report {
	r := model.Report{ScanStatus: "complete", UnitAssessments: map[string]model.UnitAssessment{"extra": {InPlan: true}}}
	for group, names := range [][]string{
		{"corepack", "node", "npm", "npx"},
		{"idle3", "pip3", "pydoc3", "python3", "python3-config"},
		{"2to3-3.10", "idle3.10", "pydoc3.10", "python3.10", "python3.10-config"},
		{"claude"},
		{"git", "git-receive-pack", "git-upload-pack"},
		{"clang", "lldb", "m4", "tar", "bsdtar", "cpio", "sqlite3", "dsymutil", "clangd"},
	} {
		for _, name := range names {
			id := fmt.Sprintf("g%d", group)
			c := []model.Copy{{UnitID: id + "-active", Channel: "system", Level: "protected", Resolution: "active"}, {UnitID: id, Channel: "nvm-node", Level: "removable"}}
			r.UnitAssessments[id+"-active"] = model.UnitAssessment{InPlan: true, Protected: true, KeptReason: UnitProtected}
			r.UnitAssessments[id] = model.UnitAssessment{InPlan: true, Action: &model.Action{Command: "uninstall"}}
			if group == 2 {
				r.UnitAssessments[id] = model.UnitAssessment{InPlan: true}
				c[1].Channel = "pkg"
				c[1].Level = "review"
			}
			if group == 4 {
				r.UnitAssessments[id] = model.UnitAssessment{InPlan: true, Protected: true, KeptReason: UnitProtected}
				c[1].Level = "protected"
			}
			if group == 5 {
				r.UnitAssessments[id] = model.UnitAssessment{InPlan: true, Protected: true, KeptReason: TODO_Dependency}
				c[1].Channel = "brew-formula"
				c[1].Level = "review"
				c[1].ChannelEvidence = "INSTALL_RECEIPT.json installed_on_request=false"
			}
			if group == 0 {
				c = append(c, model.Copy{UnitID: "extra", Level: "review"})
			}
			r.Tools = append(r.Tools, model.Tool{Name: name, Copies: c})
		}
		if group == 5 {
			r.Units = append(r.Units, model.InstallUnit{ID: fmt.Sprintf("g%d", group), Kind: "brew-formula"})
		}
	}
	return r
}
