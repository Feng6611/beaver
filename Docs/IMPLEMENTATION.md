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

## Phase two

`remove`, `fix`, `outdated`, `update`, `upgrade`, `history`, and `undo`
use the normal CLI entry point. The original installation-unit assessment stays
available to scan reports. Execution adds manager, path and revalidation checks
to it. Doctor groups Node helpers under the primary Node installation-unit set
even when their package receipt members differ.

`make vet test` covers blocked write arguments, fixture-only manager and file
operations, confirmation, in-lock drift detection, PATH rollback, pending
diagnostics, Brew/npm/rc/Trash undo, update metadata, source caching and the
default exclusion of major upgrades. No real package, startup file, or Trash
mutation was used for validation.

### Conservative choices and deviations from PHASE2

- **App Store upgrades are listed only.** The `mas upgrade <id>` argument
  shape is validated separately, while the production executor refuses to
  launch it. Current mas may call sudo internally, including when credentials
  are already valid. The same applies to mas releases whose privilege behavior
  cannot be proved from a read-only check. Detection uses the supported
  tabular variants from fixed Homebrew bin locations. [mas privilege documentation](https://github.com/mas-cli/mas#root-privileges)
- **Manager scope is narrower when provenance is incomplete.** Brew removals
  and reinstalls check the selected token and tap against read-only metadata.
  Cask mutations require inspectable JSON for installed artifacts and a known
  non-installer artifact set. Pkg, script and unclassifiable casks are kept.
  Named Brew queries and the JSON trust query are permitted in the read
  allowlist to obtain evidence omitted by Brew's outdated output. The program
  never grants trust. The manager uses fixed no-auto-update, no-cleanup,
  no-env-hints, no-sudo and no-dependent-repair settings. Package dependencies
  required by Homebrew remain under its normal resolver. A bare Brew upgrade
  cannot pin a target version, so beaver checks the source immediately before
  execution. [Homebrew tap trust](https://docs.brew.sh/Tap-Trust) · [Homebrew upgrade behavior](https://docs.brew.sh/Manpage)
- **npm uses a scanned Node prefix and its npm CLI.** npm runtime components
  are managed with Node. Package writes pin an exact version, use the scoped
  prefix's Node on PATH and suppress lifecycle scripts. A manager can write
  to the installation location it owns.
- Homebrew mirrors, proxies, and npm user and global configuration are preserved so checks and writes use the configured registry and authentication. Native manager caches are reused to avoid duplicate downloads and disk usage. Forwarded network values are redacted from installer output before journaling.
- **PATH automation is limited to provable zsh declarations.** A candidate
  must be an exact, single-directory `export PATH="..."` assignment supported
  by the static scanner and confirmed at its exact xtrace line. Bash, complex
  shell statements and rewritten/symlinked startup files need manual editing.
  Verification runs user startup code, as a fresh login shell does. One edit
  per startup file is offered per confirmation round so each subsequent edit
  has a new byte-for-byte snapshot. Automatic rollback refuses to overwrite a
  later conflicting file edit. Replacing a startup file preserves its mode bits.
- **Removal protects other commands.** An all-unit uninstall can include the
  active target, but retains running units, protected packages and units whose
  removal would lose another command’s last PATH provider. All-unit confirmation
  requires typing each displayed ID. Residue automation is limited to standalone
  PATH exports under a removed root. Only `~/.claude` has an explicit shared-data
  mapping. Configuration, launch agents and unclassified residuals are left in
  place with inspection guidance.
- **Only comparable versions are selectable.** nvm entries show the installed
  Node versions because there is no nvm update query in the read allowlist.
  Sparkle and Homebrew auto-update apps are informational. Pinned, running,
  referenced, dependent-impact and unknown-version entries are blocked where
  evidence is available. An explicitly named major still requires TTY
  confirmation. Homebrew revisions count as patches, while unknown version
  formats are kept out of the selected set.
- **Undo uses the append-only log.** One successful undo event projects the
  original record as `undone`; a second independent status write is unnecessary.
  Pending records block a subsequent operation on the same unit or path and
  print an interruption notice. Cache maintenance goes through the apply
  boundary and is outside user history. Locks serialize beaver processes.
  Other tools can still change state between the last observation and a package
  manager's own write. Trash uses macOS exclusive rename and refuses an
  occupied destination or a cross-volume move.

- `outdated` accepts npm exit 0 or 1 with a JSON object, folds Homebrew dependencies and formulas with unknown install requests by default, expands them with `--all`, and puts nvm versions in an unnumbered footer.

### Live acceptance after approval

Use a disposable macOS account and packages that are safe to remove or update.
Substitute IDs observed in the preview.

| Check | Commands and expected results |
|---|---|
| Read-only preview | `make build`, `bin/beaver doctor`, `bin/beaver fix --plan --json`. Doctor shows one Node family row when npm and npx share a runtime. The preview identifies the actual paths and argv. |
| PATH and undo | In a disposable zsh startup file with a duplicate literal PATH export, open a new shell and run `bin/beaver fix`. Approve the PATH group only. Confirm the first declaration stays, the later one is marked, active resolutions stay equal, and a `done` row appears in `bin/beaver history`. Run `bin/beaver undo <rc-id>` and check that the original line returns. Repeat after appending an unrelated line and confirm it remains. |
| Managed removal | Run `bin/beaver remove <cmd> --unit <shadowed-unit-id>` for a redundant Brew unit and one npm unit with a known version. The named redundant unit disappears and the active copy remains. Run `bin/beaver undo <id>` after each removal. Verify Brew uses the original tap and npm restores the exact version. |
| Terminal refusal and Trash | Pipe an input into `bin/beaver remove claude --all --force --yes`. Expect refusal before uninstall. In a terminal, retry in the disposable account. Type the listed IDs and approve shared data separately. Check `~/.Trash/.claude <timestamp>`, then run `bin/beaver undo <trash-id>` and verify the original directory returns. |
| Updates and cache | Run `bin/beaver outdated --json --refresh`, `bin/beaver outdated --json`, `bin/beaver upgrade --plan`, then `bin/beaver upgrade --apply --only <patch-unit-id> --yes`. Check the cache and the exact selected version. Major entries remain unselected, untrusted taps are blocked, and the upgrade history has no undo. Run `bin/beaver update` from a terminal and verify number toggles, `a`, and the confirmation screen. |

## Beaver state migration

History backup and trash paths under the legacy support directory are mapped to the new directory when read; the journal is not rewritten.

Read-only commands use the legacy support directory when the Beaver directory does not exist. Migration is performed only before a command that can write.

## Clean

Clean and doctor use the same filesystem findings. Automatic rc edits retain the
existing conservative zsh-only rules. Broken links are moved only after the
link identity and missing target are checked again; cross-volume and permission
errors are reported by the existing exclusive Trash move. Manager ownership uses scanned prefixes and resolved ancestors. Brew ownership
requires an existing package directory; npm ownership requires an existing
package directory and a matching package.json bin name. Clean shares the
verified PATH-repair state with doctor and hides Apple cryptex paths.

Bulk removal history lists successful actions; failed actions remain in the append-only journal for recovery and diagnostics.

Major upgrades are marked high risk. The upgrade card does not define a --force flag, so an interactive major upgrade requires explicit selection and terminal confirmation; non-terminal major upgrades are never executed.

The Homebrew formula is a standalone Ruby template, so its required `desc`
metadata repeats the `TODO_FormulaDescription` draft from messages.go. A tap
loads the formula before it downloads the Go source and cannot read that
constant at formula-evaluation time.
