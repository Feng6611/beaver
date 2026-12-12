package report

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Feng6611/beaver/internal/model"
)

// TextOptions controls presentation only, never scan facts or JSON views.
type TextOptions struct {
	All, Verbose bool
	Home         string
}
type textRenderer struct {
	strings.Builder
	TextOptions
	width int
	color bool
}

func writeText(w io.Writer, r model.Report, command string, opts TextOptions) error {
	width, err := strconv.Atoi(os.Getenv("COLUMNS"))
	if err != nil || width <= 0 {
		width = 100
	}
	if opts.Home == "" {
		opts.Home, _ = os.UserHomeDir()
	}
	info, statErr := os.Stdout.Stat()
	color := false
	if statErr == nil {
		color = textColor(info.Mode(), w == os.Stdout)
	}
	p := &textRenderer{TextOptions: opts, width: width, color: color}
	switch command {
	case "why":
		p.why(r)
	case "doctor":
		p.doctor(r)
	case "list":
		p.list(r)
	case "fix":
		p.plan(r)
	case "clean":
		p.cleanPlan(r)
	}
	_, err = io.WriteString(w, p.String())
	return err
}
func textColor(mode os.FileMode, stdout bool) bool {
	_, noColor := os.LookupEnv("NO_COLOR")
	return stdout && mode&os.ModeCharDevice != 0 && !noColor
}

func count(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf(one, n)
	}
	return fmt.Sprintf(many, n)
}
func (p *textRenderer) style(s, code string) string {
	if !p.color {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}
func (p *textRenderer) home(s string) string {
	s = clean(s)
	if p.Home != "" && p.Home != "/" {
		s = strings.ReplaceAll(s, p.Home+"/", "~/")
		if s == p.Home {
			s = "~"
		}
	}
	return s
}
func middle(s string, width int) string {
	r := []rune(s)
	if len(r) <= width {
		return s
	}
	if width < 3 {
		return "…"
	}
	left := (width - 1) / 2
	return string(r[:left]) + "…" + string(r[len(r)-(width-1-left):])
}
func (p *textRenderer) path(s string, budget int) string {
	s = p.home(s)
	if p.All {
		return s
	}
	return middle(s, max(3, budget))
}
func channel(s string) string {
	switch s {
	case "brew-formula":
		return ChannelBrew
	case "brew-cask":
		return ChannelCask
	case "npm-global":
		return ChannelNpm
	case "nvm-node":
		return ChannelNvm
	case "mas":
		return ChannelMAS
	case "app-bundled":
		return ChannelAppBundled
	case "pip-script":
		return ChannelPipScript
	case "pkg":
		return ChannelPkg
	case "manual":
		return ChannelManual
	case "system":
		return ChannelSystem
	}
	return UnknownVersion
}
func version(c model.Copy) string {
	if c.Version == nil {
		return UnknownVersion
	}
	return clean(*c.Version)
}
func limited(items []string) string {
	n := len(items)
	if n > 3 {
		items = items[:3]
	}
	s := clean(strings.Join(items, ", "))
	if n > 3 {
		s += fmt.Sprintf(" +%d", n-3)
	}
	return s
}
func (p *textRenderer) title(left, right string, r model.Report) {
	if r.ScanStatus == "partial" {
		right += " · " + PartialBadge
	}
	fmt.Fprintf(p, "%s  %s\n", pad(left, max(utf8.RuneCountInString(left), p.width-2-utf8.RuneCountInString(right))), right)
}
func (p *textRenderer) skipped(r model.Report) {
	if len(r.SkippedSources) > 0 {
		fmt.Fprintf(p, "  %s%s\n", SkippedPrefix, p.home(limited(r.SkippedSources)))
	}
}
func copyMark(c model.Copy) (string, string) {
	if c.Level == "protected" || c.Level == "app-bundled" {
		return "◆", "2"
	}
	if c.Resolution == "active" {
		return "●", "1"
	}
	if c.Resolution == "shadowed" {
		return "○", ""
	}
	return "·", "2"
}
func (p *textRenderer) copy(c model.Copy, evidence bool) {
	mark, style := copyMark(c)
	level := LevelNames[c.Level]
	ch := channel(c.Channel)
	// Channel and level columns have fixed widths across tools and commands.
	chWidth := channelWidth()
	tail := fmt.Sprintf("  %-12s  %-*s  %-11s", version(c), chWidth, ch, level)
	if c.Running {
		tail += "  " + RunningBadge
	}
	unitText := ""
	if evidence && c.UnitID != "" {
		unitText = "  " + fmt.Sprintf(TODO_UnitID, clean(c.UnitID))
	}
	pathWidth := max(3, p.width-4-(2+12+2+chWidth+2+11+2+utf8.RuneCountInString(RunningBadge))-utf8.RuneCountInString(unitText))
	path := p.path(c.Path, pathWidth)
	line := fmt.Sprintf("  %s %s%s", mark, pad(path, pathWidth), tail)
	if c.Level == "review" && style == "" {
		style = "33"
	}
	if c.Level == "removable" && style == "" {
		style = "32"
	}
	line += unitText
	fmt.Fprintln(p, p.style(strings.TrimRight(line, " "), style))
	if !evidence {
		return
	}
	lines := []string{}
	if len(c.TakesWithIt) > 0 {
		lines = append(lines, TakesWithItLabel+": "+limited(p.textImpacts(c.TakesWithIt)))
	}
	dependents := []string{}
	for _, ref := range c.References {
		if ref.Kind == "brew-dependent" {
			dependents = append(dependents, ref.Location)
		}
	}
	if len(dependents) > 0 {
		lines = append(lines, BrewDependents+" "+limited(dependents))
	}
	for _, ref := range c.References {
		if ref.Kind == "brew-dependent" {
			continue
		}
		label := ReasonReferenced
		switch ref.Kind {
		case "launchd", "launch-agent":
			label = RefLaunchAgent
		case "version-file", "project-version", "version-selector":
			label = RefVersionFile
		}
		if strings.Contains(ref.Location, "/LaunchAgents/") {
			label = RefLaunchAgent
		}
		lines = append(lines, label+" "+p.path(ref.Location, p.width-8-utf8.RuneCountInString(label)))
	}
	for _, line := range lines[:min(3, len(lines))] {
		fmt.Fprintln(p, p.style("    ↳ "+p.home(line), "2"))
	}
}
func pad(s string, n int) string { return s + strings.Repeat(" ", max(0, n-utf8.RuneCountInString(s))) }
func channelWidth() int {
	n := 0
	for _, s := range []string{"brew-formula", "brew-cask", "npm-global", "nvm-node", "mas", "app-bundled", "pip-script", "pkg", "manual", "system", "unknown"} {
		n = max(n, utf8.RuneCountInString(channel(s)))
	}
	return n
}
func sortedTools(r model.Report) []model.Tool {
	out := append([]model.Tool(nil), r.Tools...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
func sortedCopies(t model.Tool) []model.Copy {
	out := append([]model.Copy(nil), t.Copies...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.OnPath != b.OnPath {
			return a.OnPath
		}
		if a.OnPath && a.PathIndex != b.PathIndex {
			return a.PathIndex < b.PathIndex
		}
		if (a.Resolution == "active") != (b.Resolution == "active") {
			return a.Resolution == "active"
		}
		return a.Path < b.Path
	})
	return out
}
func (p *textRenderer) why(r model.Report) {
	for _, t := range sortedTools(r) {
		p.title(WhyTitle+" "+clean(t.Name), count(len(t.Copies), SummaryCopiesSingular, SummaryCopiesPlural)+" · "+count(model.ProviderCount(t), SummaryUnitsSingular, SummaryUnitsPlural), r)
		fmt.Fprintln(p)
		folded := 0
		for _, c := range sortedCopies(t) {
			if !p.All && (c.Level == "app-bundled" || !c.OnPath) {
				folded++
				continue
			}
			p.copy(c, true)
		}
		if folded > 0 {
			fmt.Fprintf(p, "  · %s  (%s)\n", fmt.Sprintf(OtherContextsCount, folded), HintAll)
		}
		seen := map[string]bool{}
		first := true
		staticSources := false
		for _, c := range sortedCopies(t) {
			if !c.OnPath || c.PathSource == "" || c.PathSource == "unknown" {
				continue
			}
			dir := filepath.Dir(c.Path)
			if seen[dir] {
				continue
			}
			seen[dir] = true
			if first {
				fmt.Fprintf(p, "\n  %s\n", PathSectionTitle)
				first = false
			}
			source, static := p.pathSources([]string{c.PathSource})
			staticSources = staticSources || static
			if source == "" {
				source = c.PathSource
			}
			fmt.Fprintf(p, "    %s  %s\n", p.path(dir, max(40, p.width/2)), source)
		}
		if staticSources {
			fmt.Fprintf(p, "    %s\n", StaticPathFootnote)
		}
	}
	fmt.Fprintf(p, "\n  %s\n", NotCheckedLine)
	p.skipped(r)
	if len(r.Tools) > 0 {
		fmt.Fprintf(p, "  %s  %s\n", NextStepPrefix, fmt.Sprintf(NextPlanCommand, clean(r.Tools[0].Name)))
	}
}
func unitLevels(r model.Report, t model.Tool) (review, removable, kept int) {
	seen := map[string]bool{}
	for _, c := range t.Copies {
		if seen[c.UnitID] {
			continue
		}
		seen[c.UnitID] = true
		a := r.UnitAssessments[c.UnitID]
		switch {
		case a.Protected:
			kept++
		case a.InPlan && a.KeptReason == "" && a.Action != nil && a.Action.Command != "":
			removable++
		case a.InPlan && a.KeptReason == "":
			review++
		}
	}
	return
}
func (p *textRenderer) toolRow(r model.Report, t model.Tool, nameWidth int) {
	active := UnknownVersion
	mark, style := "·", "2"
	for _, c := range t.Copies {
		if c.Resolution == "active" {
			active = channel(c.Channel) + " " + version(c)
			mark, style = "●", "1"
			break
		}
	}
	a, b, c := unitLevels(r, t)
	fmt.Fprintf(p, "    %s  %-8s  %s", pad(clean(t.Name), nameWidth), count(model.ProviderCount(t), SummaryUnitsSingular, SummaryUnitsPlural), p.style(mark+" "+pad(active, channelWidth()+13), style))
	if a > 0 {
		fmt.Fprint(p, "  "+p.style("! "+fmt.Sprintf(NeedsDecisionCount, a), "33"))
	}
	if b > 0 {
		fmt.Fprint(p, "  "+p.style("✓ "+fmt.Sprintf(CanTidyCount, b), "32"))
	}
	if c > 0 {
		fmt.Fprintf(p, "  %s", p.style(fmt.Sprintf("◆ %d", c), "2"))
	}
	fmt.Fprintln(p)
}
func (p *textRenderer) multi(r model.Report, title string, severity bool) int {
	tools, hidden := attentionTools(r, p.All)
	n := 0
	for _, t := range tools {
		n = max(n, utf8.RuneCountInString(t.Name))
	}
	if len(tools) > 0 || hidden > 0 {
		fmt.Fprintf(p, "\n  %s\n", title)
		for _, t := range tools {
			p.toolRow(r, t, n)
		}
		if hidden > 0 {
			fmt.Fprintf(p, "    · %s  (%s)\n", fmt.Sprintf(CollapsedUnitsCount, hidden), HintAll)
		}
	}
	return len(tools)
}
func (p *textRenderer) list(r model.Report) {
	p.title(ListTitle, count(len(r.Tools), SummaryToolsSingular, SummaryToolsPlural)+" · "+SummarySources, r)
	fmt.Fprintf(p, "\n  %s\n    ", SectionSources)
	keys := []string{}
	for k := range r.SourceCounts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for i, k := range keys {
		if i > 0 {
			fmt.Fprint(p, " · ")
		}
		fmt.Fprintf(p, "%s %d", channel(k), r.SourceCounts[k])
	}
	fmt.Fprintln(p)
	for _, t := range sortedTools(r) {
		copies := sortedCopies(t)
		if len(copies) == 0 {
			continue
		}
		fmt.Fprintf(p, "\n  %s", clean(t.Name))
		if len(copies) > 1 {
			fmt.Fprintf(p, "  "+TODO_ListCopies, len(copies))
		}
		fmt.Fprintln(p)
		if p.All {
			for _, c := range copies {
				p.copy(c, false)
			}
		} else {
			p.copy(copies[0], false)
		}
	}
	p.skipped(r)
}

type pathFinding struct {
	model.Finding
	count      int
	duplicates int
	sources    []string
}

func pathFindings(r model.Report, verbose bool) ([]pathFinding, int) {
	out := []pathFinding{}
	indexes := map[string]int{}
	hidden := map[string]bool{}
	if !verbose {
		for _, f := range r.Findings {
			if f.Kind == "path-missing-dir" && (f.Source == "/etc/paths" || strings.HasPrefix(f.Source, "/etc/paths:") || strings.HasPrefix(f.Source, "/etc/paths.d/")) {
				hidden[f.Path] = true
			}
		}
	}
	for _, f := range r.Findings {
		if !strings.HasPrefix(f.Kind, "path-") {
			continue
		}
		if hidden[f.Path] && (f.Kind == "path-missing-dir" || f.Kind == "path-duplicate") {
			continue
		}

		key := f.Kind + "\x00" + f.Path
		if f.Kind == "path-duplicate" || f.Kind == "path-missing-dir" || f.Kind == "path-not-a-dir" {
			key = "invalid\x00" + f.Path
		}
		idx, ok := indexes[key]
		if !ok {
			idx = len(out)
			indexes[key] = idx
			out = append(out, pathFinding{Finding: f})
		}
		out[idx].count++
		if f.Kind == "path-duplicate" {
			out[idx].duplicates++
		} else if out[idx].Kind == "path-duplicate" {
			out[idx].Kind = f.Kind
		}
		out[idx].sources = append(out[idx].sources, f.SourceLocations...)
		out[idx].sources = append(out[idx].sources, f.Source)
	}
	return out, len(hidden)
}
func (p *textRenderer) doctor(r model.Report) {
	findings, hidden := pathFindings(r, p.Verbose)
	blocked := []string{}
	seenBlocked := map[string]bool{}
	for _, f := range r.Findings {
		if (f.Kind == "tap-untrusted" || f.Kind == "untrusted-tap") && !seenBlocked[f.Path] {
			seenBlocked[f.Path] = true
			blocked = append(blocked, clean(f.Path))
		}
	}
	sort.Strings(blocked)
	issues := len(findings) + len(blocked)
	for _, t := range r.Tools {
		if model.ProviderCount(t) > 1 {
			issues++
		}
	}
	if issues == 0 && hidden == 0 && len(r.PathRestartPending) == 0 && r.ScanStatus != "partial" {
		fmt.Fprintln(p, DoctorAllClear)
		fmt.Fprintln(p, TODO_OverviewEmpty)
		return
	}
	p.title(TODO_OverviewTitle, count(issues, SummaryIssuesSingular, SummaryIssuesPlural)+" · "+fmt.Sprintf(SummaryScanned, len(r.Tools)), r)
	p.multi(r, SectionDuplicates, true)
	if len(findings) > 0 || hidden > 0 || len(r.PathRestartPending) > 0 {
		fmt.Fprintf(p, "\n  %s\n", SectionPath)
	}
	staticSources := false
	brokenGroups := map[string][]pathFinding{}
	for _, f := range findings {
		if strings.HasPrefix(f.Kind, "path-broken-") {
			key := LinkTargetGroup(f.Source)
			brokenGroups[key] = append(brokenGroups[key], f)
			continue
		}
		label := UnknownVersion
		mark, style := "!", "33"
		switch f.Kind {
		case "path-duplicate":
			label = PathDuplicate
		case "path-missing-dir":
			label = MissingPath
		case "path-broken-link":
			label = TODO_CleanBroken
		case "path-broken-brew":
			label = TODO_CleanBrew
		case "path-broken-npm":
			label = fmt.Sprintf(TODO_CleanNPM, p.home(ActionCommand([]string{"npm", "--prefix", f.ManagerPrefix, "uninstall", "--global", f.Owner})))
		case "path-not-a-dir":
			label = PathNotADir
		case "path-inherited":
			label = PathInherited
			mark, style = "·", "2"
		case "path-not-in-current-session":
			label = PathNotCurrentSession
			mark, style = "·", "2"
		}
		suffix := ""
		if f.duplicates > 0 {
			if f.Kind != "path-duplicate" {
				suffix = " · " + PathDuplicate
			}
			suffix += fmt.Sprintf(" ×%d", f.duplicates+1)
		}
		sources, static := p.pathSources(f.sources)
		staticSources = staticSources || static
		if sources != "" {
			suffix += "  " + sources
		}

		fmt.Fprintln(p, p.style(fmt.Sprintf("    %s %s  %s%s", mark, p.path(f.Path, max(40, p.width-10-utf8.RuneCountInString(label+suffix))), label, suffix), style))
	}
	if len(brokenGroups) > 0 {
		keys := make([]string, 0, len(brokenGroups))
		for key := range brokenGroups {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			group := brokenGroups[key]
			fmt.Fprintf(p, "    ! %s\n", fmt.Sprintf(TODO_CleanLinkGroup, p.home(key), len(group)))
			if p.Verbose {
				for _, f := range group {
					fmt.Fprintf(p, "      ↳ %s\n", p.home(f.Path))
				}
			}
		}
	}
	for _, dir := range r.PathRestartPending {
		path := p.path(dir, max(40, p.width-10-utf8.RuneCountInString(FixedNeedsNewShell)))
		fmt.Fprintln(p, p.style(fmt.Sprintf("    · %s  %s", path, FixedNeedsNewShell), "2"))
	}
	if staticSources {
		fmt.Fprintf(p, "    %s\n", StaticPathFootnote)
	}
	if hidden > 0 {
		fmt.Fprintf(p, "    · %s  (%s)\n", fmt.Sprintf(SystemMissingPathsCount, hidden), HintVerbose)
	}
	if len(blocked) > 0 {
		fmt.Fprintf(p, "\n  %s\n    %s\n", SectionUpdatesBlocked, p.style("! "+limited(blocked)+"  "+TapUntrusted, "33"))
	}
	p.skipped(r)
	if issues > 0 {
		fmt.Fprintf(p, "\n  %s  %s\n", NextStepPrefix, NextDoctorCommands)
	}
}
func (p *textRenderer) plan(r model.Report) {
	p.title(PlanTitle, PlanNoteNoExecution, r)
	n := 0
	for _, group := range []struct{ kind, title string }{{"trash-path", TODO_FixLinks}, {"rc-disable-line", TODO_FixPath}, {"uninstall-unit", TODO_FixUnits}} {
		hasItems := false
		for _, a := range r.Actions {
			if a.Action == group.kind {
				hasItems = true
				break
			}
		}
		if !hasItems {
			continue
		}
		fmt.Fprintf(p, "\n  ✓ %s\n", group.title)
		if group.kind == "trash-path" {
			groups := map[string][]model.Action{}
			keys := []string{}
			for _, a := range r.Actions {
				if a.Action != "trash-path" {
					continue
				}
				key := a.LinkGroup
				if key == "" {
					key = filepath.Dir(a.Path)
				}
				if _, ok := groups[key]; !ok {
					keys = append(keys, key)
				}
				groups[key] = append(groups[key], a)
			}
			sort.Strings(keys)
			for _, key := range keys {
				n++
				fmt.Fprintf(p, "    %d  %s\n", n, fmt.Sprintf(TODO_CleanLinkGroup, p.home(key), len(groups[key])))
				if p.Verbose {
					for _, a := range groups[key] {
						fmt.Fprintf(p, "       ↳ %s\n", p.home(a.Path))
					}
				}
			}
			continue
		}
		for _, a := range r.Actions {
			if a.Action != group.kind {
				continue
			}
			n++
			label := p.home(a.Command)
			if a.Action == "rc-disable-line" {
				label = fmt.Sprintf(TODO_FixRCAction, p.home(a.Path), a.Edit.Line)
			}
			fmt.Fprintf(p, "    %d  %s\n", n, label)
		}
	}
	for _, a := range r.UnitAssessments {
		if a.NeedsDecision || a.Active {
			fmt.Fprintf(p, "\n  · %s\n", TODO_FixReview)
			break
		}
	}
	p.skipped(r)
}

func (p *textRenderer) actionEvidence(r model.Report, a model.Action) {
	if len(a.Copies) > 0 {
		c := a.Copies[0]
		name := clean(c.Name)
		for _, t := range r.Tools {
			for _, copy := range t.Copies {
				if copy.ID == c.ID || (copy.Path == c.Path && copy.UnitID == a.UnitID) {
					name = clean(t.Name) + " " + version(copy)
				}
			}
		}
		fmt.Fprintf(p, "       ↳ %s · %s\n", name, p.path(c.Path, p.width-12-utf8.RuneCountInString(name)))
	} else if a.Path != "" {
		fmt.Fprintf(p, "       ↳ %s\n", p.path(a.Path, p.width-9))
	}
}
func (p *textRenderer) decision(r model.Report, a model.Action) {
	name := a.UnitID
	if len(a.Copies) > 0 && a.Copies[0].Name != "" {
		name = a.Copies[0].Name
	}
	for _, u := range r.Units {
		if u.ID == a.UnitID {
			name = primaryLabel(r, u, name)
			break
		}
	}
	reason := p.decisionReason(r, a)
	fmt.Fprintf(p, "    %s %s  %s\n", clean(name), p.path(a.Path, p.width/3), p.home(reason))
}

var packageImpact = regexp.MustCompile(`^(.*): ([0-9]+) entries \(not unit count\)$`)

// The stored impact evidence remains untouched for JSON consumers.
func (p *textRenderer) textImpacts(impacts []string) []string {
	out := make([]string, 0, len(impacts))
	for _, impact := range impacts {
		parts := packageImpact.FindStringSubmatch(impact)
		if len(parts) == 3 {
			location := parts[1]
			if i := strings.LastIndex(location, "/lib/python"); i >= 0 {
				location = location[:i]
			}
			impact = parts[2] + " " + PipPackages + " (" + p.home(location) + ")"
		}
		out = append(out, impact)
	}
	return out
}

func (p *textRenderer) cleanPlan(r model.Report) {
	p.title(TODO_CleanTitle, fmt.Sprintf(TODO_CleanSummary, len(r.Actions)), r)
	groups := map[string][]model.Finding{}
	var managed, missing []model.Finding
	system := map[string]model.Finding{}
	for _, f := range r.Findings {
		switch f.Kind {
		case "path-broken-link":
			group := LinkTargetGroup(f.Source)
			groups[group] = append(groups[group], f)
		case "path-broken-brew", "path-broken-npm":
			managed = append(managed, f)
		case "path-missing-dir":
			if strings.HasPrefix(f.Source, "/etc/paths:") || strings.HasPrefix(f.Source, "/etc/paths.d/") {
				system[f.Path] = f
			} else {
				missing = append(missing, f)
			}
		}
	}
	if len(groups) > 0 {
		fmt.Fprintf(p, "\n  ✓ %s\n", TODO_CleanLinks)
		keys := make([]string, 0, len(groups))
		for key := range groups {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			items := groups[key]
			fmt.Fprintf(p, "    %s\n", fmt.Sprintf(TODO_CleanLinkGroup, p.home(key), len(items)))
			if p.Verbose {
				for _, f := range items {
					fmt.Fprintf(p, "      ↳ %s\n", p.home(f.Path))
				}
			}
		}
	}
	var rc []model.Action
	for _, a := range r.Actions {
		if a.Action == "rc-disable-line" {
			rc = append(rc, a)
		}
	}
	if len(rc) > 0 {
		fmt.Fprintf(p, "\n  ! %s\n", TODO_CleanRC)
		for _, a := range rc {
			fmt.Fprintf(p, "    %s:%d  %s\n", p.home(a.Path), a.Edit.Line, p.home(a.Edit.Directory))
		}
	}
	if len(missing) > 0 {
		fmt.Fprintf(p, "\n  · %s\n", TODO_CleanUnknown)
		seen := map[string]bool{}
		for _, f := range missing {
			if !seen[f.Path] {
				fmt.Fprintf(p, "    %s  %s\n", p.home(f.Path), TODO_CleanMissing)
				seen[f.Path] = true
			}
		}
	}
	if len(managed) > 0 {
		fmt.Fprintf(p, "\n  ◆ %s\n", TODO_CleanManaged)
		for _, f := range managed {
			label := TODO_CleanBrew
			if f.Kind == "path-broken-npm" {
				label = fmt.Sprintf(TODO_CleanNPM, p.home(ActionCommand([]string{"npm", "--prefix", f.ManagerPrefix, "uninstall", "--global", f.Owner})))
			}
			fmt.Fprintf(p, "    %s  %s\n", p.home(f.Path), label)
		}
	}
	if len(system) > 0 {
		fmt.Fprintf(p, "\n  ◆ %s\n", fmt.Sprintf(TODO_CleanSystem, len(system)))
		if p.Verbose {
			keys := make([]string, 0, len(system))
			for key := range system {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				f := system[key]
				fmt.Fprintf(p, "    %s  %s\n", p.home(f.Path), clean(f.Source))
			}
		}
	}
	p.skipped(r)
}

func LinkTargetGroup(target string) string {
	if i := strings.Index(target, ".app/"); i >= 0 {
		return target[:i+4]
	}
	return filepath.Dir(target)
}
