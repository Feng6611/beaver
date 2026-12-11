package report

import (
	"github.com/Feng6611/muster/internal/model"
	"testing"
)

func TestWhyImpactTextKeepsEvidence(t *testing.T) {
	p := textRenderer{TextOptions: TextOptions{Home: "/fixture"}}
	in := []string{"/fixture/Library/Python/3.10/lib/python/site-packages: 211 entries (not unit count)"}
	got := p.textImpacts(in)
	if got[0] != "211 "+TODO_PipPackages+" (~/Library/Python/3.10)" {
		t.Fatal(got)
	}
	if in[0] != "/fixture/Library/Python/3.10/lib/python/site-packages: 211 entries (not unit count)" {
		t.Fatal(in)
	}
}
func whySummaryFixture() model.Report {
	r := textFixture()
	r.Tools = r.Tools[:1]
	r.Tools[0].Name = "python3"
	c := &r.Tools[0].Copies[1]
	c.TakesWithIt = []string{"/fixture/Library/Python/3.10/lib/python/site-packages: 211 entries (not unit count)"}
	c.References = []model.Reference{{Kind: "brew-dependent", Location: "fontforge"}, {Kind: "brew-dependent", Location: "ghostscript"}, {Kind: "brew-dependent", Location: "imagemagick"}, {Kind: "brew-dependent", Location: "other"}}
	c.PathSource = "/etc/paths:2 (static declaration; runtime origin unverified)"
	return r
}
