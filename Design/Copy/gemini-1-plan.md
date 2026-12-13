# Implementation Plan: Beaver README.md & COPY-launch.md

## Goal Description
Draft two launch-ready markdown documents for **Beaver** (`beaver`), an open-source macOS command-line tool written in Go (standard library only):
1. `README.md` — aimed at Mac developers landing from GitHub, search, or Homebrew who need to understand what Beaver does, whether it is safe, how to install it, what to run first, and how the commands work.
2. `COPY-launch.md` — containing the tagline, GitHub repo description, GitHub topics, Homebrew formula `desc`, native Simplified Chinese one-liner, and a brief style-decisions note for the owner.

When approved, both documents will be output in one reply using the exact `=====README.md=====` and `=====COPY-launch.md=====` markers with no extra text.

---

## Proposed Changes

### Document 1: `README.md`
Structured for a 30-second scan followed by a skimmable reference:
- **Opening (Pain First + Positioning)**:
  - Lead with concrete developer pain (`which node` pointing to the wrong binary, upgrades that do not change the active version, or inventorying tools before migrating to a new Mac).
  - State what Beaver does in plain terms: find every copy of every CLI tool across sources, show which one runs, then remove extras, clean leftovers, upgrade through the original package manager, and fix `PATH`.
  - Include one brief, fair comparison to [Mole](https://github.com/tw93/Mole) ("Mole cleans the disk, Beaver manages the tools") and at most one light sentence of the waterway/deadwood naming story (no puns, no unverified claims).
- **Quick Start & Install**:
  - Install options (`brew install feng6611/tap/beaver`, `go install github.com/Feng6611/beaver/cmd/beaver@latest`, clone + `make build`).
  - First commands (`beaver doctor`, `beaver why node`, `beaver fix --plan`) with verbatim CLI output blocks and an HTML comment noting where a terminal GIF can be added later.
- **How It Works & What It Recognizes**:
  - Bullet list of recognized sources (Homebrew formulae/casks, nvm, npm globals, `.pkg` via `pkgutil`, python.org frameworks, Mac App Store, pip scripts, app-bundled, system, `manual`/`unknown`).
  - Fact-based scanning rules (metadata only, never runs scanned binaries; `ps` for running processes; left-to-right `PATH` + `why --trace-shell` via clean `zsh` login shell with 10s timeout).
  - Explicit reference checks (`~/Library/LaunchAgents`, MCP/agent configs, VS Code/Cursor `settings.json`, shell startup files, shebangs in `~/bin` and `~/.local/bin`, `.nvmrc`/`.python-version`/`.tool-versions`, Homebrew reverse dependencies) and explicit unchecked scope (app internals, virtualenvs, crontab, project scripts).
- **Terminology, Levels & Symbols**:
  - Exact CLI terms (`copy`, `unit`, `active`, `shadowed`, `off-PATH`, `takes with it`), levels (`active`, `in-use`, `review`, `removable`, `protected`, `app-bundled`, `untouched`), and symbols (`●`, `○`, `·`, `◆`, `!`, `✓`, `↳`).
- **Safety & Undo**:
  - Dry-run `--plan` previews, re-scan before each action, allowlisted package manager commands, no `sudo`, no `/etc` edits, `~/.Trash` instead of deletion, no auto-trusting Homebrew taps, no uninstalling `.pkg`/python.org/system/app-bundled tools.
  - Shell startup edit protections (full backup, `# beaver: disabled <date> <reason> :: <original line>` marker, fresh-shell verification, automatic restore on failure).
  - `review` unit guardrails (explicit unit ID, `--force`, typing unit ID in a TTY; non-TTY runs only low-risk actions with `--yes`).
  - `history.jsonl` and `undo` behavior.
- **Command Reference, `clean`, `upgrade`, & Scripting**:
  - Exact command table/list matching the fact brief (no extra flags).
  - `clean` scope (broken symlinks to `~/.Trash` unless Homebrew-owned, missing `PATH` lines commented out, `/etc/paths` reported only).
  - `outdated` / `upgrade` / `update` behavior (patch/minor default, `--only` for major, exclusions, cache TTLs, non-undoable).
  - Exit codes (`0`, `1`, `2`, `10`, `11`), `NO_COLOR`/TTY rules, and `--json` envelope (`{"schema": 1, "scan_status": "complete|partial", ...}` + link to `Docs/JSON.md`).
- **FAQ**:
  - Concise Q&A where every answer starts with a standalone summary sentence.
- **Footer (Exact Order)**:
  - `## About` (written in first-person "I" by chenfeng, mentioning Command Reopen and Obsidian plugins, no donation links)
  - `## Privacy` (no telemetry, no network calls by Beaver itself, exact write locations)
  - `## License` (MIT, noted as pending owner confirmation)

---

### Document 2: `COPY-launch.md`
1. **Tagline**: Single sentence.
2. **GitHub repository description**: ≤ 350 characters, with exact character count printed below it.
3. **GitHub topics**: Lowercase, hyphenated, ≤ 20 topics.
4. **Homebrew formula `desc`**: ≤ 80 characters, no leading article ("A", "An", "The"), no trailing period, no "Beaver", with exact character count printed below it.
5. **Simplified Chinese one-sentence introduction**: Native Chinese phrasing, no hype terms (`赋能`/`一站式`/`强大`/`轻松`), full-width Chinese punctuation, half-width spaces around Latin words.
6. **Style notes for the owner**: 3–6 bullets explaining the README structure and tone choices.

---

## Verification Plan
Before delivering the final output:
1. **Constraint & Style Audit**: Verify zero banned words/phrases, no rhetorical questions, no emoji, at most one em dash per paragraph, no marketing triplets, and first-person singular ("I") in `README.md`.
2. **Fact & Command Audit**: Verify all CLI flags, exit codes, paths, levels, terms, and verbatim output blocks match the fact brief with no invented features or claims.
3. **Character Count & Format Audit**: Verify exact character counts for the GitHub description (≤ 350) and Homebrew `desc` (≤ 80), and confirm the final reply contains only the `=====README.md=====` and `=====COPY-launch.md=====` sections.
