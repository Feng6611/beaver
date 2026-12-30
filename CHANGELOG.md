# Changelog

## 0.3.1 - 2026-12-30

- Check, update and remove npm global packages that belong to Homebrew's node.
  They were missing from Update without any notice.
- List npm packages whose prefix has no verified npm as not checked, with the
  reason.
- Leave npm packages with an install script to npm, and show the command to run.
  Beaver disables those scripts, which could leave a package broken. Removing
  such a package from Beaver can no longer be undone automatically.
- Accept command names such as `claude` in `beaver upgrade <name>`, not only
  package names.

## 0.3.0 - 2026-12-30

- Add an interactive terminal interface: running `beaver` in a terminal now
  opens a menu for Installed, Update, Duplicates and PATH. Piped output, `--json`,
  `--plan` and `--yes` behave as before.
- Search installed tools, inspect each copy, and see shell history and package
  evidence for whether a tool is in use.
- Mark several installations and review them together before a batch upgrade or
  removal. High-risk removals still need `--force` and a typed installation ID.
- Check the installed state after each package change and report anything that
  could not be verified.
- The interactive `beaver upgrade` list now starts with nothing selected.
- Ship a Homebrew bottle, so `brew install` no longer fails on an outdated Xcode.

## 0.2.1 - 2026-12-13

- Fix the release workflow so tagged builds publish the universal binary.

## 0.2.0 - 2026-12-13

- Rename the CLI to Beaver and migrate existing application state when needed.
- Consolidate the interface around overview, list, why, fix, remove, upgrade,
  and undo; provide shell completion and JSON output.
- Plan and undo eligible broken-link and shell PATH repairs.
- Add build version injection and document the JSON schema.

## 0.1.0

- Inspect command copies, PATH resolution, installation sources and references.
- Report duplicate installations and produce conservative fix plans.
- Add guarded package removal, upgrades, history and reversible actions.
