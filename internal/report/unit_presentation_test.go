package report

import (
	"github.com/Feng6611/muster/internal/model"
	"strings"
	"testing"
)

func TestPlanGroupingBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, kind string
		c          model.Copy
		kept       bool
	}{
		{"receipt dependency", "brew-formula", model.Copy{ChannelEvidence: "INSTALL_RECEIPT.json installed_on_request=false"}, true},
		{"reverse dependency", "brew-formula", model.Copy{References: []model.Reference{{Kind: "brew-dependent", Location: "fontforge"}}}, true},
		{"referenced framework", "python-framework", model.Copy{Level: "in-use", References: []model.Reference{{Location: "/fixture/Code/settings.json"}}, TakesWithIt: []string{"a", "b"}}, false},
		{"active framework", "python-framework", model.Copy{Resolution: "active"}, true},
		{"pip script", "pip-script", model.Copy{}, true},
		{"unique provider", "manual", model.Copy{OnPath: true}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := model.InstallUnit{ID: "u", Kind: tc.kind, Root: "/runtime"}
			tc.c.UnitID = "u"
			r := model.Report{Units: []model.InstallUnit{u}, Tools: []model.Tool{{Copies: []model.Copy{tc.c}}}}
			if got := keptUnit(r, u); got != tc.kept {
				t.Fatalf("kept %v", got)
			}
			if tc.name == "referenced framework" {
				p := textRenderer{TextOptions: TextOptions{Home: "/fixture"}}
				got := p.decisionReason(r, model.Action{UnitID: "u", TakesWithIt: []string{"a"}})
				if !strings.Contains(got, "~/Code/settings.json") || strings.Contains(got, ";") || strings.Contains(got, ReasonTakesWithIt) {
					t.Fatal(got)
				}
			}
		})
	}
}
