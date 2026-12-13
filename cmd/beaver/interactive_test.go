package main

import (
	"bufio"
	"bytes"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Feng6611/beaver/internal/apply"
	"github.com/Feng6611/beaver/internal/scan"
	"github.com/Feng6611/beaver/internal/tui"
)

type countingReader struct{ count int }

func (r *countingReader) Read([]byte) (int, error) { r.count++; return 0, io.EOF }
func TestInteractiveRouting(t *testing.T) {
	t.Setenv("TERM", "xterm")
	for _, tc := range []struct {
		name        string
		args        []string
		tty, launch bool
		term        string
		code        int
	}{
		{"home", nil, true, true, "", 0}, {"list", []string{"list"}, true, true, "", 0}, {"why", []string{"why", "git"}, true, true, "", 0}, {"fix", []string{"fix"}, true, true, "", 0}, {"invalid", []string{"fix", "--bad"}, true, false, "", 2}, {"non tty", []string{"fix"}, false, false, "", 2}, {"non tty remove", []string{"remove", "foo"}, false, false, "", 2}, {"dumb", []string{"fix"}, true, false, "dumb", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.term != "" {
				t.Setenv("TERM", tc.term)
			}
			in := &countingReader{}
			var out, errout bytes.Buffer
			home, resolveErr := filepath.EvalSymlinks(t.TempDir())
			if resolveErr != nil {
				t.Fatal(resolveErr)
			}
			cfg := scan.Config{Home: home, FS: scan.OSFS{}, Path: ""}
			calls := 0
			x := execution{tty: tc.tty, in: bufio.NewReader(in), out: &out, err: &errout, engine: apply.New(home), tuiLauncher: func(a *tui.App, alt bool) (*tui.App, error) {
				calls++
				if alt != (len(tc.args) == 0 || tc.args[0] == "list" || tc.args[0] == "why") {
					t.Fatal("alt screen mismatch")
				}
				return a, nil
			}}
			if tc.name == "dumb" {
				handled, _ := x.interactive(tc.args, cfg)
				if handled {
					t.Fatal("dumb terminal routed")
				}
				return
			}
			code := runCLI(tc.args, cfg, x)
			if code != tc.code || (calls > 0) != tc.launch {
				t.Fatalf("code %d calls %d stderr %s", code, calls, errout.String())
			}
			if !tc.tty && in.count != 0 {
				t.Fatal("read stdin")
			}
		})
	}
}
func TestLegacyBypass(t *testing.T) {
	t.Setenv("TERM", "xterm")
	x := execution{tty: true, in: bufio.NewReader(strings.NewReader("")), out: io.Discard, err: io.Discard}
	for _, args := range [][]string{{"doctor"}, {"list", "--json"}, {"fix", "--plan"}, {"fix", "--yes"}, {"undo", "--list"}, {"completion", "zsh"}, {"--verbose"}, {"-h"}} {
		if handled, _ := x.interactive(args, scan.Config{}); handled {
			t.Fatalf("routed %v", args)
		}
	}
	t.Setenv("NO_COLOR", "1")
	called := false
	x.tuiLauncher = func(a *tui.App, _ bool) (*tui.App, error) { called = true; return a, nil }
	if handled, _ := x.interactive(nil, scan.Config{}); !handled || !called {
		t.Fatal("no-color route")
	}
}
