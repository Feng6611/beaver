package rules

import (
	"fmt"
	"io/fs"
	"testing"

	"github.com/Feng6611/muster/internal/model"
	messages "github.com/Feng6611/muster/internal/report"
)

func TestRCPlanRetainsFirstDuplicateAndRefusesComplexLine(t *testing.T) {
	const path = "/fixture/.zshrc"
	body := []byte("export PATH=\"$PATH:${HOME}/bin\"\nexport PATH=\"$PATH:${HOME}/bin\"\nexport PATH=\"$PATH:/bad\"; do_other_work\n")
	read := func(name string) ([]byte, error) {
		if name != path {
			return nil, fs.ErrNotExist
		}
		return body, nil
	}
	r := model.Report{Findings: []model.Finding{
		{Kind: "path-duplicate", Path: "/fixture/bin", SourceLocations: []string{fmt.Sprintf(messages.StaticPathSource, path, 1), fmt.Sprintf(messages.StaticPathSource, path, 2)}},
		{Kind: "path-missing-dir", Path: "/bad", SourceLocations: []string{fmt.Sprintf(messages.StaticPathSource, path, 3)}},
	}}
	got := RCActionList(r, read, "/fixture", "")
	if len(got) != 1 || got[0].Edit.Line != 2 || got[0].Edit.Directory != "/fixture/bin" || !got[0].RequiresTTY {
		t.Fatalf("%+v", got)
	}
}
