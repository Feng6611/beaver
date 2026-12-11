package report

import (
	"github.com/Feng6611/muster/internal/model"
	"testing"
)

func TestDecisionReasonPrefersReference(t *testing.T) {
	r := model.Report{UnitAssessments: map[string]model.UnitAssessment{
		"u": {ReferenceLocation: "/fixture/Code/settings.json", SoleComponents: []string{"pip"}},
	}}
	p := textRenderer{TextOptions: TextOptions{Home: "/fixture"}}
	got := p.decisionReason(r, model.Action{UnitID: "u", TakesWithIt: []string{"package"}})
	if got != ReasonReferenced+" ~/Code/settings.json" {
		t.Fatal(got)
	}
}

func planReviewFixture() model.Report {
	r := model.Report{ScanStatus: "complete", UnitAssessments: map[string]model.UnitAssessment{
		"framework":  {InPlan: true, ReferenceLocation: "/fixture/Library/Application Support/Code/User/settings.json"},
		"dependency": {InPlan: true, Protected: true, KeptReason: TODO_Dependency},
		"reverse":    {InPlan: true, Protected: true, KeptReason: TODO_Dependency},
		"pip":        {InPlan: true, KeptReason: UnitPipScript},
	}}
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
		if tc.id == "framework" {
			name = "python3.10"
		}
		copies := []model.Copy{tc.c}
		if tc.id != "framework" {
			copies = append(copies, model.Copy{UnitID: tc.id + "-active", Channel: "system", Level: "protected", Resolution: "active"})
		}
		r.Tools = append(r.Tools, model.Tool{Name: name, Copies: copies})
		r.Units = append(r.Units, model.InstallUnit{ID: tc.id, Kind: tc.kind, Root: tc.c.Path, Notes: []string{UnitUsed}})
	}
	return r
}
