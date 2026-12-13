package main

import (
	"fmt"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"

	"github.com/Feng6611/beaver/internal/scan"
	"github.com/Feng6611/beaver/internal/tui"
	"github.com/Feng6611/beaver/internal/workflow"
	tea "github.com/charmbracelet/bubbletea"
)

type tuiLauncher func(*tui.App, bool) (*tui.App, error)

func launchTUI(app *tui.App, alt bool) (*tui.App, error) {
	opts := []tea.ProgramOption{tea.WithInput(os.Stdin), tea.WithOutput(os.Stdout), tea.WithoutSignalHandler()}
	if alt {
		opts = append(opts, tea.WithAltScreen())
	}
	program := tea.NewProgram(app, opts...)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	done := make(chan struct{})
	defer func() { signal.Stop(signals); close(done) }()
	go func() {
		for {
			select {
			case <-signals:
				program.Send(tea.KeyMsg{Type: tea.KeyCtrlC})
			case <-done:
				return
			}
		}
	}()
	result, err := program.Run()
	if err != nil {
		return app, err
	}
	return result.(*tui.App), nil
}
func (x execution) interactive(args []string, cfg scan.Config) (bool, int) {
	if !x.tty || os.Getenv("TERM") == "dumb" {
		return false, 0
	}
	for _, v := range args {
		if slices.Contains([]string{"--json", "--plan", "--yes", "--help", "-h", "--version"}, v) {
			return false, 0
		}
	}
	if len(args) > 0 && (args[0] == "doctor" || args[0] == "completion" || args[0] == "--verbose" || args[0] == "--json") {
		return false, 0
	}
	if len(args) > 0 && args[0] == "undo" && slices.Contains(args, "--list") {
		return false, 0
	}
	route, request, force, ok, known := parseInteractive(args)
	if !known {
		return false, 0
	}
	if !ok {
		return true, x.usage()
	}
	app := tui.NewApp(workflow.Service{Config: cfg, Engine: x.engine, Argv: x.argv}, tui.NewTheme(nil, os.Getenv("NO_COLOR") != ""), route, request, force)
	launcher := x.tuiLauncher
	if launcher == nil {
		launcher = launchTUI
	}
	result, err := launcher(app, route == tui.RouteHome || route == tui.RouteList || route == tui.RouteWhy)
	if err != nil {
		return true, x.fail(err)
	}
	if result.WantStaticOverview {
		return true, runCLI([]string{"doctor"}, cfg, x)
	}
	if result.Transcript != "" {
		fmt.Fprintln(x.out, result.Transcript)
	}
	return true, result.ExitCode
}
func parseInteractive(args []string) (tui.Route, workflow.Request, bool, bool, bool) {
	var req workflow.Request
	force := false
	if len(args) == 0 {
		return tui.RouteHome, req, false, true, true
	}
	routes := map[string]tui.Route{"list": tui.RouteList, "why": tui.RouteWhy, "fix": tui.RouteFix, "remove": tui.RouteRemove, "upgrade": tui.RouteUpgrade, "undo": tui.RouteUndo}
	route, known := routes[args[0]]
	if !known {
		return 0, req, false, false, false
	}
	seen := map[string]bool{}
	target := ""
	for i := 1; i < len(args); i++ {
		v := args[i]
		if strings.HasPrefix(v, "-") {
			if seen[v] {
				return route, req, false, false, true
			}
			seen[v] = true
			switch v {
			case "--all":
				if route == tui.RouteList {
					req.List.All = true
				} else if route == tui.RouteWhy {
					req.Why.All = true
				} else if route == tui.RouteRemove {
					req.Remove.All = true
				} else {
					return route, req, false, false, true
				}
			case "--force":
				if route != tui.RouteRemove {
					return route, req, false, false, true
				}
				force = true
				req.Remove.Force = true
			case "--trace-shell":
				if route != tui.RouteWhy {
					return route, req, false, false, true
				}
				req.Why.TraceShell = true
			case "--verbose":
				if route != tui.RouteFix {
					return route, req, false, false, true
				}
			case "--source":
				if route != tui.RouteList || i+1 >= len(args) {
					return route, req, false, false, true
				}
				i++
				req.List.Source = args[i]
				if !slices.Contains([]string{"brew", "cask", "npm", "nvm", "brew-formula", "brew-cask", "npm-global", "nvm-node", "pkg", "mas", "app-bundled", "system", "manual", "unknown", "pip-script"}, req.List.Source) {
					return route, req, false, false, true
				}
			case "--unit":
				if route != tui.RouteRemove || i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
					return route, req, false, false, true
				}
				i++
				req.Remove.Unit = args[i]
			case "--only":
				if route != tui.RouteFix || i+1 >= len(args) {
					return route, req, false, false, true
				}
				i++
				req.Fix.Only = map[string]bool{}
				for _, kind := range strings.Split(args[i], ",") {
					if !slices.Contains([]string{"links", "path", "units"}, kind) || req.Fix.Only[kind] {
						return route, req, false, false, true
					}
					req.Fix.Only[kind] = true
				}
			default:
				return route, req, false, false, true
			}
			continue
		}
		if !commandName.MatchString(v) {
			return route, req, false, false, true
		}
		if route == tui.RouteUpgrade {
			req.Upgrade.Names = append(req.Upgrade.Names, v)
			continue
		}
		if target != "" || route == tui.RouteList {
			return route, req, false, false, true
		}
		target = v
	}
	if req.Remove.All && req.Remove.Unit != "" || route == tui.RouteRemove && target == "" && req.Remove.Unit != "" {
		return route, req, false, false, true
	}
	switch route {
	case tui.RouteWhy, tui.RouteRemove:
		req.Why.Name = target
	case tui.RouteFix:
		req.Fix.Target = target
	case tui.RouteUpgrade:
		req.Upgrade.Live = true
	case tui.RouteUndo:
		req.Undo.ID = target
	}
	return route, req, force, true, true
}
