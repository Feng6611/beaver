// Package scan collects facts through injected filesystem and runner interfaces.
package scan

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"github.com/Feng6611/muster/internal/model"
	messages "github.com/Feng6611/muster/internal/report"
	"github.com/Feng6611/muster/internal/rules"
	"github.com/Feng6611/muster/internal/run"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Config struct {
	FS         FS
	Runner     run.Runner
	Home, Path string
	Why        string
	TraceShell bool
	Profile    func(string, time.Duration)
}
type Scanner struct {
	reportMu    sync.Mutex
	pkgMu       sync.Mutex
	fileCache   sync.Map
	visitedBins map[string]bool
	Config
	report       model.Report
	dirs         []string
	sources      map[string]string
	configs      map[string]string
	processes    map[string][]int
	copies       map[string]map[string]bool
	tools        map[string]*model.Tool
	brewPrefix   string
	casks        map[string]bool
	uses         map[string][]string
	pathNames    map[string]bool
	definingPATH bool
	pkgReceipts  map[string]map[string]string
	accessMu     sync.Mutex
	denied       map[string]bool
	unavailable  map[string]bool
	excluded     map[string]bool
}

func Scan(c Config) model.Report {
	s := &Scanner{Config: c, report: model.Report{Schema: 1, ScanStatus: "complete", SkippedSources: []string{}, Tools: []model.Tool{}, Findings: []model.Finding{}, SourceCounts: map[string]int{}, LevelCounts: map[string]int{}, OtherContexts: []string{}, Notes: []string{messages.HashNotice, messages.ReferenceCaution, messages.DiscoveryScope}, Actions: []model.Action{}, UntrustedText: []string{}}, sources: map[string]string{}, configs: map[string]string{}, processes: map[string][]int{}, copies: map[string]map[string]bool{}, tools: map[string]*model.Tool{}, casks: map[string]bool{}, uses: map[string][]string{}}
	mark := time.Now()
	stage := func(name string) {
		now := time.Now()
		if c.Profile != nil {
			c.Profile(name, now.Sub(mark))
		}
		mark = now
	}
	s.pathNames = map[string]bool{}
	s.pkgReceipts = map[string]map[string]string{}
	s.loadConfigs()
	for p := range s.configs {
		s.report.ReferencesChecked = append(s.report.ReferencesChecked, p)
	}
	sort.Strings(s.report.ReferencesChecked)
	s.report.ReferencesChecked = append(s.report.ReferencesChecked, "LaunchAgents/*.plist", messages.CheckedShebangs, messages.CheckedProjects)
	s.report.ReferencesNotChecked = []string{messages.UncheckedAppPaths, messages.UncheckedVenvs, messages.UncheckedProjects, messages.UncheckedCrontab}
	stage("reference_inventory")
	s.shell()
	s.dirs = filepath.SplitList(s.Path)
	s.pathFacts()
	stage("shell_path")
	ps := s.command("ps", "ps", "-axo", "pid=,comm=")
	for _, line := range strings.Split(ps, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		pid, _ := strconv.Atoi(f[0])
		p := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), f[0]))
		s.processes[p] = append(s.processes[p], pid)
	}
	s.report.OtherContexts = append(s.report.OtherContexts, messages.LaunchdPathPrefix+strings.TrimSpace(s.command(messages.LaunchdSource, "launchctl", "getenv", "PATH")), messages.ContextsNotice)
	s.brewPrefix = "/opt/homebrew"
	if s.exists("/opt/homebrew/bin/brew") || s.exists("/usr/local/bin/brew") {
		brew := "/opt/homebrew/bin/brew"
		if !s.exists(brew) {
			brew = "/usr/local/bin/brew"
		}
		if p := strings.TrimSpace(s.command(messages.BrewPrefixSource, brew, "--prefix")); strings.HasPrefix(p, "/") {
			s.brewPrefix = p
		}
		for _, v := range strings.Fields(s.command(messages.BrewCasksSource, brew, "list", "--cask")) {
			s.casks[v] = true
		}
	}
	stage("manager_inventory")
	// Discover PATH entries, alternate nvm versions, Framework executables and casks.
	s.definingPATH = true
	for _, d := range s.dirs {
		s.bin(d)
	}
	s.definingPATH = false
	for _, pattern := range []string{s.Home + "/.nvm/versions/node/*/bin", "/Library/Frameworks/Python.framework/Versions/*/bin", s.brewPrefix + "/Cellar/*/*/bin", s.brewPrefix + "/Caskroom/*/*"} {
		paths, e := s.FS.Glob(pattern)
		s.accessError(pattern, e)
		for _, p := range paths {
			if strings.Contains(p, "/Caskroom/") {
				if s.Why == "" {
					continue
				}
				s.walk(p, 3, false)
			} else {
				s.bin(p)
			}
		}
	}
	// Only why searches application trees, and only for PATH-defined names.
	if s.Why != "" && s.pathNames[s.Why] {
		for _, root := range []string{"/Applications", s.Home + "/Applications", s.Home + "/Library/Application Support"} {
			s.walk(root, 9, true)
		}
		for p := range s.processes {
			if s.embedded(p) && s.pathNames[filepath.Base(p)] && s.executableHeader(p) {
				s.add(p)
			}
		}
	}
	s.classifyCopies()
	stage("discovery_metadata")
	s.collectBrewUses()
	stage("brew_references")
	names := []string{}
	for n := range s.tools {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		t := s.tools[n]
		sort.Slice(t.Copies, func(i, j int) bool {
			a, b := t.Copies[i], t.Copies[j]
			if a.OnPath != b.OnPath {
				return a.OnPath
			}
			if a.PathIndex != b.PathIndex {
				return a.PathIndex < b.PathIndex
			}
			return a.Path < b.Path
		})
		canonical := map[string]string{}
		// Prefer the physical executable as same_file_as target.
		for i := range t.Copies {
			c := &t.Copies[i]
			c.ID = fmt.Sprintf("%s#%d", n, i+1)
			if c.Path == c.RealPath {
				canonical[c.RealPath] = c.ID
			}
		}
		for i := range t.Copies {
			c := &t.Copies[i]
			if canonical[c.RealPath] == "" {
				canonical[c.RealPath] = c.ID
			}
			if canonical[c.RealPath] != c.ID {
				c.SameFileAs = canonical[c.RealPath]
			}
			if c.OnPath && t.ActiveCopyID == "" {
				c.Resolution = "active"
				t.ActiveCopyID = c.ID
			}
			s.references(c)
			c.Level, c.LevelReasons = rules.Classify(*c)
			s.report.SourceCounts[c.Channel]++
		}
		if s.Why != "" {
			t.Notes = append(t.Notes, messages.ShellResolutionNotice)
			for _, body := range s.configs {
				for _, line := range strings.Split(body, "\n") {
					if strings.HasPrefix(strings.TrimSpace(line), "alias "+n+"=") {
						t.Notes = append(t.Notes, messages.StaticAliasNotice)
					}
				}
			}

		}
		s.report.Tools = append(s.report.Tools, *t)
	}
	if s.Why != "" && len(s.report.Tools) == 0 {
		s.report.Notes = append(s.report.Notes, messages.NoExecutablePrefix+s.Why+messages.NoExecutableSuffix)
	}
	stage("classification_references")
	synchronizeCopies(&s.report)
	for _, t := range s.report.Tools {
		for _, c := range t.Copies {
			s.report.LevelCounts[c.Level]++
		}
	}
	buildInstallUnits(&s.report)
	s.finalizeCoverage()
	sort.Strings(s.report.SkippedSources)
	stage("synchronization")
	return s.report
}
func (s *Scanner) partial(reason string) {
	s.reportMu.Lock()
	defer s.reportMu.Unlock()
	for _, v := range s.report.SkippedSources {
		if v == reason {
			return
		}
	}
	s.report.ScanStatus = "partial"
	s.report.SkippedSources = append(s.report.SkippedSources, reason)
}
func (s *Scanner) command(source, n string, a ...string) string {
	r := s.Runner.Run(n, a...)
	if r.TimedOut {
		s.partial(source + messages.TimeoutSuffix)
		return ""
	}
	if r.Err != nil {
		s.partial(source + messages.CommandFailedSuffix)
		return ""
	}
	return r.Stdout
}
func (s *Scanner) exists(p string) bool { _, e := s.FS.Stat(p); s.accessError(p, e); return e == nil }

type cachedRead struct {
	once sync.Once
	text string
}

func (s *Scanner) read(p string) string {
	cell, _ := s.fileCache.LoadOrStore(p, &cachedRead{})
	cached := cell.(*cachedRead)
	cached.once.Do(func() { b, e := s.FS.ReadFile(p); s.accessError(p, e); cached.text = string(b) })
	return cached.text
}

func (s *Scanner) bin(p string) {
	p = filepath.Clean(p)
	if s.visitedBins == nil {
		s.visitedBins = map[string]bool{}
	}
	if s.visitedBins[p] {
		return
	}
	s.visitedBins[p] = true
	if info, e := s.FS.Stat(p); e == nil && !info.IsDir() {
		return
	}
	entries, e := s.FS.ReadDir(p)
	if e != nil {
		if !os.IsNotExist(e) {
			s.accessError(p, e)
		}
		return
	}
	for _, v := range entries {
		if !v.IsDir() {
			s.add(filepath.Join(p, v.Name()))
		}
	}
}
func (s *Scanner) walk(p string, depth int, app bool) {
	if s.skipPrivacy(p) {
		return
	}
	if depth < 0 {
		return
	}
	es, e := s.FS.ReadDir(p)
	if e != nil {
		if !os.IsNotExist(e) {
			s.accessError(p, e)
		}
		return
	}
	for _, v := range es {
		q := filepath.Join(p, v.Name())
		if v.IsDir() {
			if v.Name() == "node_modules" || v.Name() == ".git" {
				continue
			}
			s.walk(q, depth-1, app)
		} else if s.pathNames[v.Name()] && (!s.embedded(q) || s.executableHeader(q)) {
			s.add(q)
		}
	}
}
func (s *Scanner) add(p string) {
	name := filepath.Base(p)
	if s.Why != "" && name != s.Why {
		return
	}
	if !s.definingPATH && !s.pathNames[name] {
		return
	}
	info, e := s.FS.Stat(p)
	s.accessError(p, e)
	if e != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return
	}
	if s.embedded(p) && !s.executableHeader(p) {
		return
	}
	if s.definingPATH {
		s.pathNames[name] = true
	}
	if s.copies[name] == nil {
		s.copies[name] = map[string]bool{}
	}
	if s.copies[name][p] {
		return
	}
	s.copies[name][p] = true
	real, e := s.FS.EvalSymlinks(p)
	if e != nil {
		s.accessError(p, e)
		return
	}
	c := model.Copy{Path: p, RealPath: real, PathIndex: -1, PathSource: "unknown", Channel: "manual", ChannelEvidence: messages.ManualEvidence, UpdateBy: "unknown", Resolution: "not-on-path", RunningPIDs: []int{}, References: []model.Reference{}, TakesWithIt: []string{}}
	for i, d := range s.dirs {
		if filepath.Clean(d) == filepath.Dir(p) {
			c.OnPath = true
			c.PathIndex = i
			c.Resolution = "shadowed"
			c.PathSource = s.sources[d]
			if c.PathSource == "" {
				c.PathSource = "unknown"
			}
			break
		}
	}

	for _, q := range []string{p, real} {
		for _, pid := range s.processes[q] {
			found := false
			for _, old := range c.RunningPIDs {
				if old == pid {
					found = true
				}
			}
			if !found {
				c.RunningPIDs = append(c.RunningPIDs, pid)
			}
		}
	}
	c.Running = len(c.RunningPIDs) > 0
	if s.tools[name] == nil {
		s.tools[name] = &model.Tool{Name: name, Copies: []model.Copy{}, Notes: []string{}}
	}
	s.tools[name].Copies = append(s.tools[name].Copies, c)
}
func normalizedVersion(v string) string { return strings.TrimLeft(strings.TrimSpace(v), "vV") }
func version(c *model.Copy, v, source string) {
	v = normalizedVersion(v)
	if v != "" {
		c.Version = &v
		c.VersionSource = &source
	}
}
func (s *Scanner) classify(c *model.Copy) {
	p := c.RealPath
	if i := strings.Index(p, "/lib/node_modules/"); i >= 0 {
		rest := strings.Split(p[i+18:], "/")
		pkg := rest[0]
		if strings.HasPrefix(pkg, "@") && len(rest) > 1 {
			pkg += "/" + rest[1]
		}
		meta := p[:i] + "/lib/node_modules/" + pkg + "/package.json"
		var m struct {
			Version string `json:"version"`
		}
		if json.Unmarshal([]byte(s.read(meta)), &m) == nil {
			c.Channel = "npm-global"
			c.OwnerDetail = pkg
			c.ChannelEvidence = messages.PackageEvidencePrefix + meta
			c.UpdateBy = "npm"
			version(c, m.Version, meta)
			return
		}
	}
	if i := strings.Index(p, "/Cellar/"); i >= 0 && strings.HasPrefix(p, s.brewPrefix+"/") {
		parts := strings.Split(p[i+8:], "/")
		if len(parts) >= 2 {
			c.Channel = "brew-formula"
			c.OwnerDetail = parts[0]
			receipt := s.read(p[:i] + "/Cellar/" + parts[0] + "/" + parts[1] + "/INSTALL_RECEIPT.json")
			var m struct {
				Installed bool `json:"installed_on_request"`
			}
			if json.Unmarshal([]byte(receipt), &m) == nil {
				c.ChannelEvidence = fmt.Sprintf(messages.ReceiptEvidence, m.Installed)
			} else {
				c.ChannelEvidence = messages.CellarEvidence
			}
			c.UpdateBy = "brew"
			version(c, parts[1], messages.CellarVersionSource)
			return
		}
	}
	if i := strings.Index(p, "/Caskroom/"); i >= 0 && strings.HasPrefix(p, s.brewPrefix+"/") {
		parts := strings.Split(p[i+10:], "/")
		if len(parts) > 1 {
			c.Channel = "brew-cask"
			c.OwnerDetail = parts[0]
			c.ChannelEvidence = messages.CaskEvidence
			c.UpdateBy = "brew"
			version(c, parts[1], messages.CaskVersionSource)
			return
		}
	}
	if strings.HasPrefix(p, s.Home+"/.nvm/versions/node/") {
		rest := strings.TrimPrefix(p, s.Home+"/.nvm/versions/node/")
		v := strings.Split(rest, "/")[0]
		c.Channel = "nvm-node"
		c.OwnerDetail = v
		c.ChannelEvidence = messages.NvmEvidencePrefix + v
		c.UpdateBy = "nvm"
		version(c, strings.TrimPrefix(v, "v"), messages.NvmVersionSource)
		s.nodePackages(c, s.Home+"/.nvm/versions/node/"+v)
		return
	}
	if i := strings.Index(p, ".app/"); i >= 0 {
		app := p[:i+4]
		c.OwnerDetail = app
		c.Channel = "app-bundled"
		c.ChannelEvidence = messages.BundleEvidencePrefix + app
		c.UpdateBy = "unknown"
		plist := s.plist(app + "/Contents/Info.plist")
		if strings.HasPrefix(p, app+"/Contents/MacOS/") {
			version(c, plist["CFBundleShortVersionString"], "Info.plist")
		}
		if s.exists(app + "/Contents/_MASReceipt/receipt") {
			c.UpdateBy = "mas"
		} else if plist["SUFeedURL"] != "" {
			c.UpdateBy = "self-updating(Sparkle)"
		}
		if strings.HasPrefix(p, app+"/Contents/MacOS/") {
			if c.UpdateBy == "mas" {
				c.Channel = "mas"
				c.ChannelEvidence = "_MASReceipt/receipt"
			} else if s.casks[strings.ToLower(strings.TrimSuffix(filepath.Base(app), ".app"))] {
				c.Channel = "brew-cask"
				c.OwnerDetail = strings.ToLower(strings.TrimSuffix(filepath.Base(app), ".app"))
				c.ChannelEvidence = messages.CaskAppEvidence
				c.UpdateBy = "brew"
			}
		}
		return
	}
	if strings.HasPrefix(p, s.Home+"/Library/Application Support/") {
		c.Channel = "app-bundled"
		c.OwnerDetail = strings.Split(strings.TrimPrefix(p, s.Home+"/Library/Application Support/"), "/")[0]
		c.ChannelEvidence = messages.SupportEvidence
		return
	}
	for _, root := range []string{"/usr/bin/", "/bin/", "/usr/sbin/", "/System/", "/Library/Developer/CommandLineTools/"} {
		if strings.HasPrefix(p, root) {
			c.Channel = "system"
			c.ChannelEvidence = messages.SystemEvidencePrefix + root
			c.UpdateBy = "none"
			return
		}
	}
	if strings.HasPrefix(p, "/usr/local/") || strings.Contains(p, "Python.framework/") {
		vals := s.pkgReceipt(p)
		if vals["pkgid"] == "" && vals["_lookup_failed"] == "" && strings.HasPrefix(p, "/Library/Frameworks/Python.framework/Versions/") {
			c.OwnerDetail = messages.FrameworkLayoutOwner
			c.ChannelEvidence = messages.FrameworkLayoutEvidence
		}
		if vals["pkgid"] != "" {
			c.Channel = "pkg"
			c.OwnerDetail = vals["pkgid"]
			c.ChannelEvidence = messages.PkgEvidencePrefix + vals["pkgid"] + " v" + normalizedVersion(vals["pkg-version"])
			version(c, vals["pkg-version"], messages.PkgVersionSource)
			c.UpdateBy = "unknown"
		}

		if filepath.Base(p) == "node" {
			s.nodePackages(c, filepath.Dir(filepath.Dir(p)))
		}
	}
	if i := strings.Index(p, "Python.framework/Versions/"); i >= 0 {
		v := strings.Split(p[i+26:], "/")[0]
		meta := p[:i] + "Python.framework/Versions/" + v + "/Resources/Info.plist"
		m := s.plist(meta)
		pv := regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)+`).FindString(m["CFBundleShortVersionString"])
		version(c, pv, messages.PythonVersionSource)
		c.TakesWithIt = append(c.TakesWithIt, s.packageCount(p[:i]+"Python.framework/Versions/"+v+"/lib/python"+v+"/site-packages")...)
	}
	if strings.HasPrefix(filepath.Base(c.Path), "python") && c.Version != nil {
		v := strings.Split(*c.Version, ".")
		if len(v) >= 2 {
			c.TakesWithIt = append(c.TakesWithIt, s.packageCount(s.Home+"/Library/Python/"+v[0]+"."+v[1]+"/lib/python/site-packages")...)
		}
	}
}
func (s *Scanner) packageCount(p string) []string {
	es, e := s.FS.ReadDir(p)
	s.accessError(p, e)
	if e != nil {
		return nil
	}
	return []string{fmt.Sprintf(messages.PackageCount, p, len(es))}
}
func (s *Scanner) nodePackages(c *model.Copy, prefix string) {
	es, e := s.FS.ReadDir(prefix + "/lib/node_modules")
	s.accessError(prefix+"/lib/node_modules", e)
	if e != nil {
		return
	}
	for _, v := range es {
		if strings.HasPrefix(v.Name(), ".") {
			continue
		}
		if strings.HasPrefix(v.Name(), "@") {
			subs, e := s.FS.ReadDir(prefix + "/lib/node_modules/" + v.Name())
			s.accessError(prefix+"/lib/node_modules/"+v.Name(), e)
			for _, sub := range subs {
				if strings.HasPrefix(sub.Name(), ".") {
					continue
				}
				c.TakesWithIt = append(c.TakesWithIt, v.Name()+"/"+sub.Name())
			}
		} else {
			c.TakesWithIt = append(c.TakesWithIt, v.Name())
		}
	}
}
func (s *Scanner) plist(p string) map[string]string {
	b := s.read(p)
	if strings.HasPrefix(b, "bplist") {
		b = s.command(messages.PlistSource+p, "plutil", "-convert", "xml1", "-o", "-", p)
	}
	return parsePlist(b)
}
func parsePlist(b string) map[string]string {
	out := map[string]string{}
	d := xml.NewDecoder(strings.NewReader(b))
	key := ""
	for {
		t, e := d.Token()
		if e != nil {
			break
		}
		if st, ok := t.(xml.StartElement); ok {
			if st.Name.Local == "key" {
				_ = d.DecodeElement(&key, &st)
			} else if st.Name.Local == "string" {
				var v string
				_ = d.DecodeElement(&v, &st)
				out[key] = v
			}
		}
	}
	return out
}

func (s *Scanner) shell() {
	if s.TraceShell && s.Why != "" {
		r := s.Runner.Run("zsh", "-xlic", "exit")
		if r.TimedOut {
			s.partial(messages.TraceTimeout)
			return
		}
		if r.Err != nil {
			s.partial(messages.TraceFailed)
			return
		}
		s.sources, s.Path = parseShellTrace(r.Stderr, s.Home, s.Path)
		return
	}
	s.report.Notes = append(s.report.Notes, messages.TraceDisabled)
	// Static occurrences are evidence of declarations, never proof of runtime origin.
	staticPaths := []string{}
	for p := range s.configs {
		staticPaths = append(staticPaths, p)
	}
	sort.Strings(staticPaths)
	for _, p := range staticPaths {
		b := s.configs[p]
		if !strings.HasSuffix(p, ".zshrc") && !strings.HasSuffix(p, ".zprofile") && !strings.HasSuffix(p, ".zshenv") {
			continue
		}
		for i, line := range strings.Split(b, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "#") || !strings.Contains(line, "PATH") {
				continue
			}
			line = strings.ReplaceAll(strings.ReplaceAll(line, "$HOME", s.Home), "~", s.Home)
			for _, d := range filepath.SplitList(s.Path) {
				if strings.Contains(line, d) && s.sources[d] == "" {
					s.sources[d] = fmt.Sprintf(messages.StaticPathSource, p, i+1)
				}
			}
		}
	}
}
func (s *Scanner) pathFacts() {
	seen := map[string]bool{}
	for _, d := range filepath.SplitList(s.Path) {
		source := s.sources[d]
		if source == "" {
			source = "unknown"
		}
		if seen[d] {
			s.report.Findings = append(s.report.Findings, model.Finding{Kind: "path-duplicate", Path: d, Source: source})
		}
		seen[d] = true
		info, e := s.FS.Stat(d)
		kind := ""
		if os.IsNotExist(e) {
			kind = "path-missing-dir"
		} else if e != nil {
			s.accessError(d, e)
		} else if !info.IsDir() {
			kind = "path-not-a-dir"
		}
		if kind != "" {
			s.report.Findings = append(s.report.Findings, model.Finding{Kind: kind, Path: d, Source: source})
		}
		if source == "inherited" {
			s.report.Findings = append(s.report.Findings, model.Finding{Kind: "path-inherited", Path: d, Source: source})
		}
	}
}
func (s *Scanner) loadConfigs() {
	paths := []string{".nvm/alias/default", ".claude.json", "Library/Application Support/Claude/claude_desktop_config.json", ".cursor/mcp.json", ".codex/config.toml", "Library/Application Support/Code/User/settings.json", "Library/Application Support/Cursor/User/settings.json", ".zshrc", ".zprofile", ".zshenv", ".bash_profile"}
	for _, p := range paths {
		q := filepath.Join(s.Home, p)
		s.configs[q] = s.read(q)
	}
	agents, e := s.FS.Glob(s.Home + "/Library/LaunchAgents/*.plist")
	s.accessError(s.Home+"/Library/LaunchAgents/*.plist", e)
	for _, p := range agents {
		s.configs[p] = s.read(p)
		if strings.HasPrefix(s.configs[p], "bplist") {
			s.configs[p] = s.command(messages.LaunchAgentSource+p, "plutil", "-convert", "xml1", "-o", "-", p)
		}
	}
	for _, d := range []string{s.Home + "/bin", s.Home + "/.local/bin"} {
		es, e := s.FS.ReadDir(d)
		s.accessError(d, e)
		for _, e := range es {
			if e.IsDir() {
				continue
			}
			p := filepath.Join(d, e.Name())
			head, e := s.FS.ReadHead(p, 4096)
			if e != nil && !os.IsNotExist(e) {
				s.accessError(p, e)
			}
			b := string(head)
			if strings.HasPrefix(b, "#!") {
				s.configs[p] = strings.SplitN(b, "\n", 2)[0]
			}
		}
	}
	var visit func(string, int)
	visit = func(p string, depth int) {
		es, e := s.FS.ReadDir(p)
		if e != nil {
			if !os.IsNotExist(e) {
				s.accessError(p, e)
			}
			return
		}
		for _, v := range es {
			q := filepath.Join(p, v.Name())
			if v.IsDir() {
				if depth < 4 && v.Name() != "Library" && v.Name() != "node_modules" && v.Name() != ".git" {
					visit(q, depth+1)
				}
			} else if v.Name() == ".nvmrc" || v.Name() == ".python-version" || v.Name() == ".tool-versions" {
				s.configs[q] = s.read(q)
			}
		}
	}
	visit(s.Home, 0)
}
func (s *Scanner) references(c *model.Copy) {
	keys := []string{c.Path, c.RealPath}
	if c.Channel == "nvm-node" {
		keys = append(keys, s.Home+"/.nvm/versions/node/"+c.OwnerDetail)
	}
	if c.Channel == "npm-global" {
		keys = append(keys, strings.Split(c.RealPath, "/lib/node_modules/")[0])
	}
	paths := []string{}
	for p := range s.configs {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		selector := strings.TrimSpace(s.configs[p])
		if c.Channel == "nvm-node" && (filepath.Base(p) == ".nvmrc" || strings.HasSuffix(p, "/.nvm/alias/default")) && (selector == c.OwnerDetail || "v"+selector == c.OwnerDetail) {
			c.References = append(c.References, model.Reference{Kind: "version-selector", Location: p, Detail: messages.PathReferenceDetail})
		}
		for _, key := range keys {
			if key != "" && strings.Contains(s.configs[p], key) {
				c.References = append(c.References, model.Reference{Kind: "path-reference", Location: p, Detail: messages.PathReferenceDetail})
				break
			}
		}
	}
	if c.Channel == "brew-formula" {
		name := c.OwnerDetail
		refs, ok := s.uses[name]
		if !ok {
			brew := s.brewPrefix + "/bin/brew"
			out := s.command(messages.BrewUsesSource+name, brew, "uses", "--installed", name)
			refs = strings.Fields(out)
			s.uses[name] = refs
			s.report.ReferencesChecked = append(s.report.ReferencesChecked, messages.CheckedBrewUses+name)
		}

		for _, ref := range refs {
			c.References = append(c.References, model.Reference{Kind: "brew-dependent", Location: ref, Detail: messages.BrewDependentDetail})
		}
	}
}

func (s *Scanner) embedded(p string) bool {
	return strings.Contains(p, ".app/") || strings.HasPrefix(p, s.Home+"/Library/Application Support/")
}
func (s *Scanner) executableHeader(p string) bool {
	b, e := s.FS.ReadHead(p, 4)
	s.accessError(p, e)
	if e != nil {
		return false
	}
	if len(b) >= 2 && string(b[:2]) == "#!" {
		return true
	}
	if len(b) < 4 {
		return false
	}
	switch string(b[:4]) {
	case "\xfe\xed\xfa\xce", "\xce\xfa\xed\xfe", "\xfe\xed\xfa\xcf", "\xcf\xfa\xed\xfe", "\xca\xfe\xba\xbe", "\xbe\xba\xfe\xca", "\xca\xfe\xba\xbf", "\xbf\xba\xfe\xca":
		return true
	}
	return false
}

// pkgutil can report only volume/path for an absolute path; retry the
// volume-relative spelling. Cache by real path so aliases share ownership.
func (s *Scanner) pkgReceipt(real string) map[string]string {
	s.pkgMu.Lock()
	v, ok := s.pkgReceipts[real]
	s.pkgMu.Unlock()
	if ok {
		return v
	}
	vals := map[string]string{}
	for _, p := range []string{real, strings.TrimPrefix(real, "/")} {
		r := s.Runner.Run("pkgutil", "--file-info", p)
		if r.TimedOut {
			s.partial(messages.PkgTimeout)
			vals["_lookup_failed"] = "true"
			break
		}
		if r.Err != nil {
			vals["_lookup_failed"] = "true"
			s.partial(messages.PkgEvidencePrefix + real + messages.CommandFailedSuffix)
			continue
		}
		for _, line := range strings.Split(r.Stdout, "\n") {
			kv := strings.SplitN(line, ":", 2)
			if len(kv) == 2 {
				vals[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
			}
		}
		if vals["pkgid"] != "" {
			break
		}
	}
	s.pkgMu.Lock()
	s.pkgReceipts[real] = vals
	s.pkgMu.Unlock()
	return vals
}

// Preserve rule precedence while applying the strongest observed classification
// and the union of references to every spelling of the same physical file.
func synchronizeCopies(r *model.Report) {
	rank := map[string]int{"protected": 0, "app-bundled": 1, "active": 2, "in-use": 3, "review": 4, "removable": 5, "untouched": 6}
	groups := map[string][]*model.Copy{}
	for i := range r.Tools {
		for j := range r.Tools[i].Copies {
			c := &r.Tools[i].Copies[j]
			groups[c.RealPath] = append(groups[c.RealPath], c)
		}
	}
	for _, group := range groups {
		refs := []model.Reference{}
		seen := map[model.Reference]bool{}
		hasActive, running := false, false
		for _, c := range group {
			hasActive = hasActive || c.Resolution == "active"
			running = running || c.Running
			for _, ref := range c.References {
				if !seen[ref] {
					seen[ref] = true
					refs = append(refs, ref)
				}
			}
		}
		sharedLevel := "untouched"
		sharedReasons := []string{}
		for _, c := range group {
			c.References = append([]model.Reference{}, refs...)
			c.Running = running
			c.Level, c.LevelReasons = rules.Classify(*c)
			candidate, reasons := c.Level, c.LevelReasons
			if candidate == "active" || (hasActive && rank[candidate] > rank["in-use"]) {
				candidate = "in-use"
				reasons = []string{messages.ReasonActiveAlias}
			}
			if rank[candidate] < rank[sharedLevel] {
				sharedLevel = candidate
				sharedReasons = reasons
			}
		}
		for _, c := range group {
			if rank[sharedLevel] < rank[c.Level] {
				c.Level = sharedLevel
				c.LevelReasons = append([]string{}, sharedReasons...)
			}
		}
	}

}

// Manager startup is relatively expensive. Fetch each formula once, with four
// independent readers, and merge in sorted order on the scanner goroutine.
func (s *Scanner) collectBrewUses() {
	owners := map[string]bool{}
	for _, tool := range s.tools {
		for _, c := range tool.Copies {
			if c.Channel == "brew-formula" {
				owners[c.OwnerDetail] = true
			}
		}
	}
	names := []string{}
	for name := range owners {
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) == 0 {
		return
	}
	type result struct {
		name  string
		value run.Result
	}
	jobs := make(chan string, len(names))
	results := make(chan result, len(names))
	for _, name := range names {
		jobs <- name
	}
	close(jobs)
	for i := 0; i < 4 && i < len(names); i++ {
		go func() {
			for name := range jobs {
				results <- result{name, s.Runner.Run(s.brewPrefix+"/bin/brew", "uses", "--installed", name)}
			}
		}()
	}
	received := map[string]run.Result{}
	for range names {
		r := <-results
		received[r.name] = r.value
	}
	for _, name := range names {
		r := received[name]
		s.report.ReferencesChecked = append(s.report.ReferencesChecked, messages.CheckedBrewUses+name)
		s.uses[name] = []string{}
		if r.TimedOut {
			s.partial(messages.BrewUsesSource + name + messages.TimeoutSuffix)
		} else if r.Err != nil {
			s.partial(messages.BrewUsesSource + name + messages.CommandFailedSuffix)
		} else {
			s.uses[name] = strings.Fields(r.Stdout)
		}
	}
}
