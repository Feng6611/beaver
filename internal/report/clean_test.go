package report

import (
	"bytes"
	"github.com/Feng6611/beaver/internal/model"
	"strings"
	"testing"
)

func TestCleanPlanGroupingAndVerbose(t *testing.T) {
	r := model.Report{Schema: 1, ScanStatus: "complete", Actions: []model.Action{{Action: "trash-path", Command: "trash-path /home/test/bin/a"}}, Findings: []model.Finding{
		{Kind: "path-broken-link", Path: "/home/test/bin/a", Source: "/Applications/Docker.app/Contents/a"},
		{Kind: "path-broken-link", Path: "/home/test/bin/b", Source: "/Applications/Docker.app/Contents/b"},
		{Kind: "path-broken-npm", Path: "/home/test/bin/c", Owner: "@scope/pkg", ManagerPrefix: "/home/test/node"},
		{Kind: "path-missing-dir", Path: "/missing", Source: "unknown"}, {Kind: "path-missing-dir", Path: "/missing", Source: "unknown"},
		{Kind: "path-missing-dir", Path: "/system", Source: "/etc/paths:1"},
	}}
	for _, verbose := range []bool{false, true} {
		var b bytes.Buffer
		if err := WriteWithOptions(&b, r, "clean", TextOptions{Home: "/home/test", Verbose: verbose}, false); err != nil {
			t.Fatal(err)
		}
		out := b.String()
		if !strings.Contains(out, "/Applications/Docker.app  2 links") || !strings.Contains(out, "@scope/pkg") || strings.Count(out, "/missing") != 1 || strings.Contains(out, "trash-path /home") || strings.Contains(out, "/home/test") {
			t.Fatal(out)
		}
		if strings.Contains(out, "~/bin/a") != verbose || strings.Contains(out, "/system  /etc/paths:1") != verbose {
			t.Fatal(out)
		}
	}
}

func TestOverviewGroupsBrokenLinksByApplication(t *testing.T) {
	r := model.Report{Schema: 1, ScanStatus: "complete", Findings: []model.Finding{
		{Kind: "path-broken-link", Path: "/home/test/bin/a", Source: "/Applications/Docker.app/Contents/a"},
		{Kind: "path-broken-link", Path: "/home/test/bin/b", Source: "/Applications/Docker.app/Contents/b"},
	}}
	for _, verbose := range []bool{false, true} {
		var out bytes.Buffer
		if err := WriteWithOptions(&out, r, "doctor", TextOptions{Home: "/home/test", Verbose: verbose}, false); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "/Applications/Docker.app  2 links") || strings.Contains(out.String(), "~/bin/a") != verbose {
			t.Fatal(out.String())
		}
	}
}
