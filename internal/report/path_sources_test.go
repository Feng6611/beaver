package report

import (
	"github.com/Feng6611/muster/internal/model"
	"strings"
	"testing"
)

func TestPathColumnAndStaticFootnote(t *testing.T) {
	p := textRenderer{TextOptions: TextOptions{Home: "/fixture"}, width: 110}
	path := "/fixture/a-very-long-directory-name/another-long-directory-name/yet-another-directory/missing"
	source := "/fixture/Library/Application Support/very-long-config-file:10 (static declaration; runtime origin unverified)"
	p.doctor(model.Report{ScanStatus: "complete", Findings: []model.Finding{{Kind: "path-missing-dir", Path: path, Source: source}, {Kind: "path-duplicate", Path: path, Source: source}}})
	got := p.String()
	if !strings.Contains(got, middle(p.home(path), 40)) || strings.Count(got, TODO_StaticPathFootnote) != 1 || strings.Contains(got, "(static declaration;") {
		t.Fatal(got)
	}
}
