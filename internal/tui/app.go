package tui

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Feng6611/beaver/internal/model"
	"github.com/Feng6611/beaver/internal/report"
	"github.com/Feng6611/beaver/internal/workflow"
	tea "github.com/charmbracelet/bubbletea"
)

type Route int

const (
	RouteHome Route = iota
	RouteList
	RouteWhy
	RouteFix
	RouteRemove
	RouteUpgrade
	RouteUndo
	RouteIssues
	RouteDuplicates
	RoutePath
)

type inventoryMsg struct {
	generation uint64
	snapshot   workflow.Snapshot
	err        error
}
type planMsg struct {
	generation uint64
	route      Route
	plan       workflow.Plan
	err        error
}
type whyMsg struct {
	generation uint64
	report     model.Report
	err        error
}
type runStepMsg struct{}
type stepMsg struct {
	result workflow.ActionResult
	more   bool
}

type App struct {
	Service                         workflow.Service
	Theme                           Theme
	InitialRoute                    Route
	Options                         workflow.Request
	Force                           bool
	ExitCode                        int
	Transcript                      string
	WantStaticOverview, Interrupted bool
	route                           Route
	stack                           []Route
	generation                      uint64
	cancel                          context.CancelFunc
	scanCancel                      context.CancelFunc
	scanning                        bool
	snapshot                        workflow.Snapshot
	hasSnapshot                     bool
	home                            HomeMenu
	list                            FilterList
	issues                          FilterList
	showDeps                        bool
	hiddenDeps                      int
	sortMode                        int // 0=used, 1=issues, 2=name
	whyCursor                       int
	whyReport                       model.Report
	stage                           string
	spinner                         Spinner
	plan                            workflow.Plan
	checklist                       Checklist
	confirm                         PlanConfirm
	high                            HighRiskConfirm
	approval                        workflow.Approval
	progress                        ProgressRunner
	run                             *workflow.Run
	writing                         bool
	hint                            string
	width, height                   int
	err                             error
}

func NewApp(s workflow.Service, t Theme, route Route, options workflow.Request, force bool) *App {
	a := &App{Service: s, Theme: t, InitialRoute: route, Options: options, Force: force, route: route}
	a.home.Theme = t
	a.home.Status = report.TUIScanning
	for i := range a.home.Badges {
		a.home.Badges[i] = report.TUIScanning
	}
	a.list.Theme = t
	a.list.Loading = true
	a.list.EnableActions = true
	a.list.Query = options.List.Query
	a.list.Header = fmt.Sprintf("%-20s %-6s %-10s | %9s | %s", report.TUIColTool, "SRC", "VERSION", "LAST USED", report.TUIColStatus)
	a.showDeps = options.List.All
	a.issues.Theme = t
	a.issues.Loading = true
	a.issues.HideTabs = true
	source := sourceTab(options.List.Source)
	for i, v := range Sources {
		if strings.EqualFold(v, source) {
			a.list.Tab = i
		}
	}
	return a
}
func sourceTab(s string) string {
	switch {
	case s == "cask" || s == "brew-cask":
		return "cask"
	case s == "app" || s == "app-bundled":
		return "app"
	case strings.HasPrefix(s, "brew"):
		return "brew"
	case strings.HasPrefix(s, "npm"):
		return "npm"
	case strings.HasPrefix(s, "nvm"):
		return "nvm"
	case strings.HasPrefix(s, "pip"):
		return "pip"
	}
	return s
}
func (a *App) Init() tea.Cmd { return a.inventory() }
func (a *App) inventory() tea.Cmd {
	if a.scanning {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.scanCancel = cancel
	a.scanning = true
	return func() tea.Msg { s, e := a.Service.Inventory(ctx); return inventoryMsg{snapshot: s, err: e} }
}
func (a *App) cancelRead() {
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
	a.generation++
}
func (a *App) push(r Route) tea.Cmd {
	a.cancelRead()
	a.stack = append(a.stack, a.route)
	a.route = r
	a.stage = ""
	a.hint = ""
	a.whyCursor = 0
	return a.enter()
}
func (a *App) pop() tea.Cmd {
	a.cancelRead()
	a.stage = ""
	a.hint = ""
	if len(a.stack) == 0 {
		if a.scanCancel != nil {
			a.scanCancel()
		}
		return tea.Quit
	}
	a.route = a.stack[len(a.stack)-1]
	a.stack = a.stack[:len(a.stack)-1]
	return a.enter()
}
func (a *App) enter() tea.Cmd {
	if !a.hasSnapshot {
		return a.inventory()
	}
	switch a.route {
	case RouteWhy:
		if a.Options.Why.Name != "" {
			return a.loadWhy()
		}
	case RouteFix, RouteDuplicates, RoutePath, RouteUpgrade, RouteUndo:
		return a.prepare()
	case RouteRemove:
		if a.Options.Why.Name != "" {
			return a.prepare()
		}
	}
	return nil
}
func (a *App) prepare() tea.Cmd {
	a.cancelRead()
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	g := a.generation
	route := a.route
	snap := a.snapshot
	opts := a.Options
	service := a.Service
	a.stage = "loading"
	cmd := func() tea.Msg {
		var p workflow.Plan
		var e error
		switch route {
		case RouteFix:
			p, e = service.PrepareFix(ctx, snap, opts.Fix)
		case RouteDuplicates:
			p, e = service.PrepareFix(ctx, snap, workflow.FixOptions{Only: map[string]bool{"units": true}})
			if e == nil {
				// Filter out empty non-unit groups and append review multi-unit tools as inspectable rows.
				var groups []workflow.PlanGroup
				for _, g := range p.Groups {
					if len(g.Rows) > 0 {
						groups = append(groups, g)
					}
				}
				var reviewRows []workflow.PlanRow
				for _, t := range snap.Report.Tools {
					review := 0
					for _, c := range t.Copies {
						if c.Level == "review" {
							review++
						}
					}
					if review > 0 && t.UnitCount > 1 {
						reviewRows = append(reviewRows, workflow.PlanRow{
							ID:             workflow.ActionID("inspect:" + t.Name),
							Title:          fmt.Sprintf("%-20s %d units", truncateCol(t.Name, 20), t.UnitCount),
							DisabledReason: fmt.Sprintf(report.TUIStatusReview, review) + " · Enter to inspect",
							InspectTarget:  t.Name,
						})
					}
				}
				if len(reviewRows) > 0 {
					groups = append(groups, workflow.PlanGroup{Title: report.TUISectionNeedsChoice, Rows: reviewRows})
				}
				p.Groups = groups
			}
		case RoutePath:
			p, e = service.PrepareFix(ctx, snap, workflow.FixOptions{Only: map[string]bool{"links": true, "path": true}})
			if e == nil {
				var groups []workflow.PlanGroup
				for _, g := range p.Groups {
					if len(g.Rows) > 0 {
						groups = append(groups, g)
					}
				}
				p.Groups = groups
			}
		case RouteRemove:
			p, e = service.PrepareRemove(ctx, snap, opts.Why.Name, opts.Remove)
		case RouteUpgrade:
			p, e = service.PrepareUpgrade(ctx, snap, opts.Upgrade)
		case RouteUndo:
			p, e = service.PrepareUndo(ctx, opts.Undo)
		}
		return planMsg{g, route, p, e}
	}
	if route == RouteUpgrade {
		return tea.Batch(cmd, a.spinner.Start())
	}
	return cmd
}
func (a *App) loadWhy() tea.Cmd {
	a.cancelRead()
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	g := a.generation
	opts := a.Options.Why
	snap := a.snapshot
	svc := a.Service
	return func() tea.Msg { r, e := svc.Why(ctx, snap, opts); return whyMsg{g, r, e} }
}
func (a *App) selectedRows(ids []workflow.ActionID) []workflow.PlanRow {
	var rows []workflow.PlanRow
	for _, g := range a.plan.Groups {
		for _, r := range g.Rows {
			for _, id := range ids {
				if r.ID == id {
					rows = append(rows, r)
				}
			}
		}
	}
	return rows
}
func (a *App) review(ids []workflow.ActionID) tea.Cmd {
	if len(ids) == 0 {
		if a.route == RouteUndo {
			return a.pop()
		}
		a.hint = report.TUINothingSelected
		return nil
	}
	a.approval = workflow.Approval{Selected: ids, Force: a.Force, TypedUnitIDs: map[workflow.ActionID]string{}}
	return a.nextConfirm()
}
func (a *App) nextConfirm() tea.Cmd {
	rows := a.selectedRows(a.approval.Selected)
	for _, r := range rows {
		if r.RequiresForce && !a.Force {
			a.hint = fmt.Sprintf(report.TUIForceRequiredHint, report.SafeText(a.Options.Why.Name), report.SafeText(r.UnitID))
			a.ExitCode = 2
			return nil
		}
		if r.RequiresTypedID != "" && a.approval.TypedUnitIDs[r.ID] != r.RequiresTypedID {
			a.high = HighRiskConfirm{Theme: a.Theme, Row: r, Width: a.width, Height: a.height}
			a.stage = "high"
			return nil
		}
	}
	a.confirm = PlanConfirm{Theme: a.Theme, Rows: rows, Approval: a.approval, Width: a.width, Height: a.height}
	a.stage = "confirm"
	a.hint = ""
	a.ExitCode = 0
	return nil
}
func (a *App) start(approval workflow.Approval) tea.Cmd {
	run, e := workflow.Start(a.plan, approval)
	if e != nil {
		a.err = e
		a.ExitCode = 1
		return nil
	}
	a.run = run
	a.progress = ProgressRunner{Theme: a.Theme, Rows: a.selectedRows(approval.Selected), Phases: map[workflow.ActionID]workflow.StepPhase{}, Width: a.width, Height: a.height}
	a.stage = "progress"
	if run.Len() == 0 {
		return a.finish()
	}
	return a.step()
}
func (a *App) step() tea.Cmd {
	row := a.run.Current()
	a.progress.Phases[row.ID] = workflow.Revalidating
	return func() tea.Msg { return runStepMsg{} }
}
func (a *App) runStep() tea.Cmd {
	a.progress.Phases[a.run.Current().ID] = workflow.Running
	a.writing = true
	a.hasSnapshot = false
	return func() tea.Msg { result, more := a.run.Step(context.Background()); return stepMsg{result, more} }
}
func (a *App) finish() tea.Cmd {
	o := a.run.Outcome()
	a.progress.Outcome = o
	a.progress.Finished = true
	a.Transcript = fmt.Sprintf(report.TUISummaryCounts, o.Done, o.Failed, o.Skipped, o.RolledBack)
	if o.UndoID != "" {
		id := o.UndoID
		if len(id) > 8 {
			id = id[:8]
		}
		a.Transcript += "\n" + fmt.Sprintf(report.TUIUndoCommandHint, report.SafeText(id))
	}
	switch {
	case a.Interrupted:
		a.ExitCode = 130
	case o.Skipped > 0 || o.Done > 0 && (o.Failed > 0 || o.RolledBack > 0):
		a.ExitCode = 11
	case o.Failed > 0 || o.RolledBack > 0:
		a.ExitCode = 1
	default:
		a.ExitCode = 0
	}
	return tea.Quit
}
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = m.Width, m.Height
		a.home.SetSize(m.Width, m.Height)
		a.list.SetSize(m.Width, max(1, m.Height-1))
		a.issues.SetSize(m.Width, max(1, m.Height-1))
		a.checklist.SetSize(m.Width, max(1, m.Height-1))
		a.confirm.SetSize(m.Width, m.Height)
		a.high.SetSize(m.Width, m.Height)
		a.progress.SetSize(m.Width, m.Height)
	case inventoryMsg:
		if m.generation != a.generation && !a.scanning {
			return a, nil
		}
		a.scanning = false
		a.scanCancel = nil
		if m.err != nil {
			a.err = m.err
			a.ExitCode = 1
			return a, nil
		}
		a.snapshot = m.snapshot
		a.hasSnapshot = true
		if m.snapshot.Report.ScanStatus == "partial" {
			a.ExitCode = 11
		}
		a.updateInventory()
		return a, a.enter()
	case planMsg:
		if m.generation != a.generation || m.route != a.route {
			return a, nil
		}
		a.cancel = nil
		if m.err != nil {
			a.err = m.err
			a.ExitCode = 11
			return a, nil
		}
		a.plan = m.plan
		a.checklist = NewChecklist(a.Theme, m.plan)
		a.checklist.SetSize(a.width, a.height)
		a.stage = "checklist"
		if a.route == RouteRemove && a.Options.Remove.Unit != "" || a.route == RouteUndo && a.Options.Undo.ID != "" {
			rows := a.checklist.rows()
			if len(rows) > 0 && rows[0].Eligible {
				return a, a.review([]workflow.ActionID{rows[0].ID})
			}
			a.ExitCode = 1
			a.hint = report.UndoUnavailable
		}
		return a, nil
	case whyMsg:
		if m.generation == a.generation {
			a.cancel = nil
			a.err = m.err
			a.whyReport = m.report
		}
		return a, nil
	case runStepMsg:
		if a.Interrupted {
			return a, a.finish()
		}
		return a, a.runStep()
	case stepMsg:
		a.writing = false
		a.progress.Update(m.result)
		if a.Interrupted || !m.more {
			return a, a.finish()
		}
		return a, a.step()
	case StaticOverviewMsg:
		a.WantStaticOverview = true
		a.cancelRead()
		if a.scanCancel != nil {
			a.scanCancel()
		}
		return a, tea.Quit
	case HistoryMsg:
		a.Options.Undo.ID = ""
		return a, a.push(RouteUndo)
	case QuickFilterMsg:
		a.Options.Why.Name = ""
		cmd := a.push(RouteWhy)
		a.list.Filtering = true
		return a, cmd
	case MenuSelectMsg:
		// 1. Installed -> 2. Update -> 3. Duplicates -> 4. PATH
		routes := []Route{RouteList, RouteUpgrade, RouteDuplicates, RoutePath}
		if m.Index >= 0 && m.Index < len(routes) {
			if routes[m.Index] == RouteUpgrade {
				a.Options.Upgrade.Names = nil
			}
			return a, a.push(routes[m.Index])
		}
		return a, nil
	case ChecklistInspectMsg:
		a.Options.Why.Name = m.Target
		a.stage = ""
		return a, a.push(RouteWhy)
	case ItemActionMsg:
		switch m.Action {
		case "remove":
			a.Options.Why.Name = m.Item.ID
			a.Options.Remove.Unit = ""
			return a, a.push(RouteRemove)
		case "update":
			a.Options.Upgrade.Names = []string{m.Item.ID}
			a.Options.Upgrade.Live = true
			return a, a.push(RouteUpgrade)
		}
		return a, nil
	case ListToggleMsg:
		switch m.Kind {
		case "deps":
			a.showDeps = !a.showDeps
			a.rebuildInstalledList()
		case "sort":
			a.sortMode = (a.sortMode + 1) % 4
			a.rebuildInstalledList()
		}
		return a, nil
	case ItemSelectMsg:
		switch a.route {
		case RouteIssues:
			if m.Item.Kind == "path" {
				a.Options.Fix.Target = ""
				return a, a.push(RouteFix)
			}
			a.Options.Why.Name = m.Item.ID
			return a, a.push(RouteWhy)
		case RouteList:
			a.Options.Why.Name = m.Item.ID
			return a, a.push(RouteWhy)
		case RouteWhy:
			a.Options.Why.Name = m.Item.ID
			return a, a.loadWhy()
		case RouteRemove:
			a.Options.Why.Name = m.Item.ID
			return a, a.prepare()
		}
		return a, nil
	case ChecklistSubmitMsg:
		if a.stage != "checklist" {
			return a, nil
		}
		return a, a.review(m.Selected)
	case HighRiskConfirmedMsg:
		if a.stage != "high" {
			return a, nil
		}
		a.approval.TypedUnitIDs[m.ID] = m.UnitID
		return a, a.nextConfirm()
	case HighRiskCanceledMsg, PlanCanceledMsg:
		a.stage = "checklist"
		return a, nil
	case PlanApprovedMsg:
		if a.stage != "confirm" {
			return a, nil
		}
		return a, a.start(m.Approval)
	case TickMsg:
		if a.stage == "loading" && a.route == RouteUpgrade {
			return a, a.spinner.Update(m)
		}
	}
	if Match(msg, "ctrl+c") {
		a.Interrupted = true
		a.ExitCode = 130
		a.cancelRead()
		if a.scanCancel != nil {
			a.scanCancel()
		}
		if a.writing {
			a.progress.Interrupting = true
			return a, nil
		}
		return a, tea.Quit
	}
	if a.writing {
		return a, nil
	}
	if a.stage == "high" {
		return a, a.high.Update(msg)
	}
	if a.stage == "confirm" {
		return a, a.confirm.Update(msg)
	}
	filtering := (a.route == RouteList || a.route == RouteIssues || (a.route == RouteWhy || a.route == RouteRemove) && a.Options.Why.Name == "") && (a.list.Filtering || a.issues.Filtering)
	if Match(msg, "q") && !filtering {
		a.cancelRead()
		if a.scanCancel != nil {
			a.scanCancel()
		}
		return a, tea.Quit
	}
	if Match(msg, "esc", "left") && !filtering {
		return a, a.pop()
	}
	if a.stage == "progress" && a.progress.Finished {
		if Match(msg, "u", "U") && a.progress.Outcome.UndoID != "" {
			a.Options.Undo.ID = a.progress.Outcome.UndoID
			a.stage = ""
			return a, a.push(RouteUndo)
		}
	}
	if a.stage == "checklist" {
		if a.route == RouteUndo && Match(msg, " ", "space") {
			rows := a.checklist.rows()
			if a.checklist.Cursor < len(rows) {
				id := rows[a.checklist.Cursor].ID
				selected := a.checklist.Selected[id]
				clear(a.checklist.Selected)
				a.checklist.Selected[id] = selected
			}
		}
		return a, a.checklist.Update(msg)
	}
	switch a.route {
	case RouteHome:
		return a, a.home.Update(msg)
	case RouteIssues:
		return a, a.issues.Update(msg)
	case RouteList:
		return a, a.list.Update(msg)
	case RouteRemove:
		if a.Options.Why.Name == "" {
			return a, a.list.Update(msg)
		}
	case RouteWhy:
		if a.Options.Why.Name == "" {
			return a, a.list.Update(msg)
		}
		if Match(msg, "a") {
			a.Options.Why.All = !a.Options.Why.All
			a.whyCursor = 0
			return a, a.loadWhy()
		}
		if Match(msg, "t") {
			a.Options.Why.TraceShell = !a.Options.Why.TraceShell
			return a, a.loadWhy()
		}
		if Match(msg, "up", "k") && a.whyCursor > 0 {
			a.whyCursor--
		}
		if Match(msg, "down", "j") && len(a.whyReport.Tools) > 0 && a.whyCursor+1 < len(a.whyReport.Tools[0].Copies) {
			a.whyCursor++
		}
		if Match(msg, "f") {
			a.Options.Fix.Target = a.Options.Why.Name
			return a, a.push(RouteFix)
		}
		if Match(msg, "r") && len(a.whyReport.Tools) > 0 && a.whyCursor < len(a.whyReport.Tools[0].Copies) {
			c := a.whyReport.Tools[0].Copies[a.whyCursor]
			if c.Level != "protected" {
				a.Options.Remove.Unit = c.UnitID
				return a, a.push(RouteRemove)
			}
		}
	}
	return a, nil
}
func (a *App) updateInventory() {
	r := a.snapshot.Report
	a.home.Status = fmt.Sprintf(report.TUIHeaderFindings, len(r.Findings), len(r.Tools))
	// Badges order: [0]=Installed, [1]=Update, [2]=Duplicates, [3]=PATH
	a.home.Badges[1] = report.TUIBadgeCheckOnline
	if r.ScanStatus == "partial" {
		a.home.Status = report.TUIBadgePartial
	}
	a.list.Loading = false
	a.issues.Loading = false
	a.issues.Items = nil
	a.home.FindingsPreview = nil

	type issueEntry struct {
		item     FilterItem
		priority int
		name     string
	}
	var issueRows []issueEntry

	for _, t := range r.Tools {
		var primary *model.Copy
		removable, review := 0, 0
		for i := range t.Copies {
			c := &t.Copies[i]
			if c.Level == "removable" {
				removable++
			} else if c.Level == "review" {
				review++
			}
			if !a.Options.List.All && (c.Level == "protected" || c.Channel == "system" || strings.HasPrefix(c.Path, "/sbin/") || strings.HasPrefix(c.Path, "/usr/sbin/")) {
				continue
			}
			if primary == nil || (c.ID != "" && c.ID == t.ActiveCopyID) {
				primary = c
			}
		}
		if primary == nil {
			continue
		}
		source := sourceTab(primary.Channel)
		version := "—"
		if primary.Version != nil && *primary.Version != "" {
			version = *primary.Version
		}
		status := SymActive + " active"
		prio := 3
		if removable > 0 {
			status = SymRemovable + " " + fmt.Sprintf(report.TUIStatusRemovable, removable)
			prio = 0
		} else if review > 0 {
			status = SymReview + " " + fmt.Sprintf(report.TUIStatusReview, review)
			prio = 1
		}
		units := max(1, t.UnitCount)
		verCol := truncateCol(version, 11)
		if removable > 0 || review > 0 {
			prefix := SymReview
			if removable > 0 {
				prefix = SymRemovable
			}
			issueText := fmt.Sprintf("%s %-20s %d units  ·  %s %s  ·  %s", prefix, truncateCol(t.Name, 20), units, source, verCol, status)
			issueRows = append(issueRows, issueEntry{
				item:     FilterItem{ID: t.Name, Title: issueText, Source: source, Kind: "tool"},
				priority: prio,
				name:     strings.ToLower(t.Name),
			})
		}
	}
	sort.Slice(issueRows, func(i, j int) bool {
		if issueRows[i].priority != issueRows[j].priority {
			return issueRows[i].priority < issueRows[j].priority
		}
		return issueRows[i].name < issueRows[j].name
	})
	for _, ir := range issueRows {
		a.issues.Items = append(a.issues.Items, ir.item)
	}
	a.rebuildInstalledList()
	// Group broken-link / PATH findings into issues list
	linkGroups := map[string]int{}
	var otherFindings []string
	for _, f := range r.Findings {
		if f.Kind == "broken-link" || f.Kind == "dangling-symlink" {
			key := f.Owner
			if key == "" {
				key = f.Path
			}
			if key != "" {
				linkGroups[key]++
			}
		} else if f.Path != "" {
			otherFindings = append(otherFindings, fmt.Sprintf("%s %-38s  %s", SymReview, truncateCol(f.Path, 38), f.Kind))
		}
	}
	linkKeys := make([]string, 0, len(linkGroups))
	for k := range linkGroups {
		linkKeys = append(linkKeys, k)
	}
	sort.Strings(linkKeys)
	for _, k := range linkKeys {
		label := fmt.Sprintf("%s %-42s  %d broken links", SymReview, truncateCol(k, 42), linkGroups[k])
		a.issues.Items = append(a.issues.Items, FilterItem{ID: k, Title: label, Source: "path", Kind: "path"})
	}
	for _, of := range otherFindings {
		a.issues.Items = append(a.issues.Items, FilterItem{ID: of, Title: of, Source: "path", Kind: "path"})
	}

	pathCount := len(linkKeys) + len(otherFindings)
	dupCount := len(issueRows)

	// Update Home summary & 4 badges: [0]=Installed, [1]=Update, [2]=Duplicates, [3]=PATH
	if r.ScanStatus != "partial" {
		a.home.Status = fmt.Sprintf(report.TUIHeaderSummary, len(a.list.Items), dupCount, pathCount)
	}
	a.home.Badges[0] = fmt.Sprintf("%d", len(a.list.Items))
	a.home.Badges[1] = report.TUIBadgeCheckOnline
	a.home.Badges[2] = report.TUIBadgeClean
	if dupCount > 0 {
		a.home.Badges[2] = fmt.Sprintf("! %d", dupCount)
	}
	a.home.Badges[3] = report.TUIBadgeClean
	if pathCount > 0 {
		a.home.Badges[3] = fmt.Sprintf("! %d", pathCount)
	}
	maxPreview := min(5, len(a.issues.Items))
	for i := 0; i < maxPreview; i++ {
		a.home.FindingsPreview = append(a.home.FindingsPreview, a.issues.Items[i].Title)
	}
	if len(a.issues.Items) > maxPreview {
		a.home.FindingsPreview = append(a.home.FindingsPreview, fmt.Sprintf(report.TUIHomeMoreIssues, len(a.issues.Items)-maxPreview))
	}
}
func (a *App) rebuildInstalledList() {
	r := a.snapshot.Report
	usage := a.snapshot.Usage
	type toolRow struct {
		item     FilterItem
		priority int // 0=removable, 1=review, 3=normal
		count    int
		lastUsed time.Time
		name     string
	}
	var toolRows []toolRow
	hiddenDeps := 0
	seenNames := map[string]bool{}

	for _, t := range r.Tools {
		var primary *model.Copy
		removable, review := 0, 0
		for i := range t.Copies {
			c := &t.Copies[i]
			if c.Level == "removable" {
				removable++
			} else if c.Level == "review" {
				review++
			}
			if !a.Options.List.All && (c.Level == "protected" || c.Channel == "system" || strings.HasPrefix(c.Path, "/sbin/") || strings.HasPrefix(c.Path, "/usr/sbin/")) {
				continue
			}
			if primary == nil || (c.ID != "" && c.ID == t.ActiveCopyID) {
				primary = c
			}
		}
		if primary == nil {
			continue
		}
		isDep := strings.Contains(primary.ChannelEvidence, "installed_on_request=false")
		u := usage[t.Name]
		// Hide transitive brew library helpers by default unless used in shell history or has issues.
		if !a.showDeps && isDep && u.Count == 0 && removable == 0 && review == 0 {
			hiddenDeps++
			continue
		}
		lastUsed := u.LastUsed
		pathForStat := primary.RealPath
		if pathForStat == "" {
			pathForStat = primary.Path
		}
		if ft := workflow.FileLastUsed(pathForStat); ft.After(lastUsed) {
			lastUsed = ft
		}
		source := sourceTab(primary.Channel)
		version := "—"
		if primary.Version != nil && *primary.Version != "" {
			version = *primary.Version
		}
		status := SymActive + " active"
		tone := "muted"
		prio := 3
		if removable > 0 {
			status = fmt.Sprintf("%s %d extra", SymRemovable, removable)
			tone = "safe"
			prio = 0
		} else if review > 0 {
			status = fmt.Sprintf("%s %d review", SymReview, review)
			tone = "warn"
			prio = 1
		} else if primary.Level == "app-bundled" {
			status = SymProtected + " app"
		}
		units := max(1, t.UnitCount)
		usedStr := formatLastUsed(lastUsed, u.Count)
		rowText := fmt.Sprintf("%-20s %-6s %-10s | %9s | %s",
			truncateCol(t.Name, 20),
			truncateCol(source, 6),
			truncateCol(version, 10),
			truncateCol(usedStr, 9),
			status,
		)
		seenNames[strings.ToLower(t.Name)] = true
		toolRows = append(toolRows, toolRow{
			item: FilterItem{
				ID:         t.Name,
				Title:      rowText,
				Source:     source,
				Kind:       "tool",
				MultiCopy:  units > 1,
				ColTool:    t.Name,
				ColSrc:     source,
				ColVer:     version,
				ColUsed:    usedStr,
				ColStatus:  status,
				StatusTone: tone,
			},
			priority: prio,
			count:    u.Count,
			lastUsed: lastUsed,
			name:     strings.ToLower(t.Name),
		})
	}

	// Include Mac App Store apps under the "mas" source tab.
	for _, app := range a.snapshot.MASApps {
		if seenNames[strings.ToLower(app.Name)] {
			continue
		}
		usedStr := formatLastUsed(app.LastUsed, 0)
		status := SymProtected + " App Store"
		rowText := fmt.Sprintf("%-20s %-6s %-10s | %9s | %s",
			truncateCol(app.Name, 20),
			"mas",
			truncateCol(app.Version, 10),
			truncateCol(usedStr, 9),
			status,
		)
		toolRows = append(toolRows, toolRow{
			item: FilterItem{
				ID:         app.Name,
				Title:      rowText,
				Source:     "mas",
				Kind:       "mas",
				ColTool:    app.Name,
				ColSrc:     "mas",
				ColVer:     app.Version,
				ColUsed:    usedStr,
				ColStatus:  status,
				StatusTone: "muted",
			},
			priority: 3,
			lastUsed: app.LastUsed,
			name:     strings.ToLower(app.Name),
		})
	}

	sort.Slice(toolRows, func(i, j int) bool {
		switch a.sortMode {
		case 0: // Recent (most recently used first, like Mole Date sort)
			if !toolRows[i].lastUsed.Equal(toolRows[j].lastUsed) {
				return toolRows[i].lastUsed.After(toolRows[j].lastUsed)
			}
			if toolRows[i].count != toolRows[j].count {
				return toolRows[i].count > toolRows[j].count
			}
		case 1: // Most used (shell frequency)
			if toolRows[i].count != toolRows[j].count {
				return toolRows[i].count > toolRows[j].count
			}
			if !toolRows[i].lastUsed.Equal(toolRows[j].lastUsed) {
				return toolRows[i].lastUsed.After(toolRows[j].lastUsed)
			}
		case 2: // Issues first
			if toolRows[i].priority != toolRows[j].priority {
				return toolRows[i].priority < toolRows[j].priority
			}
			if !toolRows[i].lastUsed.Equal(toolRows[j].lastUsed) {
				return toolRows[i].lastUsed.After(toolRows[j].lastUsed)
			}
		}
		return toolRows[i].name < toolRows[j].name
	})
	a.hiddenDeps = hiddenDeps
	a.list.Items = make([]FilterItem, 0, len(toolRows))
	for _, tr := range toolRows {
		a.list.Items = append(a.list.Items, tr.item)
	}
	if a.list.Cursor >= len(a.list.Items) {
		a.list.Cursor = 0
	}
}

func formatLastUsed(t time.Time, count int) string {
	if !t.IsZero() {
		return shortAgeAgo(time.Since(t))
	}
	if count > 0 {
		return fmt.Sprintf("×%d", count)
	}
	return "Unknown"
}

func shortAgeAgo(d time.Duration) string {
	if d < time.Minute {
		return "just now"
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	}
	days := int(d.Hours() / 24)
	if days < 30 {
		return fmt.Sprintf("%dd ago", days)
	}
	if days < 365 {
		return fmt.Sprintf("%dmo ago", days/30)
	}
	return fmt.Sprintf("%dy ago", days/365)
}

func truncateCol(s string, maxW int) string {
	r := []rune(s)
	if len(r) <= maxW {
		return s
	}
	if maxW <= 1 {
		return string(r[:maxW])
	}
	return string(r[:maxW-1]) + "…"
}
func (a *App) View() string {
	if a.err != nil {
		return report.SafeText(a.err.Error())
	}
	if a.stage == "loading" {
		if a.route == RouteUpgrade {
			return a.spinner.View() + " " + report.TUICheckingUpdates
		}
		return report.TUIScanning
	}
	if a.stage == "checklist" {
		title := ""
		switch a.route {
		case RouteDuplicates:
			title = a.Theme.Primary.Render(report.TUITitleDuplicates) + "\n"
		case RoutePath:
			title = a.Theme.Primary.Render(report.TUITitlePath) + "\n"
		case RouteUpgrade:
			title = a.Theme.Primary.Render(report.TUITitleUpgrade) + "\n"
		case RouteUndo:
			title = a.Theme.Primary.Render(report.TUITitleUndo) + "\n"
		}
		if len(a.checklist.Groups) == 0 {
			empty := report.TUINothingToFix
			if a.route == RouteUpgrade {
				empty = report.TUINoUpdates
			} else if a.route == RouteUndo {
				empty = report.TUINoUndoRecords
			}
			return title + a.Theme.Safe.Render(SymRemovable+" "+empty) + "\n" + RenderHelpBar(a.Theme, a.width, report.TUIKeyBack, report.TUIKeyQuit)
		}
		return title + a.checklist.View() + "\n" + a.hint
	}
	if a.stage == "high" {
		return a.high.View()
	}
	if a.stage == "confirm" {
		return a.confirm.View()
	}
	if a.stage == "progress" {
		return a.progress.View()
	}
	switch a.route {
	case RouteHome:
		return a.home.View()
	case RouteIssues:
		return a.Theme.Primary.Render(report.TUITitleIssues) + "\n" + a.issues.View()
	case RouteList:
		sortNames := []string{"recent", "freq", "issues", "name"}
		meta := fmt.Sprintf("  %d items · sort: %s", len(a.list.Items), sortNames[a.sortMode%4])
		if a.hiddenDeps > 0 {
			meta = fmt.Sprintf("  %d items (%d libs hidden) · sort: %s", len(a.list.Items), a.hiddenDeps, sortNames[a.sortMode%4])
		}
		return a.Theme.Primary.Render(report.TUITitleBrowse) + a.Theme.Muted.Render(meta) + "\n" + a.list.View()
	case RouteRemove:
		return report.TUITitleRemovePicker + "\n" + a.list.View()
	case RouteWhy:
		if a.Options.Why.Name == "" {
			return report.TUITitleWhyPicker + "\n" + a.list.View()
		}
		var b strings.Builder
		fmt.Fprintf(&b, report.TUITitleWhy, report.SafeText(a.Options.Why.Name))
		b.WriteString("\n")
		if a.Options.Why.TraceShell {
			b.WriteString(report.TraceShellWarning + "\n")
		}
		if len(a.whyReport.Tools) > 0 {
			t := a.whyReport.Tools[0]
			for i, c := range t.Copies {
				cursor := "  "
				if i == a.whyCursor {
					cursor = SymCursor + " "
				}
				symbol := SymOffPath
				if c.OnPath {
					symbol = SymShadowed
				}
				if c.ID == t.ActiveCopyID {
					symbol = SymActive
				}
				if c.Level == "protected" {
					symbol = SymProtected
				}
				version := ""
				if c.Version != nil {
					version = *c.Version
				}
				fmt.Fprintf(&b, "%s%s %s %s %s %s %s\n", cursor, symbol, report.SafeText(c.Path), report.SafeText(version), report.SafeText(c.Channel), report.SafeText(c.Level), report.SafeText(c.UnitID))
				for _, d := range c.TakesWithIt {
					fmt.Fprintf(&b, "%s %s\n", SymDetail, fmt.Sprintf(report.TUITakesWithIt, report.SafeText(d)))
				}
				for _, d := range []string{c.PathSource, c.ChannelEvidence, c.OwnerDetail} {
					if d != "" {
						fmt.Fprintf(&b, "%s %s\n", SymDetail, report.SafeText(d))
					}
				}
			}
		}
		return fit(b.String(), a.width, a.height)
	}
	return report.TUIScanning
}
