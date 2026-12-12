package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/Feng6611/beaver/internal/model"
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
	if strings.Count(b.String(), NotCheckedLine) != 1 {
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
	r := model.Report{Tools: []model.Tool{{Name: "single", Copies: []model.Copy{{UnitID: "single", Path: "/bin/single", RealPath: "/bin/single"}}}, {Name: "alias", Copies: []model.Copy{{UnitID: "alias", Path: "/bin/alias", RealPath: "/real/alias"}, {UnitID: "alias", Path: "/real/alias", RealPath: "/real/alias"}}}, {Name: "multiple", Copies: []model.Copy{{UnitID: "multiple-one", Path: "/one/multiple", RealPath: "/one/multiple"}, {UnitID: "multiple-two", Path: "/two/multiple", RealPath: "/two/multiple"}}}}}
	for _, command := range []string{"doctor", "list"} {
		var b bytes.Buffer
		if e := Write(&b, r, command, false, true); e != nil {
			t.Fatal(e)
		}
		var got model.Report
		if e := json.Unmarshal(b.Bytes(), &got); e != nil {
			t.Fatal(e)
		}
		if command == "doctor" && (len(got.Tools) != 1 || got.Tools[0].Name != "multiple") || command == "list" && len(got.Tools) != 3 {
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

func TestPlanDoesNotEmitToolInventory(t *testing.T) {
	r := model.Report{Schema: 1, ScanStatus: "complete", Actions: []model.Action{{UnitID: "nvm:old", Copies: []model.UnitCopy{{ID: "node#2", Path: "/old/bin/node"}}, CopyID: "node#2", Path: "/old/bin/node", Action: "uninstall-unit", Command: "remove /old/bin/node", Risk: "low"}}}
	for i := 0; i < 1957; i++ {
		r.Tools = append(r.Tools, model.Tool{Name: fmt.Sprintf("unrelated%d", i), Copies: []model.Copy{{Path: "/inventory/" + strings.Repeat("x", 1024)}}})
	}
	for _, jsonOutput := range []bool{false, true} {
		var b bytes.Buffer
		if e := Write(&b, r, "fix", false, jsonOutput); e != nil {
			t.Fatal(e)
		}
		if b.Len() >= 100000 || strings.Contains(b.String(), "unrelated") || strings.Contains(b.String(), `"tools"`) {
			t.Fatal("plan leaked inventory")
		}
		if !strings.Contains(b.String(), "/old/bin/node") || (jsonOutput && !strings.Contains(b.String(), "node#2")) {
			t.Fatal("missing target summary")
		}
	}
}

func TestBroadReportOnlyIncludesRelevantUnits(t *testing.T) {
	r := model.Report{Units: []model.InstallUnit{{ID: "one"}, {ID: "two"}, {ID: "unrelated"}}, Tools: []model.Tool{{Name: "node", Copies: []model.Copy{{UnitID: "one"}, {UnitID: "two"}}}}}
	got := visibleReport(r, "doctor", false)
	if len(got.Units) != 2 || got.Tools[0].UnitCount != 2 {
		t.Fatal(got)
	}
}

func TestWhyOutputFollowsPATHOrder(t *testing.T) {
	r := model.Report{Tools: []model.Tool{{Name: "tool", Copies: []model.Copy{
		{Path: "/z/tool", OnPath: true, PathIndex: 0, Resolution: "active"},
		{Path: "/y/tool", OnPath: true, PathIndex: 1, Resolution: "shadowed"},
		{Path: "/a/tool", OnPath: true, PathIndex: 2, Resolution: "shadowed"},
	}}}}
	var out bytes.Buffer
	if err := Write(&out, r, "why", true, false); err != nil {
		t.Fatal(err)
	}
	if !(strings.Index(out.String(), "/z/tool") < strings.Index(out.String(), "/y/tool") && strings.Index(out.String(), "/y/tool") < strings.Index(out.String(), "/a/tool")) {
		t.Fatal(out.String())
	}
}
