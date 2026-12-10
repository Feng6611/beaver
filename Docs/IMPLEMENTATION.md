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

- Production deliberately skips interactive/login shell execution: startup files
  can execute node through nvm and write HOME through compinit. It falls back to
  the process PATH, reads static declarations, and returns partial/11. Therefore
  login PATH, live aliases/functions and inherited origins are not verified.
  The shell runner/parser paths are injectable for tests, but are not enabled by
  the CLI. The trace parser does not yet establish inherited origins.
- Discovery uses bounded directory depths recorded in report notes, plus exact
  running executable paths. It cannot guarantee every deeply embedded executable
  was enumerated. Source statistics currently count executable copies, not all
  installed GUI applications and packages.
- Cask bundle association uses an exact lowercased bundle-name/token match. Casks
  whose tokens differ from bundle names need stronger metadata association.
- pkgutil ownership is probed for /usr/local and Python Framework executables;
  arbitrary installer destinations are not exhaustively indexed. Nonzero
  pkgutil results are treated as no ownership evidence; timeouts are partial.
- Python package impact counts directory entries, not installed distributions.
  The Framework release is parsed from the numeric Info.plist prefix. App release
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
