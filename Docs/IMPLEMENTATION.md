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
  shell. `why <cmd> --trace-shell` explicitly runs `zsh -xlic exit` with closed
  stdin and the centralized 10-second timeout. It may execute user startup code,
  exactly as starting a terminal does, and warns before execution. Expanded PATH
  assignments and path arrays establish first appearances and inherited entries.
  Nonstandard PS4 formats remain unrecognized rather than guessed.
- Tools are defined by PATH command names. list/doctor never walk application
  trees; why matches only those names and requires Mach-O or shebang headers for
  embedded copies. Deep why discovery is bounded, supplemented by exact ps paths.
  Source statistics count executable copies, not all installed apps/packages.
  Broad text and JSON views show tools with multiple distinct real files; why
  and list --all retain aliases. Formula reference queries use four readers.
- Cask bundle association uses an exact lowercased bundle-name/token match. Casks
  whose tokens differ from bundle names need stronger metadata association.
- pkgutil ownership is probed for /usr/local and Python Framework executables;
  arbitrary installer destinations are not exhaustively indexed. Nonzero
  pkgutil results are treated as no ownership evidence; timeouts are partial.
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
