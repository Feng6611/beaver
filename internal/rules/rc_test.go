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
	wantEvidence := fmt.Sprintf(messages.TODO_RCStaticPathEvidence, path, 2)
	if len(got[0].Reasons) != 2 || got[0].Reasons[0] != wantEvidence {
		t.Fatalf("confirmation evidence: %q", got[0].Reasons)
	}
}

func TestRCPlanDisablesEveryInvalidAppend(t *testing.T) {
	const rc = "/fixture/.zshrc"
	body := []byte("export PATH=$PATH:/usr/bin/python\n" +
		"export PATH=\"$PATH:/usr/bin/python\"\n" +
		"export PATH=$PATH:/usr/bin/python\n" +
		"export PATH=\"$PATH:/usr/bin/python\"\n" +
		"export PATH=$PATH:/missing\n" +
		"export PATH=\"$PATH:/valid\"\n" +
		"export PATH=$PATH:/valid\n" +
		"export PATH=$PATH:/valid; echo keep\n" +
		"export PATH=$PATH:/my documents\n")
	locations := func(lines ...int) []string {
		out := []string{}
		for _, line := range lines {
			out = append(out, fmt.Sprintf(messages.StaticPathSource, rc, line))
		}
		return out
	}
	r := model.Report{Findings: []model.Finding{
		{Kind: "path-duplicate", Path: "/usr/bin/python", SourceLocations: locations(1, 2, 3, 4)},
		{Kind: "path-not-a-dir", Path: "/usr/bin/python", SourceLocations: locations(1, 2, 3, 4)},
		{Kind: "path-missing-dir", Path: "/missing", SourceLocations: locations(5)},
		{Kind: "path-duplicate", Path: "/valid", SourceLocations: locations(6, 7, 8)},
		{Kind: "path-missing-dir", Path: "/my documents", SourceLocations: locations(9)},
	}}
	read := func(path string) ([]byte, error) {
		if path == rc {
			return body, nil
		}
		return nil, fs.ErrNotExist
	}
	actions := RCActionList(r, read, "/fixture", "")
	wantLines := []int{1, 2, 3, 4, 5, 7}
	wantReasons := []string{"path-not-a-dir", "path-not-a-dir", "path-not-a-dir", "path-not-a-dir", "path-missing-dir", "path-duplicate"}
	if len(actions) != len(wantLines) {
		t.Fatalf("actions: %+v", actions)
	}
	for i, a := range actions {
		if a.Edit.Line != wantLines[i] || a.Edit.Reason != wantReasons[i] {
			t.Fatalf("action %d: %+v", i, a.Edit)
		}
	}
	if got := actions[len(actions)-1].Edit.Earlier; len(got) != 1 || got[0].Line != 6 || got[0].Path != rc {
		t.Fatalf("first duplicate occurrence: %+v", got)
	}
}
