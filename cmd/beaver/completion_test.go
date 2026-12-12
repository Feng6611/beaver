package main

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/Feng6611/beaver/internal/report"
)

func TestBashCompletionIsScopedToCommandAndOptionValues(t *testing.T) {
	for _, tc := range []struct {
		command, previous, current string
		want, notWant              []string
	}{
		{"list", "list", "--", []string{"--source", "--all", "--json"}, []string{"--unit", "--trace-shell", "--force"}},
		{"why", "why", "--", []string{"--trace-shell", "--json"}, []string{"--unit", "--source"}},
		{"fix", "fix", "--", []string{"--only", "--plan", "--verbose"}, []string{"--unit", "--refresh"}},
		{"remove", "remove", "--", []string{"--unit", "--force", "--all"}, []string{"--source", "--refresh"}},
		{"upgrade", "upgrade", "--", []string{"--refresh", "--plan"}, []string{"--unit", "--force"}},
		{"undo", "undo", "--", []string{"--list", "--yes"}, []string{"--unit", "--refresh"}},
		{"fix", "--only", "", []string{"links", "path", "units"}, []string{"--plan"}},
		{"list", "--source", "", []string{"system", "brew", "npm"}, []string{"--json"}},
	} {
		t.Run(tc.command+tc.previous, func(t *testing.T) {
			script := report.TODO_CompletionBash + fmt.Sprintf("\nCOMP_WORDS=(beaver %q %q %q); COMP_CWORD=3; _beaver_complete; printf '%%s\\n' \"${COMPREPLY[@]}\"\n", tc.command, tc.previous, tc.current)
			cmd := exec.Command("/bin/bash", "--noprofile", "--norc", "-c", script)
			cmd.Env = []string{"PATH=/nonexistent", "HOME=/fixture"}
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%s: %v", output, err)
			}
			fields := strings.Fields(string(output))
			for _, want := range tc.want {
				if !containsWord(fields, want) {
					t.Errorf("missing %s in %q", want, output)
				}
			}
			for _, bad := range tc.notWant {
				if containsWord(fields, bad) {
					t.Errorf("unexpected %s in %q", bad, output)
				}
			}
		})
	}
}
func containsWord(words []string, word string) bool {
	for _, w := range words {
		if w == word {
			return true
		}
	}
	return false
}
func TestZshAndFishCompletionScopeAndNoScan(t *testing.T) {
	for _, shell := range []struct{ name, script string }{{"zsh", report.TODO_CompletionZsh}, {"fish", report.TODO_CompletionFish}} {
		if strings.Contains(shell.script, "beaver list") || strings.Contains(shell.script, "--json |") {
			t.Fatalf("%s completion scans", shell.name)
		}
		for _, command := range []string{"list", "why", "fix", "remove", "upgrade", "undo"} {
			if !strings.Contains(shell.script, command) {
				t.Errorf("%s missing %s", shell.name, command)
			}
		}
	}
	cmd := exec.Command("/bin/zsh", "-n")
	cmd.Stdin = strings.NewReader(report.TODO_CompletionZsh)
	cmd.Env = []string{"HOME=/fixture", "PATH=/nonexistent"}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("zsh syntax: %s %v", out, err)
	}
	for _, entry := range []string{"__fish_seen_subcommand_from list' -l source", "__fish_seen_subcommand_from why' -l help -l all -l trace-shell", "__fish_seen_subcommand_from remove' -l unit"} {
		if !strings.Contains(report.TODO_CompletionFish, entry) {
			t.Errorf("missing fish context %q", entry)
		}
	}
}

func TestZshCompletionIsScopedToCommand(t *testing.T) {
	for _, tc := range []struct {
		command       string
		want, notWant string
	}{{"list", "--source", "--unit"}, {"why", "--trace-shell", "--refresh"}, {"remove", "--unit", "--source"}, {"upgrade", "--refresh", "--unit"}, {"undo", "--list", "--force"}} {
		script := "compdef() { :; }; compadd() { shift; print -l -- \"$@\"; }\n" + report.TODO_CompletionZsh + fmt.Sprintf("\nwords=(beaver %s --); CURRENT=3; _beaver\n", tc.command)
		cmd := exec.Command("/bin/zsh", "-f", "-c", script)
		cmd.Env = []string{"PATH=/nonexistent", "HOME=/fixture"}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %s %v", tc.command, out, err)
		}
		words := strings.Fields(string(out))
		if !containsWord(words, tc.want) || containsWord(words, tc.notWant) {
			t.Fatalf("%s: %s", tc.command, out)
		}
	}
}
