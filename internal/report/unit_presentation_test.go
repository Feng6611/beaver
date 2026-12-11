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

func planReviewFixture() model.Report {
	r := model.Report{ScanStatus: "complete"}
	for _, tc := range []struct {
		id, kind string
		c        model.Copy
	}{
		{"framework", "python-framework", model.Copy{Path: "/Library/Frameworks/Python.framework/Versions/3.10/bin/python3.10", Level: "in-use", References: []model.Reference{{Location: "/fixture/Library/Application Support/Code/User/settings.json"}}, TakesWithIt: []string{"a", "b", "c", "d"}}},
		{"dependency", "brew-formula", model.Copy{Path: "/opt/homebrew/Cellar/llvm/1/bin/clang", Level: "review", ChannelEvidence: "INSTALL_RECEIPT.json installed_on_request=false"}},
		{"reverse", "brew-formula", model.Copy{Path: "/opt/homebrew/Cellar/sqlite/1/bin/sqlite3", Level: "in-use", References: []model.Reference{{Kind: "brew-dependent", Location: "fontforge"}}}},
		{"pip", "pip-script", model.Copy{Path: "/fixture/Library/Python/3.10/bin/pymupdf", Level: "untouched"}},
	} {
		tc.c.UnitID = tc.id
		tc.c.Channel = tc.kind
		name := tc.id
		copies := []model.Copy{tc.c}
		if tc.id != "framework" {
			copies = append(copies, model.Copy{UnitID: tc.id + "-active", Channel: "system", Level: "protected", Resolution: "active"})
		}
		r.Tools = append(r.Tools, model.Tool{Name: name, Copies: copies})
		r.Units = append(r.Units, model.InstallUnit{ID: tc.id, Kind: tc.kind, Root: tc.c.Path, Notes: []string{UnitUsed}})
	}
	return r
}
