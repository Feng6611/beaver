package main

import (
	"bufio"
	"fmt"
	"github.com/Feng6611/beaver/internal/apply"
	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/rules"
	"github.com/Feng6611/beaver/internal/run"
	"github.com/Feng6611/beaver/internal/scan"
	"io"
	"os"
	"regexp"
	"slices"
	"time"
)

var commandName = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.+-]*$`)

func execute(args []string, out, errout io.Writer, cfg scan.Config) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprint(out, report.TODO_GlobalHelp)
		return 0
	}
	if len(args) == 1 && args[0] == "--version" {
		fmt.Fprintf(out, report.TODO_VersionFormat, report.Version)
		return 0
	}
	usage := func() int { fmt.Fprint(errout, report.TODO_GlobalHelp); return 2 }
	if len(args) == 0 {
		return usage()
	}
	cmd := args[0]
	if cmd != "list" && cmd != "why" && cmd != "doctor" && cmd != "fix" {
		return usage()
	}
	all, j, plan, verbose := false, false, false, false
	target, source := "", ""
	for i := 1; i < len(args); i++ {
		a := args[i]
		switch a {
		case "--json":
			j = true
		case "--all":
			if cmd != "list" && cmd != "why" {
				return usage()
			}
			all = true
		case "--verbose":
			if cmd != "doctor" && cmd != "fix" {
				return usage()
			}
			verbose = true
		case "--plan":
			if cmd != "fix" {
				return usage()
			}
			plan = true
		case "--source":
			if cmd != "list" || source != "" || i+1 >= len(args) {
				return usage()
			}
			i++
			source = args[i]
			aliases := map[string]string{"brew": "brew-formula", "cask": "brew-cask", "npm": "npm-global", "nvm": "nvm-node"}
			if mapped := aliases[source]; mapped != "" {
				source = mapped
			}
			if !slices.Contains([]string{"brew-formula", "brew-cask", "npm-global", "nvm-node", "pkg", "mas", "app-bundled", "system", "manual", "unknown", "pip-script"}, source) {
				return usage()
			}
		case "--trace-shell":
			if cmd != "why" {
				return usage()
			}
			cfg.TraceShell = true
		default:
			if !commandName.MatchString(a) || target != "" || (cmd != "why" && cmd != "fix") {
				return usage()
			}
			target = a
		}
	}
	if cmd == "why" && target == "" || cmd == "fix" && !plan {
		return usage()
	}
	cfg.Why = target
	if cmd == "fix" {
		cfg.Why = ""
	}
	if cfg.TraceShell {
		fmt.Fprintln(errout, report.TraceShellWarning)
	}
	// The CLI owns diagnostic routing; injected scan observers cannot redirect
	// BEAVER_PROFILE output into the report stream.
	cfg.Profile = nil
	if os.Getenv("BEAVER_PROFILE") == "1" {
		cfg.Profile = func(stage string, d time.Duration) { report.WriteProfile(errout, stage, d) }
	}
	r := scan.Scan(cfg)
	if cmd == "why" && len(r.Tools) == 0 {
		fmt.Fprintf(errout, report.TODO_WhyNotFound, report.SafeText(target))
	}
	if cmd == "list" {
		r.Findings = nil
		r.PathRestartPending = nil
		if source == "" && !all {
			selected := map[string]bool{}
			for i := range r.Tools {
				t := &r.Tools[i]
				t.Copies = slices.DeleteFunc(t.Copies, func(c model.Copy) bool { return c.Channel == "system" || c.Level == "protected" })
				active := false
				for _, c := range t.Copies {
					selected[c.UnitID] = true
					if c.ID == t.ActiveCopyID {
						active = true
					}
				}
				if !active {
					t.ActiveCopyID = ""
				}
			}
			r.Tools = slices.DeleteFunc(r.Tools, func(t model.Tool) bool { return len(t.Copies) == 0 })
			r.Units = slices.DeleteFunc(r.Units, func(u model.InstallUnit) bool { return !selected[u.ID] })
		}
		if source != "" {
			selected := map[string]bool{}
			r.SourceCounts = map[string]int{}
			for i := range r.Tools {
				t := &r.Tools[i]
				t.Copies = slices.DeleteFunc(t.Copies, func(c model.Copy) bool { return c.Channel != source })
				active := false
				for _, c := range t.Copies {
					selected[c.UnitID] = true
					r.SourceCounts[c.Channel]++
					if c.ID == t.ActiveCopyID {
						active = true
					}
				}
				if !active {
					t.ActiveCopyID = ""
				}
			}
			r.Tools = slices.DeleteFunc(r.Tools, func(t model.Tool) bool { return len(t.Copies) == 0 })
			r.Units = slices.DeleteFunc(r.Units, func(u model.InstallUnit) bool { return !selected[u.ID] })
		}
	}
	renderStart := time.Now()
	if cmd == "fix" {
		r.Actions = previewFix(cfg, r, target)
		if target != "" {
			selected := map[string]bool{}
			for _, tool := range r.Tools {
				if tool.Name == target {
					for _, copy := range tool.Copies {
						selected[copy.UnitID] = true
					}
				}
			}
			units := []model.InstallUnit{}
			for _, unit := range r.Units {
				if selected[unit.ID] {
					units = append(units, unit)
				}
			}
			r.Units = units
		}
	}
	if err := report.WriteWithOptions(out, r, cmd, report.TextOptions{All: all, Verbose: verbose, Home: cfg.Home}, j); err != nil {
		fmt.Fprintf(errout, report.RuntimeError, err)
		return 1
	}
	if cfg.Profile != nil {
		cfg.Profile("plan_render", time.Since(renderStart))
	}
	return exitCode(r, cmd)
}
func exitCode(r model.Report, cmd string) int {
	if r.ScanStatus == "partial" {
		return 11
	}
	if cmd == "why" && len(r.Tools) == 0 {
		return 1
	}
	if cmd == "doctor" && rules.HasIssues(r) {
		return 10
	}
	return 0
}
func main() {
	home, e := os.UserHomeDir()
	if e != nil {
		fmt.Fprintf(os.Stderr, report.RuntimeError, e)
		os.Exit(1)
	}
	engine := apply.New(home)

	cfg := scan.Config{FS: scan.OSFS{}, Runner: run.OS{}, Home: home, Path: os.Getenv("PATH")}
	x := execution{
		in: bufio.NewReader(os.Stdin), out: os.Stdout, err: os.Stderr, engine: engine,
		tty: terminal(os.Stdin) && terminal(os.Stdout), argv: os.Args,
	}
	os.Exit(runCLI(os.Args[1:], cfg, x))
}

func needsMigration(args []string) bool {
	if len(args) == 0 || slices.Contains(args, "--plan") || slices.Contains(args, "--help") || slices.Contains(args, "-h") {
		return false
	}
	switch args[0] {
	case "fix", "remove":
		return true
	case "undo":
		return !slices.Contains(args, "--list")
	case "upgrade":
		return true
	}
	return false
}
