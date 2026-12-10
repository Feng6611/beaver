package report

import (
	"bytes"
	"encoding/json"
	"github.com/Feng6611/muster/internal/model"
	"strings"
	"testing"
)

func TestRendering(t *testing.T) {
	r := model.Report{Schema: 1, ScanStatus: "partial", Notes: []string{"unsafe\x1b[31m"}, UntrustedText: []string{"third party"}}
	var b bytes.Buffer
	if e := Write(&b, r, "list", false, true); e != nil {
		t.Fatal(e)
	}
	var decoded model.Report
	if e := json.Unmarshal(b.Bytes(), &decoded); e != nil || decoded.Schema != 1 {
		t.Fatal(e)
	}
	b.Reset()
	_ = Write(&b, r, "list", false, false)
	if strings.Contains(b.String(), "\x1b") {
		t.Fatal("terminal injection")
	}
}

func TestReferenceScopeAppearsOnce(t *testing.T) {
	r := model.Report{ReferencesChecked: []string{"/fixture/config"}, ReferencesNotChecked: []string{"crontab"}, Tools: []model.Tool{{Name: "node", Copies: []model.Copy{{Path: "/one/node"}, {Path: "/two/node"}}}}}
	var b bytes.Buffer
	if e := Write(&b, r, "why", true, false); e != nil {
		t.Fatal(e)
	}
	if strings.Count(b.String(), "/fixture/config") != 1 {
		t.Fatal("scope repeated")
	}
	b.Reset()
	if e := Write(&b, r, "why", true, true); e != nil {
		t.Fatal(e)
	}
	if strings.Count(b.String(), `"references_checked"`) != 1 || strings.Count(b.String(), `"references_not_checked"`) != 1 {
		t.Fatal("scope nested in copies")
	}
}

func TestEmptyResolutionDetailsOmitted(t *testing.T) {
	r := model.Report{Tools: []model.Tool{{Name: "node", Copies: []model.Copy{{Path: "/other/node", PathIndex: -1, PathSource: "unknown", Resolution: "not-on-path"}}}}}
	var b bytes.Buffer
	if e := Write(&b, r, "why", true, false); e != nil {
		t.Fatal(e)
	}
	for _, bad := range []string{"(active=)", "PATH[-1]", "same_file_as="} {
		if strings.Contains(b.String(), bad) {
			t.Fatalf("printed %q", bad)
		}
	}
}

func TestBroadViewsMatchAcrossEncodings(t *testing.T) {
	r := model.Report{Tools: []model.Tool{{Name: "single", Copies: []model.Copy{{Path: "/bin/single", RealPath: "/bin/single"}}}, {Name: "alias", Copies: []model.Copy{{Path: "/bin/alias", RealPath: "/real/alias"}, {Path: "/real/alias", RealPath: "/real/alias"}}}, {Name: "multiple", Copies: []model.Copy{{Path: "/one/multiple", RealPath: "/one/multiple"}, {Path: "/two/multiple", RealPath: "/two/multiple"}}}}}
	for _, command := range []string{"doctor", "list"} {
		var b bytes.Buffer
		if e := Write(&b, r, command, false, true); e != nil {
			t.Fatal(e)
		}
		var got model.Report
		if e := json.Unmarshal(b.Bytes(), &got); e != nil {
			t.Fatal(e)
		}
		if len(got.Tools) != 1 || got.Tools[0].Name != "multiple" {
			t.Fatal(got.Tools)
		}
	}
	if got := visibleReport(r, "why", false); len(got.Tools) != 3 {
		t.Fatal("why lost aliases")
	}
	if got := visibleReport(r, "list", true); len(got.Tools) != 3 {
		t.Fatal("list --all lost aliases")
	}
}
