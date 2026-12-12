// Package report owns all user-facing copy. Edit this file to rewrite wording.
package report

// Rendering templates: plain text reports.
const ReportHeading = "beaver %s (%s)\nTerminal resolution\n"
const ToolHeading = "\n%s%s %d units\n"
const ToolActiveSuffix = " (active: %s)"
const CopyRow = "  %s %s  %s  %s  running=%t  %s [%s]\n"
const CopyDetails = "    real path: %s (%s)\n    owner: %s  evidence: %s  update via: %s\n"
const CopySameFile = "    same file as %s\n"
const CopyPathIndex = "    PATH[%d]: %s\n"
const ReferenceRow = "    ref: %s (%s)\n"
const ReferenceScope = "\nChecked: %s\nNot checked: %s\n"
const ImpactRow = "    takes with it: %s\n"
const FoldedCopies = "  … %d off-PATH (run list --all for full paths)\n"
const ToolNote = "  note: %s\n"
const OtherContextsHeading = "\nOther contexts"
const FindingRow = "%s: %s (%s)\n"
const CountsSummary = "\nSources: %v\nLevels: %v\n"
const PlanNotice = "Dry run — nothing changed. Items without commands need a manual decision."
const PlanRow = "  %s %s %s: %s risk=%s reversible=%t requires_tty=%t impacts=%s\n"
const NotePrefix = "note: "
const SkippedPrefix = "skipped: "

// Classification explanations and copyable plan command templates.
const ReasonNoOwner = "no package manager owner found"
const ReasonSystem = "system path"
const ReasonBundle = "bundled inside app"
const ReasonActive = "first on terminal PATH"
const ReasonRunning = "running process"
const ReasonReference = "referenced in checked scope"
const ReasonPackages = "has dependent packages"
const ReasonInstaller = "installed via pkg"
const ReasonFramework = "Python Framework"
const ReasonRemovable = "managed copy; no refs in checked scope"
const PlanBrewFormula = "brew uninstall --formula "
const PlanBrewCask = "brew uninstall --cask "
const PlanNpmPrefix = "npm --prefix "
const PlanNpmUninstall = " uninstall --global "
const PlanNvmUninstall = "nvm uninstall "
const LocationConnector = " at "

// Runner error templates.
const CommandRejected = "command rejected: %s"

// Scanner evidence, scope descriptions and partial scan reasons.
const HashNotice = "Open a new terminal or run hash -r after changes; shell hash table is not visible."
const ReferenceCaution = "No refs found in checked scope does not mean none exist."
const LaunchdPathPrefix = "launchd PATH: "
const LaunchdSource = "launchd PATH"
const ContextsNotice = "GUI apps, launchd and /usr/bin/env scripts may resolve differently from terminal PATH."
const BrewPrefixSource = "brew prefix"
const BrewCasksSource = "brew casks"
const ShellResolutionNotice = "Shell aliases and functions resolve separately from PATH."
const ShellAliasSource = "shell alias"
const StaticAliasNotice = "shell alias declared in config (execution not verified)"
const NoExecutablePrefix = "No executable found for "
const NoExecutableSuffix = " in checked locations"
const CommandFailedSuffix = ": command failed"
const TimeoutSuffix = ": timed out"
const ReadSource = "read "
const DirectorySource = "dir "
const SymlinkSource = "symlink "
const ManualEvidence = "executable; no owner in checked sources"
const UncheckedAppPaths = "app internal paths"
const UncheckedVenvs = "virtualenvs"
const UncheckedProjects = "project scripts"
const PackageEvidencePrefix = "package.json at "
const ReceiptEvidence = "INSTALL_RECEIPT.json installed_on_request=%t"
const CellarEvidence = "under brew Cellar"
const CellarVersionSource = "Cellar directory"
const CaskEvidence = "under brew Caskroom"
const CaskVersionSource = "Caskroom directory"
const NvmEvidencePrefix = "under ~/.nvm/versions/node/"
const NvmVersionSource = "nvm directory"
const BundleEvidencePrefix = "inside "
const CaskAppEvidence = "brew cask and /Applications bundle"
const SupportEvidence = "Application Support directory"
const SystemEvidencePrefix = "system path "
const PkgTimeout = "pkgutil: timed out"
const PkgEvidencePrefix = "pkgutil: "
const PkgVersionSource = "pkgutil receipt"
const PackageCount = "%s: %d entries (not unit count)"
const PlistSource = "plist "
const LoginPathSource = "login shell PATH"
const TraceFailed = "shell PATH trace failed"
const StaticPathSource = "%s:%d (static declaration; runtime origin unverified)"
const PathStatSource = "PATH stat "
const LaunchAgentSource = "launchd "
const ProjectScanSource = "project version files "
const PathReferenceDetail = "matched executable or owner prefix"
const CheckedShebangs = "~/bin and ~/.local/bin shebangs"
const CheckedProjects = "HOME version files (depth <=4; excludes Library/node_modules/.git)"
const BrewUsesSource = "brew uses "
const BrewDependentDetail = "installed formula dependency"

// CLI help, version and runtime errors.
const Help = "beaver v0.1.0 — read-only tool provenance\nUsage:\n  beaver list [--all] [--json]\n  beaver why <cmd> [--json] [--trace-shell]\n  beaver doctor [--json]\n  beaver fix --plan [<cmd>] [--json]\n  beaver --version | --help\nExit codes: 0 ok, 1 error, 2 usage, 10 findings, 11 partial.\nDefault scans never run scanned binaries or shell startup files.\n--trace-shell runs login shell startup files in a clean environment.\n"

var Version = "dev"

const TODO_VersionFormat = "beaver %s\n"

// LevelNames is used only for display; JSON keeps the original enum.
var LevelNames = map[string]string{
	"protected":   "protected",
	"app-bundled": "app-bundled",
	"active":      "active",
	"in-use":      "in-use",
	"review":      "review",
	"removable":   "removable",
	"untouched":   "untouched",
}

// Runtime errors, metadata normalization and bounded discovery notices.
const RuntimeError = "Error: %v\n"
const DiscoveryScope = "Tools are grouped by executable name on PATH; app-bundled copies are scanned only in why."
const PythonVersionSource = "Python Framework Info.plist"
const UnknownVersion = "unknown"

// Runner diagnostics: output was bounded rather than accepted as complete facts.
const CommandOutputLimit = "command output truncated at capture limit"

// Report-level reference inventory labels.
const UncheckedCrontab = "crontab"
const CheckedBrewUses = "brew uses --installed "

// Explicit shell trace: warning before execution and default-mode explanation.
const TraceShellWarning = "Warning: --trace-shell runs login shell startup files in a clean environment; startup files may execute commands or write files."
const TraceDisabled = "Shell tracing off; using process PATH and static config. Run why <cmd> --trace-shell to trace startup files."
const TraceTimeout = "shell PATH trace: timed out"

// Optional diagnostic timings, sent to stderr when BEAVER_PROFILE=1.
const ProfileLine = "profile stage=%s elapsed=%s\n"

// Reference coverage when filesystem access is denied or deliberately excluded.
const PermissionDeniedSummary = "permission denied: %d locations not checked"
const UnavailableSummary = "unavailable: %d locations not checked"
const PrivacyExcludedSummary = "system privacy directories excluded: %d locations not checked"

// Action-only fix --plan output, with target id and path summaries.
const PlanHeading = "fix --plan (%s)\n"
const UncheckedPrefix = "Not checked: "

// Shared physical file is selected by another PATH spelling.
const ReasonActiveAlias = "same executable via another active PATH entry"

// Framework layout ownership is weaker evidence than an installer receipt.
const FrameworkLayoutOwner = "python.org Framework (no pkg receipt)"
const FrameworkLayoutEvidence = "under /Library/Frameworks/Python.framework/Versions/; no pkgutil receipt found"

// Installation-unit safety explanations; blocked units never get uninstall actions.
const UnitRuntimeOnly = "managed as part of its parent runtime"
const UnitNotDuplicate = "only unit providing this command"
const UnitProtected = "protected system or app-bundled unit"
const UnitUsed = "contains an active, running or referenced copy"
const UnitSolePathProvider = "removing would drop a command from PATH"
const UnitImpacts = "has dependent packages or removal impacts"
const UnitInstallerReview = "pkg or Framework unit requires manual review"
const UnitDependencyUnknown = "formula dependency coverage is incomplete"
const BrewGraphIncomplete = "brew dependency receipts incomplete"

// Unit-targeted plan summaries and explanations without an uninstall action.
const PlanCopyRow = "    copy %s %s\n"
const PlanUnitNote = "unit %s: %s\n"

// Local installed-receipt dependency graph and conservative coverage gaps.
const BrewReceiptDependent = "formula runtime dependency from INSTALL_RECEIPT.json"
const BrewGraphGapSummary = "brew dependency receipts incomplete: %d unreadable or missing"

// Clean login-shell tracing and differences from the current terminal session.
const CleanShellPathPrefix = "clean login shell PATH: "
const CleanShellComparison = "Active resolution uses current process PATH; clean-shell-only entries are listed separately."
const TraceMissingPath = "shell PATH trace failed: final PATH marker missing"

// Python entry-point scripts outside an installer-owned runtime boundary.
const PipScriptEvidence = "shebang Python: %s; no brew or pkg owner found"
const UnitPipScript = "Python shebang script; automatic uninstall unsupported"

// UX v0.1 layout headings, labels, summaries and next-step hints.
const WhyTitle = "why"
const DoctorTitle = "doctor"
const ListTitle = "list"
const PlanTitle = "fix --plan"
const SummaryCopiesSingular = "%d copy"
const SummaryCopiesPlural = "%d copies"
const SummaryUnitsSingular = "%d unit"
const SummaryUnitsPlural = "%d units"
const SummaryIssuesSingular = "%d finding"
const SummaryIssuesPlural = "%d findings"
const SummaryScanned = "%d scanned"
const SummaryToolsSingular = "%d tool"
const SummaryToolsPlural = "%d tools"
const SummarySources = "by source"
const RunningBadge = "running"
const RefLaunchAgent = "used by launchd"
const RefVersionFile = "version file"
const ChannelPkg = "pkg"
const ChannelManual = "manual"
const ChannelSystem = "system"
const TakesWithItLabel = "takes with it"
const OtherContextsCount = "%d off-PATH"
const HintAll = "--all to expand"
const HintVerbose = "--verbose to list"
const PathSectionTitle = "PATH sources"
const PathOriginInherited = "inherited"
const NotCheckedLine = "Not checked: app internals, virtualenvs, crontab, project scripts."
const NextStepPrefix = "Next:"
const SectionDuplicates = "Multiple units"
const SectionPath = "PATH"
const SectionUpdatesBlocked = "Updates blocked"
const SectionMulti = "Multiple units"
const SectionSources = "Sources"
const CanTidyCount = "%d removable"
const NeedsDecisionCount = "%d review"
const PathNotADir = "not a directory"
const PathDuplicate = "duplicate"
const PathInherited = "inherited"
const TapUntrusted = "untrusted tap"
const DoctorAllClear = "No issues found."
const PlanNoteNoExecution = "dry run — nothing changed"
const GroupCanDo = "Removable (no refs found)"
const ReversibleBadge = "reversible"
const GroupDecide = "Needs manual decision"
const ReasonTakesWithIt = "takes with it"
const ReasonReferenced = "referenced by"
const GroupKeptCount = "%d kept untouched"
const ErrorPrefix = "Error:"
const PartialBadge = "partial"

// CLI copy for rendering added after the v0.1 layout (Gemini, 2026-12-11).
const (
	ChannelBrew             = "brew"
	ChannelCask             = "brew cask"
	ChannelNpm              = "npm"
	ChannelNvm              = "nvm"
	ChannelMAS              = "App Store"
	ChannelAppBundled       = "app-bundle"
	ChannelPipScript        = "pip-script"
	MissingPath             = "missing directory"
	Dependency              = "installed as dependency"
	CollapsedUnitsCount     = "%d more tools"
	StaticPathFootnote      = "Locations read statically from startup files; runtime origin unverified."
	PipPackages             = "site-packages entries"
	BrewDependents          = "required by"
	SystemMissingPathsCount = "%d missing system paths"
	PathNotCurrentSession   = "login shell only"
	NextPlanCommand         = "beaver fix --plan %s"
	NextDoctorCommands      = "beaver fix --plan  ·  beaver why <cmd>"
	ReasonSoleProvider      = "sole provider of %s"
)

// Phase two copy for editorial review.
const (
	WriteRejected        = "Write action rejected; nothing changed: %s."
	StateUnsafe          = "Path outside allowed write boundary, left untouched: %s."
	HistoryInvalid       = "Malformed history record at line %d; no changes made."
	PendingHistory       = "Previous execution interrupted: %s (%s).  Next:  beaver history"
	Revalidate           = "System state changed since plan; nothing applied."
	ManagerFailed        = "%s failed: %w"
	ExecutionPlan        = "Execution plan"
	ConfirmPlan          = "Apply listed changes (reversible items can use beaver undo)? [y/N] "
	ConfirmUnit          = "Type %s to confirm this action (see reversibility above): "
	TTYOnly              = "Interactive terminal required to confirm this action; nothing changed."
	RequireYes           = "Non-interactive run needs --yes to confirm; nothing changed."
	NoConfirmationOutput = "Could not display execution plan; nothing changed."
	RequireForce         = "Unit %s requires explicit --unit and --force; nothing changed."
	ExecutionProgress    = "[%d/%d] %s … "
	ExecutionSummary     = "%d done · %d failed · %d skipped\n"
	Irreversible         = "irreversible"
	NoActions            = "No actions to apply; nothing changed."
	UndoNext             = "Next:  beaver undo %s\n"
	BrewReinstall        = "Homebrew may reinstall a different version. Original: %s."
	UsagePhaseTwo        = "Usage:\n  beaver list [--all] [--json]\n  beaver why <cmd> [--json] [--trace-shell]\n  beaver doctor [--json]\n  beaver fix --plan [<cmd>] [--json]\n  beaver fix [--yes]\n  beaver remove <cmd> [--unit <id> | --all] [--force] [--yes]\n  " + OutdatedUsage + "\n  beaver upgrade --plan | --apply [--only <name>...] [--yes]\n  beaver update\n  beaver history [--json]\n  " + UndoUsage + "\n  beaver --version | --help\nExit codes: 0 ok, 1 error, 2 usage, 10 findings, 11 partial.\n"
	IncompleteWriteScan  = "Scan incomplete; review skipped sources before applying changes."
	ShellEditWarning     = "PATH verification runs zsh startup files before and after each edit."
	RCUnverified         = "Could not verify startup line in a clean zsh session."
	RCRolledBack         = "Shell verification failed; startup file restored to prior state."
	RCRollbackFailed     = "Shell verification and restore failed; backup remains at %s: %w"
	RCMarker             = "# beaver: disabled %s %s :: %s"
	SharedData           = "Move shared data to Trash (recoverable from Trash)? [y/N] "
	ManualCleanup        = "Remaining references may exist.  Next:  beaver why %s"
	RemoveUnsupported    = "No supported uninstaller for %s (%s); unit left untouched."
	HistoryTitle         = "Execution history"
	HistoryEmpty         = "No execution records."
	UndoUnavailable      = "No matching reversible record; nothing changed.  Next:  beaver history"
	UndoConflict         = "Current state conflicts with recorded undo; nothing changed: %s."
	UndoLineOnly         = "Startup file changed since edit; undo restores only the marked line."
	UpdateTitle          = "Available updates"
	UpgradePlan          = "Upgrade plan"
	NoUpdates            = "No eligible updates found."
	UpdateSelection      = "Enter numbers to toggle, a for defaults, or Enter to continue: "
	InvalidSelection     = "Invalid selection; enter a number from the listed entries."
	UpdateNeedsTTY       = "Interactive update requires a terminal.  Next:  beaver upgrade --plan"
	UnverifiedUpdate     = "Update version could not be classified."
	UnverifiedTap        = "Homebrew tap could not be verified."
	SelfUpdating         = "Uses its own updater."
	NvmUpdate            = "Managed by nvm; update with nvm."
	MasPrivileges        = "Blocked: mas may prompt for elevated privileges; update via App Store."
	BrewPinned           = "Pinned by Homebrew."
	UpdateInUse          = "Running, referenced, or has dependent units."
	UpdateUnknownName    = "No matching update entry for %s; nothing changed.  Next:  beaver outdated"
	UpdateAmbiguous      = "Multiple updates match %s; nothing changed.  Next:  beaver outdated"
	UpdateSourceFailed   = "Could not check updates from %s; source skipped."
	CacheUnavailable     = "Update cache unavailable; continuing without cache: %s."
	CaskInstaller        = "Cask installer artifacts require manual review."
	UnknownUnit          = "Unit %s not found in scanned command; nothing changed."
	RemoveKept           = "Kept untouched: %s."
	UpdateVersion        = "%s → %s (%s)"
)

// New outdated copy for editorial review.
const (
	OutdatedUsage         = "beaver outdated [--all] [--json] [--refresh]"
	UpdatesEligible       = "Upgradable"
	UpdatesMajor          = "Major updates"
	HiddenDependencies    = "%d Homebrew dependencies folded (--all to expand)."
	HiddenUnknownInstalls = "%d Homebrew formulas with unknown install requests folded (--all to expand)."
	ChannelApp            = "app"
	NpmNodeChannel        = "%s (node %s)"
	NvmBundledUpdates     = "Bundled updates: %s"
	RCStaticPathEvidence  = "%s:%d (static source, runtime unverified)"
	UndoUsage             = "beaver undo [<id>] [--yes]"
)

const FixedNeedsNewShell = "fixed (new shell)"

const TODO_CleanTitle = "Clean preview"
const TODO_CleanBroken = "Broken link"
const TODO_CleanBrew = "Broken link managed by Homebrew. Next: brew cleanup"
const TODO_CleanNPM = "Broken link managed by npm. Next: %s"
const TODO_CleanMissing = "Missing PATH directory"

const TODO_CleanSummary = "%d actions available"
const TODO_CleanLinks = "Broken links"
const TODO_CleanLinkGroup = "%s  %d links"
const TODO_CleanRC = "Missing PATH declarations"
const TODO_CleanManaged = "Managed links"
const TODO_CleanSystem = "%d missing system PATH directories (--verbose to list)"
const TODO_CleanUnknown = "Other missing PATH directories"

const TODO_RemovedClean = "Use beaver fix --only links,path."
const TODO_RemovedOutdated = "Use beaver upgrade --plan."
const TODO_RemovedUpdate = "Use beaver upgrade."
const TODO_RemovedHistory = "Use beaver undo --list."
const TODO_OverviewEmpty = "Use beaver list to browse tools."
const TODO_GlobalHelp = "Beaver inspects and manages command-line tools.\nUsage: beaver [--verbose|--json] or beaver <command> [options]\n\nInspect:\n  list    List tools\n  why     Explain a tool\nOrganize:\n  fix     Fix findings\n  remove  Remove a unit\nUpgrade and undo:\n  upgrade Upgrade tools\n  undo    Undo an action\n\nOptions: --json, --help, --version\nExit codes:\n  0 success\n  1 error\n  2 usage\n  10 findings\n  11 partial\n\nOther: completion zsh|bash|fish\nExamples: beaver; beaver why node; beaver fix --plan\n"
const TODO_HelpList = "Usage: beaver list [--source NAME] [--all] [--json]\nList installed tools.\nFlags: --source NAME, --all, --json\nExample: beaver list --all\n"
const TODO_HelpWhy = "Usage: beaver why <cmd> [--all] [--trace-shell] [--json]\nExplain a tool.\nFlags: --all, --trace-shell, --json\nExample: beaver why node\n"
const TODO_HelpFix = "Usage: beaver fix [<cmd>] [--only links|path|units] [--plan] [--yes] [--verbose] [--json]\nOrganize tool installations.\nFlags: --only, --plan, --yes, --verbose, --json\nExample: beaver fix --plan\n"
const TODO_HelpRemove = "Usage: beaver remove <cmd> [--unit ID|--all] [--force] [--plan] [--yes] [--json]\nRemove an installation unit.\nFlags: --unit, --all, --force, --plan, --yes, --json\nExample: beaver remove node --plan\n"
const TODO_HelpUpgrade = "Usage: beaver upgrade [<name>...] [--plan] [--all] [--refresh] [--yes] [--json]\nInspect or upgrade tools.\nFlags: --plan, --all, --refresh, --yes, --json\nExample: beaver upgrade --plan\n"
const TODO_HelpUndo = "Usage: beaver undo [<id>|last] [--list] [--yes] [--json]\nInspect or undo actions.\nFlags: --list, --yes, --json\nExample: beaver undo --list\n"
const TODO_FixLinks = "Broken links"
const TODO_FixPath = "PATH declarations"
const TODO_FixUnits = "Redundant units"
const TODO_SkippedPath = "PATH changes require a terminal."

const TODO_UndoChoose = "Choose an operation (q to cancel): "
const TODO_UndoAmbiguous = "History ID prefix is ambiguous."

const TODO_ListCopies = "%d copies"

const TODO_RemoveChoose = "Choose a unit number (q to cancel): "
const TODO_RemoveSkipped = "Some units were not eligible for this operation."
const TODO_RemoveNotFound = "No matching tool found."

const TODO_FixTrash = "Move link to Trash: %s"
const TODO_FixRCAction = "Disable PATH declaration: %s:%d"
const TODO_FixReview = "Review other units with beaver remove <cmd>."

const TODO_RemoveUnavailable = "unavailable"

const TODO_UnitID = "unit: %s"

const TODO_CompletionBash = `# beaver bash completion
_beaver_complete() {
  local current="${COMP_WORDS[COMP_CWORD]}" previous="${COMP_WORDS[COMP_CWORD-1]}" command="${COMP_WORDS[1]}" words=""
  if (( COMP_CWORD == 1 )); then
    words="list why fix remove upgrade undo completion --help --version --json --verbose"
  else
    case "$previous" in
      --source) words="brew brew-formula cask brew-cask npm npm-global nvm nvm-node pkg mas app-bundled system manual unknown pip-script" ;;
      --only) words="links path units links,path links,units path,units links,path,units" ;;
      --unit) words="" ;;
      *) case "$command" in
        list) words="--help --all --source --json" ;;
        why) words="--help --all --trace-shell --json" ;;
        fix) words="--help --only --plan --yes --verbose --json" ;;
        remove) words="--help --unit --all --force --plan --yes --json" ;;
        upgrade) words="--help --plan --all --refresh --yes --json" ;;
        undo) words="--help --list --yes --json" ;;
        completion) words="zsh bash fish" ;;
      esac ;;
    esac
  fi
  COMPREPLY=( $(compgen -W "$words" -- "$current") )
}
complete -F _beaver_complete beaver
`
const TODO_CompletionZsh = `#compdef beaver
_beaver() {
  local -a candidates
  if (( CURRENT == 2 )); then
    candidates=(list why fix remove upgrade undo completion --help --version --json --verbose)
  else
    case "${words[CURRENT-1]}" in
      --source) candidates=(brew brew-formula cask brew-cask npm npm-global nvm nvm-node pkg mas app-bundled system manual unknown pip-script) ;;
      --only) candidates=(links path units links,path links,units path,units links,path,units) ;;
      --unit) candidates=() ;;
      *) case "${words[2]}" in
        list) candidates=(--help --all --source --json) ;;
        why) candidates=(--help --all --trace-shell --json) ;;
        fix) candidates=(--help --only --plan --yes --verbose --json) ;;
        remove) candidates=(--help --unit --all --force --plan --yes --json) ;;
        upgrade) candidates=(--help --plan --all --refresh --yes --json) ;;
        undo) candidates=(--help --list --yes --json) ;;
        completion) candidates=(zsh bash fish) ;;
      esac ;;
    esac
  fi
  compadd -- "${candidates[@]}"
}
compdef _beaver beaver
`
const TODO_CompletionFish = `# beaver fish completion
complete -c beaver -f -n 'not __fish_seen_subcommand_from list why fix remove upgrade undo completion' -a 'list why fix remove upgrade undo completion'
complete -c beaver -n 'not __fish_seen_subcommand_from list why fix remove upgrade undo completion' -l help -l version -l json -l verbose
complete -c beaver -n '__fish_seen_subcommand_from list' -l help -l all -l json
complete -c beaver -n '__fish_seen_subcommand_from list' -l source -r -a 'brew brew-formula cask brew-cask npm npm-global nvm nvm-node pkg mas app-bundled system manual unknown pip-script'
complete -c beaver -n '__fish_seen_subcommand_from why' -l help -l all -l trace-shell -l json
complete -c beaver -n '__fish_seen_subcommand_from fix' -l help -l plan -l yes -l verbose -l json
complete -c beaver -n '__fish_seen_subcommand_from fix' -l only -r -a 'links path units links,path links,units path,units links,path,units'
complete -c beaver -n '__fish_seen_subcommand_from remove' -l help -l all -l force -l plan -l yes -l json
complete -c beaver -n '__fish_seen_subcommand_from remove' -l unit -r
complete -c beaver -n '__fish_seen_subcommand_from upgrade' -l help -l plan -l all -l refresh -l yes -l json
complete -c beaver -n '__fish_seen_subcommand_from undo' -l help -l list -l yes -l json
complete -c beaver -n '__fish_seen_subcommand_from completion' -a 'zsh bash fish'
`

const TODO_FixNotFound = "No matching tool or broken link: %s"

const TODO_WhyNotFound = "Tool not found: %s\n"

const TODO_PendingHistory = "Previous execution interrupted: %s (%s). Next: beaver undo --list"
const TODO_UndoUnavailable = "No matching reversible record. Next: beaver undo --list"
const TODO_UpdateUnknownName = "No matching update entry for %s. Next: beaver upgrade --plan"
const TODO_UpdateAmbiguous = "Multiple updates match %s. Next: beaver upgrade --plan"
const TODO_ExecutionSummary = "%d done · %d failed · %d skipped · %d rolled back\n"
const TODO_OverviewTitle = "Overview"
const TODO_FormulaDescription = "Inspect and manage command-line tool installations"
