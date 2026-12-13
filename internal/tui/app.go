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
	signals                         map[string]*workflow.PackageEvidence
	hasSnapshot                     bool
	home                            HomeMenu
	list                            FilterList
	issues                          FilterList
	showDeps                        bool
	hiddenDeps                      int
	sortMode                        int // name, recorded frequency, last dated entry, multiple installs
	whyCursor, whyScroll            int
	pendingAction                   string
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
	a.list.AllowMarks = route == RouteList || route == RouteRemove
	a.list.Query = options.List.Query
	a.list.Header = fmt.Sprintf("%-20s %-6s %-10s | %13s | %s", report.TUIColTool, "SRC", "VERSION", "USED / IMPACT", "PATH / INSTALLS")
	if options.List.Source == "system" {
		a.Options.List.All = true
	}
	a.showDeps = options.List.All || options.List.Source != ""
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
	a.list.AllowMarks = r == RouteList || r == RouteRemove
	clear(a.list.Marked)
	a.stage = ""
	a.err = nil
	a.hint = ""
	if r == RouteWhy {
		a.whyCursor = 0
		a.Options.Why.All = true
	}
	return a.enter()
}
func (a *App) pop() tea.Cmd {
	a.cancelRead()
	a.stage = ""
	a.err = nil
	a.hint = ""
	if len(a.stack) > 0 && a.snapshot.Report.ScanStatus != "partial" {
		a.ExitCode = 0
	}
	if len(a.stack) == 0 {
		if a.scanCancel != nil {
			a.scanCancel()
		}
		return tea.Quit
	}
	if a.route == RouteWhy {
		a.pendingAction = ""
		a.Options.Why.TraceShell = false
	}
	a.route = a.stack[len(a.stack)-1]
	a.list.AllowMarks = a.route == RouteList || a.route == RouteRemove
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
			group := workflow.PlanGroup{Title: "Multiple installations · Enter to inspect"}
			for _, t := range snap.Report.Tools {
				if t.UnitCount > 1 {
					group.Rows = append(group.Rows, workflow.PlanRow{ID: workflow.ActionID("inspect:" + t.Name), Title: fmt.Sprintf("%s · %d installations", t.Name, t.UnitCount), InspectTarget: t.Name})
				}
			}
			if len(group.Rows) > 0 {
				p.Groups = []workflow.PlanGroup{group}
			}
		case RoutePath:
			p, e = service.PreparePath(ctx, snap)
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
	a.whyReport = model.Report{}
	a.whyScroll = 0
	a.stage = "why-loading"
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
	return workflow.ReviewRows(rows, a.snapshot.Report)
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
			name := r.CommandName
			if name == "" {
				name = a.Options.Why.Name
			}
			a.hint = fmt.Sprintf(report.TUIForceRequiredHint, report.ActionCommand([]string{name}), report.ActionCommand([]string{r.UnitID}))
			if len(rows) > 1 {
				a.hint = "For batch removal, run beaver remove --force and mark the commands again."
			}
			a.ExitCode = 2
			a.stage = "force-required"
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
	if o.Unverified > 0 {
		a.Transcript += fmt.Sprintf(" · %d unverified", o.Unverified)
	}
	for _, res := range o.Results {
		line := string(res.ID) + " · " + string(res.Phase)
		if res.Err != nil {
			line += " · " + res.Err.Error()
		}
		if (res.Phase == workflow.Done || res.Phase == workflow.Unverified) && res.Entry.Undo.Action != "" {
			line += " · " + fmt.Sprintf(report.TUIUndoCommandHint, res.Entry.ID)
		}
		a.Transcript += "\n" + report.SafeText(line)
	}
	switch {
	case a.Interrupted:
		a.ExitCode = 130
	case o.Unverified > 0 || o.Skipped > 0 || o.Done > 0 && (o.Failed > 0 || o.RolledBack > 0):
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
		a.checklist.SetSize(m.Width, max(1, m.Height-2))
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
		a.signals = workflow.PackageSignals(a.snapshot.Report, a.snapshot.Usage)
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
		a.checklist.Single = a.route == RouteUndo
		// Carry explicit Installed marks through package deduplication. A fresh
		// checklist has no selection, and disabled rows can never be approved.
		if (a.route == RouteRemove && len(a.Options.Remove.Targets) > 0) || (a.route == RouteUpgrade && len(a.Options.Upgrade.Targets) > 0) {
			for _, r := range a.checklist.rows() {
				if r.Eligible {
					a.checklist.Selected[r.ID] = true
				}
			}
		}
		if a.height > 0 {
			a.checklist.SetSize(a.width, max(1, a.height-2))
		}
		a.stage = "checklist"
		if (a.route == RouteRemove && a.Options.Remove.Unit != "") || (a.route == RouteUndo && a.Options.Undo.ID != "") {
			rows := a.checklist.rows()
			if len(rows) > 0 && rows[0].Eligible {
				return a, a.review([]workflow.ActionID{rows[0].ID})
			}
			a.ExitCode = 1
			if a.route == RouteUndo {
				a.hint = report.UndoUnavailable
			}
		}
		return a, nil
	case whyMsg:
		if m.generation == a.generation {
			a.cancel = nil
			a.err = m.err
			a.stage = ""
			a.whyReport = m.report
			a.Options.Why.TraceShell = false
			if len(m.report.Tools) == 0 || a.whyCursor >= len(m.report.Tools[0].Copies) {
				a.whyCursor = 0
			}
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
				a.Options.Upgrade = workflow.UpgradeOptions{Live: true}
			}
			return a, a.push(routes[m.Index])
		}
		return a, nil
	case ChecklistInspectMsg:
		a.Options.Why.Name = m.Target
		a.stage = ""
		return a, a.push(RouteWhy)
	case ItemActionMsg:
		if len(m.Targets) > 0 {
			clear(a.list.Marked)
			if m.Action == "update" {
				a.Options.Upgrade = workflow.UpgradeOptions{Live: true, Targets: m.Targets}
				return a, a.push(RouteUpgrade)
			}
			a.Options.Why.Name = m.Targets[0].Name
			a.Options.Remove = workflow.RemoveOptions{Targets: m.Targets, Force: a.Force}
			return a, a.push(RouteRemove)
		}
		if m.Item.UnitID == "" {
			return a, nil
		}
		if m.Item.MultiCopy {
			a.Options.Why.Name = m.Item.ID
			a.Options.Why.All = true
			a.pendingAction = m.Action
			return a, a.push(RouteWhy)
		}
		switch m.Action {
		case "remove":
			a.Options.Why.Name = m.Item.ID
			a.Options.Remove = workflow.RemoveOptions{Unit: m.Item.UnitID}
			return a, a.push(RouteRemove)
		case "update":
			a.Options.Upgrade = workflow.UpgradeOptions{Live: true, Unit: m.Item.UnitID}
			return a, a.push(RouteUpgrade)
		}
		return a, nil
	case ListToggleMsg:
		switch m.Kind {
		case "deps":
			clear(a.list.Marked)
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
			a.Options.Why.All = true
			a.whyCursor = 0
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
	if a.writing || a.stage == "progress" {
		return a, nil
	}
	if a.stage == "force-required" {
		if Match(msg, "esc", "left") {
			a.stage = "checklist"
			a.hint = ""
		}
		if Match(msg, "q") {
			return a, tea.Quit
		}
		return a, nil
	}
	if a.stage == "trace-confirm" {
		if Match(msg, "enter") && !a.traceTooSmall() {
			a.Options.Why.TraceShell = true
			return a, a.loadWhy()
		}
		if Match(msg, "esc", "q") {
			a.stage = ""
		}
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
	if a.err != nil || a.stage == "loading" || a.stage == "why-loading" {
		return a, nil
	}
	if a.stage == "checklist" {
		if a.checklist.tooSmall() {
			return a, nil
		}
		a.hint = ""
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

			a.stage = "trace-confirm"
			return a, nil
		}
		return a, a.whyKey(msg)
	}
	return a, nil
}
func (a *App) updateInventory() {
	r := a.snapshot.Report
	a.list.Loading = false
	a.issues.Loading = false
	a.rebuildInstalledList()
	a.home.FindingsPreview = nil
	duplicates := 0
	for _, t := range r.Tools {
		if t.UnitCount > 1 {
			duplicates++
			if len(a.home.FindingsPreview) < 4 {
				a.home.FindingsPreview = append(a.home.FindingsPreview, fmt.Sprintf("%s · %d installations", t.Name, t.UnitCount))
			}
		}
	}
	for _, f := range r.Findings {
		if len(a.home.FindingsPreview) >= 4 {
			break
		}
		a.home.FindingsPreview = append(a.home.FindingsPreview, f.Kind+" · "+f.Path)
	}
	total := duplicates + len(r.Findings)
	if total > len(a.home.FindingsPreview) {
		a.home.FindingsPreview = append(a.home.FindingsPreview, fmt.Sprintf(report.TUIHomeMoreIssues, total-len(a.home.FindingsPreview)))
	}
	a.home.Badges = [4]string{fmt.Sprint(len(a.list.Items)), report.TUIBadgeCheckOnline, fmt.Sprint(duplicates), fmt.Sprint(len(r.Findings))}
	a.home.Status = fmt.Sprintf(report.TUIHeaderSummary, len(a.list.Items), duplicates, len(r.Findings))
	if r.ScanStatus == "partial" {
		a.home.Status = report.TUIBadgePartial + " · " + strings.Join(r.SkippedSources, ", ")
	}
	for _, rec := range a.snapshot.History {
		if rec.Status == "pending" {
			a.home.Status += " · Pending operation (H)"
			break
		}
	}
}

func pathState(c model.Copy, t model.Tool) string {
	switch {
	case c.ID != "" && c.ID == t.ActiveCopyID:
		return "First"
	case c.OnPath:
		return "Shadowed"
	default:
		return "Off"
	}
}
func (a *App) rebuildInstalledList() {
	type item struct {
		FilterItem
		used workflow.UsageStats
	}
	var items []item
	a.hiddenDeps = 0
	for _, t := range a.snapshot.Report.Tools {
		var primary *model.Copy
		for i := range t.Copies {
			c := &t.Copies[i]
			if !a.Options.List.All && (c.Level == "protected" || c.Channel == "system" || strings.HasPrefix(c.Path, "/sbin/") || strings.HasPrefix(c.Path, "/usr/sbin/")) {
				continue
			}
			if primary == nil || c.ID != "" && c.ID == t.ActiveCopyID {
				primary = c
			}
		}
		if primary == nil {
			continue
		}
		u := a.snapshot.Usage[t.Name]
		if !a.showDeps && strings.Contains(primary.ChannelEvidence, "installed_on_request=false") && u.Count == 0 && t.UnitCount <= 1 {
			a.hiddenDeps++
			continue
		}
		ver := "—"
		if primary.Version != nil {
			ver = *primary.Version
		}
		status := pathState(*primary, t)
		if t.UnitCount > 1 {
			status += fmt.Sprintf(" · %d installs", t.UnitCount)
		}
		used := formatLastUsed(u.LastUsed, u.Count)
		if u.Count == 0 {
			used = a.signals[primary.UnitID].Label()
			if primary.Running {
				used = "Running"
			}
		}
		src := sourceTab(primary.Channel)
		items = append(items, item{FilterItem: FilterItem{ID: t.Name, Title: t.Name + " " + src + " " + ver, Source: src, Kind: "tool", UnitID: primary.UnitID, MultiCopy: t.UnitCount > 1, ColTool: t.Name, ColSrc: src, ColVer: ver, ColUsed: used, ColStatus: status}, used: u})
	}
	sort.SliceStable(items, func(i, j int) bool {
		x, y := items[i], items[j]
		switch a.sortMode {
		case 1:
			if x.used.Count != y.used.Count {
				return x.used.Count > y.used.Count
			}
		case 2:
			if !x.used.LastUsed.Equal(y.used.LastUsed) {
				return x.used.LastUsed.After(y.used.LastUsed)
			}
		case 3:
			if x.MultiCopy != y.MultiCopy {
				return x.MultiCopy
			}
		}
		return strings.ToLower(x.ID) < strings.ToLower(y.ID)
	})
	a.list.Items = nil
	for _, v := range items {
		a.list.Items = append(a.list.Items, v.FilterItem)
	}
	if a.list.Cursor >= len(a.list.visible()) {
		a.list.Cursor = 0
	}
}

func formatLastUsed(t time.Time, count int) string {
	if count == 0 {
		return "Unknown"
	}
	if !t.IsZero() {
		return fmt.Sprintf("%s ×%d", strings.TrimSuffix(shortAgeAgo(time.Since(t)), " ago"), count)
	}
	return fmt.Sprintf("×%d", count)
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
func (a *App) traceTooSmall() bool {
	return a.width > 0 && a.width < 40 || a.height > 0 && a.height <= len(wrapLines([]string{report.TraceShellWarning}, a.width))
}
func (a *App) View() string {
	if a.err != nil {
		return report.SafeText(a.err.Error()) + "\nEsc Back · q Quit"
	}
	if a.stage == "force-required" {
		return "High-risk removal · no changes made\n" + a.hint + "\nEsc Review installation · q Quit"
	}
	if a.stage == "trace-confirm" {
		if a.traceTooSmall() {
			return "Resize to review shell trace · Esc Back"
		}
		return strings.Join(wrapLines([]string{report.TraceShellWarning}, a.width), "\n") + "\nEnter Run · Esc Cancel"
	}
	if a.stage == "why-loading" {
		return report.TUIScanning + " " + report.SafeText(a.Options.Why.Name)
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
			title = a.Theme.Primary.Render(report.TUITitleUpgrade) + " · Space to select\n"
		case RouteRemove:
			title = report.TUIMenuRemoveTitle + " · Space to select\n"
		case RouteFix:
			title = report.TUITitleFix + " · Space to select\n"
		case RouteUndo:
			title = a.Theme.Primary.Render(report.TUITitleUndo) + "\n"
		}
		if len(a.checklist.allRows()) == 0 {
			empty := report.TUINothingToFix
			if a.route == RouteUpgrade {
				empty = "No available updates reported for this selection."
				if a.Options.Upgrade.Unit != "" {
					empty += "\n" + report.SafeText(a.Options.Upgrade.Unit)
				}
			} else if a.route == RouteUndo {
				empty = report.TUINoUndoRecords
			}
			if a.route == RouteDuplicates {
				empty = "No multiple installations found."
			}
			if a.route == RoutePath {
				empty = "No PATH findings in this scan."
			}
			if a.snapshot.Report.ScanStatus == "partial" && a.route != RouteUndo {
				empty = "Partial scan · results incomplete"
			}
			if a.route == RouteRemove {
				empty = "No matching installation found."
			}
			return title + empty + "\n" + RenderHelpBar(a.Theme, a.width, report.TUIKeyBack, report.TUIKeyQuit)
		}
		if a.checklist.tooSmall() {
			return title + "Enlarge window to review · Esc Back"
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
		sortNames := []string{"name", "history count", "last dated", "multiple"}
		meta := fmt.Sprintf("  %d items · sort: %s", len(a.list.Items), sortNames[a.sortMode%4])
		if a.hiddenDeps > 0 {
			meta = fmt.Sprintf("  %d items (%d libs hidden) · sort: %s", len(a.list.Items), a.hiddenDeps, sortNames[a.sortMode%4])
		}
		return fit(a.Theme.Primary.Render(report.TUITitleBrowse)+a.Theme.Muted.Render(meta), a.width, 1) + "\n" + a.list.View()
	case RouteRemove:
		return report.TUITitleRemovePicker + "\n" + a.list.View()
	case RouteWhy:
		if a.Options.Why.Name == "" {
			return report.TUITitleWhyPicker + "\n" + a.list.View()
		}
		return a.whyView()
	}
	return report.TUIScanning
}
