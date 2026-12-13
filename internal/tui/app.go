package tui

import (
	"context"
	"fmt"
	"sort"
	"strings"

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
	a.list.Query = options.List.Query
	a.list.Header = fmt.Sprintf("%-22s %-8s %-14s %-6s %s", report.TUIColTool, "SOURCE", "VERSION", report.TUIColUnits, report.TUIColStatus)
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
	case RouteFix, RouteUpgrade, RouteUndo:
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
		a.checklist.SetSize(m.Width, m.Height)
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
	case QuickFilterMsg:
		a.Options.Why.Name = ""
		cmd := a.push(RouteWhy)
		a.list.Filtering = true
		return a, cmd
	case MenuSelectMsg:
		routes := []Route{RouteFix, RouteIssues, RouteList, RouteRemove, RouteUpgrade, RouteUndo}
		if m.Index >= 0 && m.Index < len(routes) {
			if routes[m.Index] == RouteRemove {
				a.Options.Why.Name = ""
				a.Options.Remove.Unit = ""
			}
			return a, a.push(routes[m.Index])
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
	a.home.Badges[0] = report.TUIBadgeClean
	if a.Service.Config.FS != nil {
		if fixPlan, err := a.Service.PrepareFix(context.Background(), a.snapshot, workflow.FixOptions{}); err == nil {
			ready := 0
			for _, g := range fixPlan.Groups {
				for _, row := range g.Rows {
					if row.Eligible {
						ready++
					}
				}
			}
			if ready > 0 {
				a.home.Badges[0] = "! " + fmt.Sprintf(report.TUIBadgeReady, ready)
			}
		}
	} else if len(r.Findings) > 0 {
		a.home.Badges[0] = "! " + fmt.Sprintf(report.TUIBadgeReady, len(r.Findings))
	}
	multi := 0
	for _, t := range r.Tools {
		if t.UnitCount > 1 {
			multi++
		}
	}
	a.home.Badges[1] = report.TUIBadgeClean
	if multi > 0 {
		a.home.Badges[1] = "! " + fmt.Sprintf(report.TUIBadgeMultiUnit, multi)
	}
	a.home.Badges[3] = a.home.Badges[1]
	a.home.Badges[4] = report.TUIBadgeCheckOnline
	a.home.Badges[5] = fmt.Sprintf(report.TUIBadgeRecords, len(a.snapshot.History))
	if r.ScanStatus == "partial" {
		a.home.Status = report.TUIBadgePartial
	}
	a.list.Loading = false
	a.issues.Loading = false
	a.issues.Items = nil
	a.home.FindingsPreview = nil

	type toolRow struct {
		item     FilterItem
		priority int // 0=removable, 1=review, 2=multi, 3=normal
		name     string
	}
	var toolRows []toolRow
	var issueRows []toolRow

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
		} else if primary.Level == "app-bundled" {
			status = SymProtected + " app"
		}
		units := max(1, t.UnitCount)
		nameCol := truncateCol(t.Name, 22)
		verCol := truncateCol(version, 14)
		rowText := fmt.Sprintf("%-22s %-8s %-14s %-6d %s", nameCol, source, verCol, units, status)
		toolRows = append(toolRows, toolRow{
			item:     FilterItem{ID: t.Name, Title: rowText, Source: source, Kind: "tool"},
			priority: prio,
			name:     strings.ToLower(t.Name),
		})
		if removable > 0 || review > 0 {
			prefix := SymReview
			if removable > 0 {
				prefix = SymRemovable
			}
			issueText := fmt.Sprintf("%s %-20s %d units  ·  %s %s  ·  %s", prefix, truncateCol(t.Name, 20), units, source, verCol, status)
			issueRows = append(issueRows, toolRow{
				item:     FilterItem{ID: t.Name, Title: issueText, Source: source, Kind: "tool"},
				priority: prio,
				name:     strings.ToLower(t.Name),
			})
		}
	}
	sort.Slice(toolRows, func(i, j int) bool {
		if toolRows[i].priority != toolRows[j].priority {
			return toolRows[i].priority < toolRows[j].priority
		}
		return toolRows[i].name < toolRows[j].name
	})
	sort.Slice(issueRows, func(i, j int) bool {
		if issueRows[i].priority != issueRows[j].priority {
			return issueRows[i].priority < issueRows[j].priority
		}
		return issueRows[i].name < issueRows[j].name
	})
	a.list.Items = make([]FilterItem, 0, len(toolRows))
	for _, tr := range toolRows {
		a.list.Items = append(a.list.Items, tr.item)
	}
	for _, ir := range issueRows {
		a.issues.Items = append(a.issues.Items, ir.item)
	}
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

	// Update Home badges & live preview with real counts
	a.home.Badges[1] = report.TUIBadgeClean
	if len(a.issues.Items) > 0 {
		a.home.Badges[1] = "! " + fmt.Sprintf(report.TUIBadgeMultiUnit, len(a.issues.Items))
	}
	a.home.Badges[2] = fmt.Sprintf(report.TUIBadgeSources, len(a.list.Items), len(r.SourceCounts))
	maxPreview := min(5, len(a.issues.Items))
	for i := 0; i < maxPreview; i++ {
		a.home.FindingsPreview = append(a.home.FindingsPreview, a.issues.Items[i].Title)
	}
	if len(a.issues.Items) > maxPreview {
		a.home.FindingsPreview = append(a.home.FindingsPreview, fmt.Sprintf(report.TUIHomeMoreIssues, len(a.issues.Items)-maxPreview))
	}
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
		return a.checklist.View() + "\n" + a.hint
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
		return a.Theme.Primary.Render(report.TUITitleBrowse) + "\n" + a.list.View()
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
