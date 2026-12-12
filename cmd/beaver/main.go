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
		fmt.Fprint(out, report.UsagePhaseTwo)
		return 0
	}
	if len(args) == 1 && args[0] == "--version" {
		fmt.Fprintln(out, report.Version)
		return 0
	}
	usage := func() int { fmt.Fprint(errout, report.UsagePhaseTwo); return 2 }
	if len(args) == 0 {
		return usage()
	}
	cmd := args[0]
	if cmd != "list" && cmd != "why" && cmd != "doctor" && cmd != "fix" {
		return usage()
	}
	all, j, plan, verbose := false, false, false, false
	target := ""
	for _, a := range args[1:] {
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
	// MUSTER_PROFILE output into the report stream.
	cfg.Profile = nil
	if os.Getenv("MUSTER_PROFILE") == "1" {
		cfg.Profile = func(stage string, d time.Duration) { report.WriteProfile(errout, stage, d) }
	}
	r := scan.Scan(cfg)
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
	if cmd == "why" {
		for _, tool := range r.Tools {
			if model.ProviderCount(tool) > 1 {
				return 10
			}
		}
	}
	if (cmd == "why" || cmd == "doctor") && rules.HasIssues(r) {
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
	if needsMigration(os.Args[1:]) {
		if err := engine.MigrateState(); err != nil {
			fmt.Fprintf(os.Stderr, report.RuntimeError, err)
			os.Exit(1)
		}
	}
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
	case "fix", "remove", "update", "clean", "undo":
		return true
	case "upgrade":
		return slices.Contains(args, "--apply")
	}
	return false
}
