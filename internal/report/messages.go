// Package report owns all user-facing copy. Edit this file to rewrite wording.
package report

// Rendering templates: plain text reports.
const ReportHeading = "muster %s — scan_status=%s\nTerminal resolution\n"
const ToolHeading = "\n%s%s units=%d\n"
const ToolActiveSuffix = " (active=%s)"
const CopyRow = "  %s %s  %s  %s  running=%t  %s [%s]\n"
const CopyDetails = "    real_path=%s resolution=%s\n    owner=%s evidence=%s update_by=%s\n"
const CopySameFile = "    same_file_as=%s\n"
const CopyPathIndex = "    PATH[%d]=%s\n"
const ReferenceRow = "    reference: %s (%s)\n"
const ReferenceScope = "\nReferences checked: %s\nReferences not checked: %s\n"
const ImpactRow = "    takes_with_it=%s\n"
const FoldedCopies = "  … %d other copies (use list --all for full paths)\n"
const ToolNote = "  note: %s\n"
const OtherContextsHeading = "\nOther contexts"
const FindingRow = "%s: %s (%s)\n"
const CountsSummary = "\nSource counts (executable copies): %v\nLevels: %v\n"
const PlanNotice = "Plan only; no actions executed. Review actions with empty commands require a manual decision."
const PlanRow = "  %s %s %s: %s risk=%s reversible=%t requires_tty=%t impacts=%s\n"
const NotePrefix = "note: "
const SkippedPrefix = "skipped: "

// Classification explanations and copyable plan command templates.
const ReasonNoOwner = "no managed ownership evidence"
const ReasonSystem = "system location"
const ReasonBundle = "owned by an application"
const ReasonActive = "first executable on terminal PATH"
const ReasonRunning = "exact executable path in ps"
const ReasonReference = "reference found in checked locations"
const ReasonPackages = "has associated packages"
const ReasonInstaller = "installer package ownership"
const ReasonFramework = "Python Framework"
const ReasonRemovable = "managed copy; no reference found within checked scope"
const PlanBrewFormula = "brew uninstall --formula "
const PlanBrewCask = "brew uninstall --cask "
const PlanNpmPrefix = "npm --prefix "
const PlanNpmUninstall = " uninstall --global "
const PlanNvmUninstall = "nvm uninstall "
const LocationConnector = " at "

// Runner error templates.
const CommandRejected = "command rejected: %s"

// Scanner evidence, scope descriptions and partial scan reasons.
const HashNotice = "After changes open a new terminal or execute hash -r; current shell hash table is not visible."
const ReferenceCaution = "No reference found does not mean no references exist."
const LaunchdPathPrefix = "launchd PATH="
const LaunchdSource = "launchd PATH"
const ContextsNotice = "GUI, launchd and /usr/bin/env scripts may resolve differently from terminal PATH"
const BrewPrefixSource = "brew prefix"
const BrewCasksSource = "brew casks"
const ShellResolutionNotice = "Shell alias/function resolution is independent of executable PATH resolution."
const ShellAliasSource = "shell alias"
const StaticAliasNotice = "shell_alias declared in configuration (execution not verified)"
const NoExecutablePrefix = "No executable found for "
const NoExecutableSuffix = " in checked discovery locations"
const CommandFailedSuffix = ": command failed"
const TimeoutSuffix = ": timeout"
const ReadSource = "read "
const DirectorySource = "directory "
const SymlinkSource = "symlink "
const ManualEvidence = "executable; no ownership evidence in checked sources"
const UncheckedAppPaths = "app internal hardcoded paths"
const UncheckedVenvs = "all virtual environments"
const UncheckedProjects = "project scripts"
const PackageEvidencePrefix = "package.json at "
const ReceiptEvidence = "INSTALL_RECEIPT.json installed_on_request=%t"
const CellarEvidence = "real_path under brew Cellar"
const CellarVersionSource = "Cellar directory"
const CaskEvidence = "real_path under brew Caskroom"
const CaskVersionSource = "Caskroom directory"
const NvmEvidencePrefix = "path under ~/.nvm/versions/node/"
const NvmVersionSource = "nvm directory"
const BundleEvidencePrefix = "path inside "
const CaskAppEvidence = "brew list --cask and Applications bundle name"
const SupportEvidence = "Application Support owner directory"
const SystemEvidencePrefix = "system path "
const PkgTimeout = "pkgutil: timeout"
const PkgEvidencePrefix = "pkgutil: "
const PkgVersionSource = "pkgutil receipt"
const PackageCount = "%s: %d entries (not a distribution count)"
const PlistSource = "plist "
const LoginPathSource = "login shell PATH"
const TraceFailed = "shell PATH trace failed"
const StaticPathSource = "%s:%d (static declaration; runtime origin unknown)"
const PathStatSource = "PATH stat "
const LaunchAgentSource = "launch agent "
const ProjectScanSource = "project version files "
const PathReferenceDetail = "matched executable or owner prefix"
const CheckedShebangs = "~/bin and ~/.local/bin shebangs"
const CheckedProjects = "HOME project version files depth <=4; excluding Library/node_modules/.git"
const BrewUsesSource = "brew uses "
const BrewDependentDetail = "installed formula dependency"

// CLI help, version and runtime errors.
const Help = "muster v0.1.0 — read-only tool provenance\nUsage:\n  muster list [--all] [--json]\n  muster why <cmd> [--json] [--trace-shell]\n  muster doctor [--json]\n  muster fix --plan [<cmd>] [--json]\n  muster --version | --help\nExit codes: 0 success, 1 runtime error, 2 usage, 10 findings, 11 partial.\nDefault scans do not launch scanned executables or shell startup files. --trace-shell runs your login shell startup files in a clean environment, as opening a new terminal does.\n"
const Version = "muster 0.1.0"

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
const RuntimeError = "Runtime error: %v\n"
const DiscoveryScope = "Tools are defined by executable names on PATH. Application copies are searched only for why, by matching name and Mach-O/shebang header."
const PythonVersionSource = "Python Framework Info.plist (numeric release prefix)"
const UnknownVersion = "unknown"

// Runner diagnostics: output was bounded rather than accepted as complete facts.
const CommandOutputLimit = "command output exceeded capture limit"

// Report-level reference inventory labels.
const UncheckedCrontab = "crontab"
const CheckedBrewUses = "brew uses --installed "

// Explicit shell trace: warning before execution and default-mode explanation.
const TraceShellWarning = "Warning: --trace-shell runs your login shell startup files in a clean environment, as opening a new terminal does. Startup files may execute programs or write files."
const TraceDisabled = "Shell tracing disabled; using process PATH and static declarations. Use why <cmd> --trace-shell to trace startup files."
const TraceTimeout = "shell PATH trace: timeout"

// Optional diagnostic timings, sent to stderr when MUSTER_PROFILE=1.
const ProfileLine = "profile stage=%s elapsed=%s\n"

// Reference coverage when filesystem access is denied or deliberately excluded.
const PermissionDeniedSummary = "permission denied: %d filesystem locations not checked"
const UnavailableSummary = "read unavailable: %d filesystem locations not checked"
const PrivacyExcludedSummary = "known system privacy directories excluded: %d locations not checked"

// Action-only fix --plan output, with target id and path summaries.
const PlanHeading = "muster fix --plan — scan_status=%s\n"
const UncheckedPrefix = "not checked: "

// Shared physical file is selected by another PATH spelling.
const ReasonActiveAlias = "same executable selected by another active PATH entry"

// Framework layout ownership is weaker evidence than an installer receipt.
const FrameworkLayoutOwner = "python.org Framework layout (no installer receipt)"
const FrameworkLayoutEvidence = "real_path under /Library/Frameworks/Python.framework/Versions/; pkgutil found no installer receipt for canonical and volume-relative paths"

// Installation-unit safety explanations; blocked units never get uninstall actions.
const UnitRuntimeOnly = "runtime components are handled only with their owning runtime"
const UnitNotDuplicate = "no command is provided by multiple installation units"
const UnitProtected = "system or app-bundled installation is protected"
const UnitUsed = "installation contains an active, running or referenced executable"
const UnitSolePathProvider = "removal would eliminate a command from PATH"
const UnitImpacts = "installation has associated packages or removal impacts"
const UnitInstallerReview = "installer or Framework installation requires manual review"
const UnitDependencyUnknown = "installed formula dependency coverage is incomplete"
const BrewGraphIncomplete = "brew dependency receipts incomplete"

// Unit-targeted plan summaries and explanations without an uninstall action.
const PlanCopyRow = "    copy %s %s\n"
const PlanUnitNote = "unit %s: %s\n"

// Local installed-receipt dependency graph and conservative coverage gaps.
const BrewReceiptDependent = "installed formula runtime dependency from INSTALL_RECEIPT.json"
const BrewGraphGapSummary = "brew dependency receipts incomplete: %d unreadable, invalid or missing entries"

// Clean login-shell tracing and differences from the current terminal session.
const CleanShellPathPrefix = "clean login shell PATH="
const CleanShellComparison = "Active command resolution uses the current process PATH; clean-shell-only directories are reported separately."
const TraceMissingPath = "shell PATH trace failed: final PATH marker missing"

// Python entry-point scripts outside an installer-owned runtime boundary.
const PipScriptEvidence = "Python interpreter from shebang: %s; no brew or pkg ownership evidence found"
const UnitPipScript = "Python shebang script; automatic uninstall is unsupported"
