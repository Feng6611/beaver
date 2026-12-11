package report

import (
	"github.com/Feng6611/muster/internal/model"
	"testing"
)

func TestAttentionUnitSets(t *testing.T) {
	r := model.Report{}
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
