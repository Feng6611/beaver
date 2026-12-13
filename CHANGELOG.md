# Changelog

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
