package report

import (
	"bytes"
	"fmt"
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
		if !strings.Contains(out, fmt.Sprintf(CleanLinkGroup, "/Applications/Docker.app", 2)) || !strings.Contains(out, "@scope/pkg") || strings.Count(out, "/missing") != 1 || strings.Contains(out, "trash-path /home") || strings.Contains(out, "/home/test") {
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
		if !strings.Contains(out.String(), fmt.Sprintf(CleanLinkGroup, "/Applications/Docker.app", 2)) || strings.Contains(out.String(), "~/bin/a") != verbose {
			t.Fatal(out.String())
		}
	}
}

func TestFixPlanGroupsLinksAndVerboseExpands(t *testing.T) {
	r := model.Report{Schema: 1, ScanStatus: "complete", Actions: []model.Action{
		{Action: "trash-path", Path: "/home/test/bin/docker", LinkGroup: "/Applications/Docker.app"},
		{Action: "trash-path", Path: "/home/test/bin/docker-compose", LinkGroup: "/Applications/Docker.app"},
		{Action: "trash-path", Path: "/home/test/bin/ollama", LinkGroup: "/Applications/Ollama.app"},
	}}
	for _, verbose := range []bool{false, true} {
		var out bytes.Buffer
		if err := WriteWithOptions(&out, r, "fix", TextOptions{Home: "/home/test", Verbose: verbose}, false); err != nil {
			t.Fatal(err)
		}
		s := out.String()
		if !strings.Contains(s, fmt.Sprintf(CleanLinkGroup, "/Applications/Docker.app", 2)) || !strings.Contains(s, fmt.Sprintf(CleanLinkGroup, "/Applications/Ollama.app", 1)) || strings.Contains(s, "~/bin/docker") != verbose {
			t.Fatal(s)
		}
	}
}

func TestFixPlanNumbersContinueAcrossGroups(t *testing.T) {
	r := model.Report{Schema: 1, ScanStatus: "complete", Actions: []model.Action{
		{Action: "trash-path", Path: "/bin/a", LinkGroup: "/Applications/Docker.app"},
		{Action: "trash-path", Path: "/bin/b", LinkGroup: "/Applications/Ollama.app"},
		{Action: "rc-disable-line", Path: "/home/test/.zshrc", Edit: model.RCEdit{Line: 7}},
		{Action: "uninstall-unit", Command: "brew uninstall --formula example"},
	}}
	for _, verbose := range []bool{false, true} {
		var out bytes.Buffer
		if err := WriteWithOptions(&out, r, "fix", TextOptions{Home: "/home/test", Verbose: verbose}, false); err != nil {
			t.Fatal(err)
		}
		for _, expected := range []string{"1  /Applications/Docker.app", "2  /Applications/Ollama.app", "3  Disable PATH declaration", "4  brew uninstall"} {
			if !strings.Contains(out.String(), expected) {
				t.Fatalf("missing %q: %s", expected, out.String())
			}
		}
	}
}

func TestFixPlanOmitsEmptyGroups(t *testing.T) {
	cases := []struct {
		actions []model.Action
		present string
		absent  []string
	}{
		{nil, "", []string{FixLinks, FixPath, FixUnits}},
		{[]model.Action{{Action: "uninstall-unit", Command: "brew uninstall example"}}, FixUnits, []string{FixLinks, FixPath}},
	}
	for _, tc := range cases {
		var out bytes.Buffer
		if err := Write(&out, model.Report{ScanStatus: "complete", Actions: tc.actions}, "fix", false, false); err != nil {
			t.Fatal(err)
		}
		if tc.present != "" && !strings.Contains(out.String(), tc.present) {
			t.Fatal(out.String())
		}
		for _, v := range tc.absent {
			if strings.Contains(out.String(), v) {
				t.Fatalf("unexpected %s: %s", v, out.String())
			}
		}
	}
}
