# v0.1 implementation handoff

Implemented: the shared schema-1 model, injected filesystem and command boundaries,
manager timeouts, source classification, symlink identity, PATH resolution, exact
process-path matching, fixed reference inventory, associated-package enumeration,
pure ordered rules, text/JSON reports, list/why/doctor/fix --plan, and exit codes.
All application-authored user-facing copy lives in `internal/report/messages.go`.
JSON keys and enum identifiers are not translation keys.

## Validation

`make vet test build` passes with standard-library-only Go 1.27. All Go caches
are under `/private/tmp`. Rules are table tested; the checked-in fake host covers
formula, cask, npm, nvm, pkg, MAS, Sparkle, app-bundled, system and manual sources.
Tests inject fake command output and never launch scanned executables.

## Deviations and remaining work

- Default scanning reads process PATH and static declarations without starting a
  shell. `why <cmd> --trace-shell` explicitly runs `zsh -xlic` in a minimal identity/locale environment with a system PATH baseline
  and closed stdin and the centralized 10-second timeout. It may execute user startup code,
  exactly as starting a terminal does, and warns before execution. Expanded PATH
  assignments and path arrays establish startup origins; path_helper entries are
  attributed to /etc/paths or /etc/paths.d files. A final builtin PATH marker
  excludes logout changes. Current-only directories are inherited; clean-only
  directories produce path-not-in-current-session. Current PATH resolution is
  preserved.
  Nonstandard PS4 formats remain unrecognized rather than guessed.
- Tools are defined by PATH command names. list/doctor never walk application
  trees; why matches only those names and requires Mach-O or shebang headers for
  embedded copies. Deep why discovery is bounded, supplemented by exact ps paths.
  Source statistics count executable copies, not all installed apps/packages.
  Broad text and JSON views show tools with multiple distinct installation units; why
  and list --all retain aliases. Formula references now come entirely from local
  INSTALL_RECEIPT.json runtime_dependencies; brew uses is never invoked.
- Cask bundle association uses an exact lowercased bundle-name/token match. Casks
  whose tokens differ from bundle names need stronger metadata association.
- pkgutil ownership is probed for /usr/local and Python Framework executables;
  arbitrary installer destinations are not exhaustively indexed. Nonzero
  pkgutil results are partial; absent receipts remain manual. Recognizable
  python.org Framework layouts are labeled explicitly as layout evidence.
- Python package impact counts directory entries, not installed distributions.
  Hidden npm entries are excluded. The Framework release is parsed from the numeric Info.plist prefix. App release
  numbers are not attributed to embedded resource executables.
- Version-selector references support exact nvm versions/default aliases, not
  alias chains, semver ranges, Python selectors or .tool-versions semantics.
  Absolute-path references in those files are still checked.
- Review-level plans leave command empty instead of inventing an uninstall
  command for pkg/Framework installations or copies with associated packages.
- Output is plain text with no ANSI colors; NO_COLOR is therefore respected.
- Live SPEC section 8 verification, samples and HOME mutation verification are
  assigned to the main agent. An initial sandbox-only Python sample was removed
  because ps was denied; it is not acceptance evidence. No outside-sandbox scan
  was run after the approval rejection.

The checkout's existing branch is `master` (not `main`); it was left unchanged.
No commits were pushed.

## Second-review diagnostics and benchmark

`MUSTER_PROFILE=1` writes phase timings to stderr, leaving JSON stdout intact.
Filesystem access gaps are report-level reference coverage, not partial scans;
known system privacy directories are excluded from embedded discovery. Plans
emit actions and target id/path summaries without tool inventory. Active level
belongs only to the resolved PATH entry; aliases share references and protection.

Fixture: `testdata/performance/scenario.json`, 40 pkg executables, 24 formulas,
four aliases per file, 4ms fake manager latency and 1ms metadata read latency.
No real manager or scanned executable is run. Reproduce with the temporary Go
cache settings from Makefile and `go test ./internal/scan -run
'^TestProfileFixture$' -count=1 -v`; `BenchmarkScanFixture` uses the same fixture.
Raw runs: `performance-r2-before.txt` and `performance-r2-after.txt`.

| Phase | Before (ms) | After (ms) |
|---|---:|---:|
| reference_inventory | 0.340 | 0.403 |
| shell_path | 0.375 | 0.241 |
| manager_inventory | 8.659 | 8.749 |
| discovery_metadata | 296.771 | 53.935 |
| brew_references | 27.535 | 27.499 |
| classification_references | 0.911 | 0.909 |
| synchronization | 0.097 | 0.171 |
| Total | 334.743 | 91.928 |

The fixture improved by about 3.64x. Discovery is separated from metadata;
metadata is classified once per real_path with four readers. Shared metadata
files are cached once per path. Existing unique-formula and pkgutil real_path
caches remain in place (26 brew calls and 40 pkgutil calls for 257 tool names).
The cache regression additionally checks each of the 24 receipts is read once.
Actual doctor/list time and final plan size remain for main-agent verification.

## Third-review installation boundary

Copies carry unit_id; top-level units describe the original installation and its
observed members. A command is duplicated only when multiple units provide it.
Runtime helpers are members of their runtime, never standalone uninstall targets.
Plans evaluate the full inventory even when a command filter is supplied, protect
active/in-use members (including physically nested package units), and refuse to
remove a PATH command's final provider. Blocked units have explanatory notes;
review actions have empty commands. There is at most one action per unit.

The local reverse dependency graph reads every installed receipt, including
formulas without PATH commands and all installed versions. Duplicate edges are
collapsed. Unreadable, invalid or missing receipt coverage blocks formula removal
planning rather than assuming no dependents. No brew uses command is allowed.
The fixture's brew calls fall from 26 to 2 (prefix and cask inventory only).
Current stage timings are recorded in performance-r3.txt; earlier r2 logs are
historical measurements of the implementation before this graph replacement.

## Fourth-review source detection

Clean shell tracing no longer inherits the current process PATH. It keeps only
identity/locale, uses a system PATH baseline, closes stdin, enforces the existing
10-second timeout, and prints a final PATH marker using a shell builtin. Origins
are observed from assignments; path_helper additions are mapped to /etc/paths
or /etc/paths.d. Current-only paths are inherited, clean-only paths produce
path-not-in-current-session, and current active/shadowed resolution is unchanged.

Unowned regular scripts with a direct absolute Python shebang are pip-script;
owner_detail is the interpreter path and update_by is pip. Brew/pkg ownership
wins; failed ownership lookups do not establish pip-script. env shebangs stay
unknown/manual because they do not name a fixed interpreter. No interpreter or
script is executed. Classification follows manual rules (untouched when inactive
and unreferenced), and automatic uninstall is always blocked for these units.
