package main

import (
	"bufio"
	"bytes"
	"fmt"
	"github.com/Feng6611/beaver/internal/report"
	"io"
	"strings"
	"testing"

	"github.com/Feng6611/beaver/internal/model"
)

func TestConfirmation(t *testing.T) {
	for _, tc := range []struct {
		name, risk, input                         string
		tty, yes, decision, force, explicit, want bool
	}{
		{name: "non tty low", risk: "low", yes: true, want: true},
		{name: "non tty medium", risk: "medium", yes: true},
		{name: "non tty without yes", risk: "low"},
		{name: "enter declines", risk: "low", tty: true, input: "\n"},
		{name: "force requires name", risk: "medium", tty: true, decision: true, force: true, explicit: true, input: "y\nwrong\n"},
		{name: "force requires explicit selection", risk: "medium", tty: true, decision: true, force: true, input: "y\nunit\n"},
		{name: "force requires complete confirmation", risk: "medium", tty: true, decision: true, force: true, explicit: true, input: "y\nunit"},
		{name: "force with confirmation", risk: "medium", tty: true, decision: true, force: true, explicit: true, yes: true, input: "y\nunit\n", want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			x := execution{out: &out, err: io.Discard, in: bufio.NewReader(strings.NewReader(tc.input)), tty: tc.tty, yes: tc.yes, force: tc.force, explicit: map[string]bool{"unit": tc.explicit}}
			a := model.Action{UnitID: "unit", Argv: []string{"/opt/homebrew/bin/brew", "upgrade", "--formula", "example"}, Risk: tc.risk, Decision: tc.decision}
			got, err := x.confirm([]model.Action{a})
			if got != tc.want || got && err != nil || !strings.Contains(out.String(), "/opt/homebrew/bin/brew upgrade --formula example") {
				t.Fatalf("confirm = %t, %v, %q", got, err, out.String())
			}
		})
	}
}

func TestConfirmationRequiresVisiblePlan(t *testing.T) {
	x := execution{out: brokenWriter{}, yes: true}
	got, err := x.confirm([]model.Action{{Risk: "low", Action: "uninstall-unit"}})
	if got || err == nil {
		t.Fatalf("confirmation: %t, %v", got, err)
	}
}

func TestFixLinkGroupsConfirmIndependently(t *testing.T) {
	actions := []model.Action{{Action: "trash-path", Path: "/home/bin/a", LinkGroup: "/Applications/Docker.app", Risk: "low"}, {Action: "trash-path", Path: "/home/bin/b", LinkGroup: "/Applications/Docker.app", Risk: "low"}, {Action: "trash-path", Path: "/home/bin/c", LinkGroup: "/Applications/Ollama.app", Risk: "low"}}
	groups := groupFixLinks(actions)
	if len(groups) != 2 || len(groups[0]) != 2 || len(groups[1]) != 1 {
		t.Fatal(groups)
	}
	var out bytes.Buffer
	x := execution{out: &out, err: io.Discard, in: bufio.NewReader(strings.NewReader("n\ny\n")), tty: true}
	first, err := x.confirm(groups[0])
	if err != nil || first {
		t.Fatalf("first=%v err=%v", first, err)
	}
	second, err := x.confirm(groups[1])
	if err != nil || !second {
		t.Fatalf("second=%v err=%v", second, err)
	}
	if !strings.Contains(out.String(), fmt.Sprintf(report.CleanLinkGroup, "Docker.app", 2)) || !strings.Contains(out.String(), fmt.Sprintf(report.CleanLinkGroup, "Ollama.app", 1)) || strings.Contains(out.String(), "/home/bin/a") {
		t.Fatal(out.String())
	}
}
