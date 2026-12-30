<p align="center"><img src="assets/logo.png" width="128" alt="Beaver"></p>

# Beaver

**Find out which command-line tools are on your Mac. Then inspect, fix, remove, upgrade, and undo them.**

You run `which node` and get a version you forgot you installed two years ago. You upgrade a CLI tool, open a new tab, and the old version is still running. Or you are about to set up a new Mac and want a single list of every tool currently on your machine.

Beaver builds one table across Homebrew, nvm, npm globals, pip, `.pkg` installers, python.org frameworks, Mac App Store apps, and bundled app binaries. It shows discovered copies, their origins, the first match on PATH and a preview of supported changes. Shell functions and aliases can override PATH.

Like a beaver clearing deadwood so water runs in one channel, Beaver clears extra `removable` install units, dead `PATH` entries, and broken links so each command resolves to one active copy. It is built as a complement to [Mole](https://github.com/tw93/Mole): Mole cleans disk space (caches, logs, app leftovers) and does not manage packages; Beaver manages tools and does no disk cleanup.

Beaver ships as a single Go binary with a Bubble Tea terminal interface.

<!-- GIF: terminal session running beaver, beaver why node, and beaver fix --plan -->

## Using the terminal interface

Open **Installed** to search with /, inspect with Enter, remove with R or update with U.
For commands with multiple installations, choose a path first. For example, selecting
tsc can target the typescript package in a specific Node installation. Unsupported
operations show the reason. High-risk removals still require an explicit --force and
a typed installation ID.

- **PATH / INSTALLS** shows the first PATH match, a shadowed copy or an off-PATH copy. Multiple paths to the same installation count once. Details can discover additional app bundles outside the initial inventory.
- **USED / IMPACT** shows the age of the last dated shell entry and the count of matching entries. An undated history shows only the count. Details include the shell and the number of subsequent records. Without a match, Beaver shows evidence about the displayed installation. **Needed by** counts distinct Homebrew dependents. **Shared** counts discovered commands in that installation. **Pkg history** means another command name from this installation appears in shell history, possibly under another version. **Requested** records installation intent. None of these establishes when the command was run. Unknown means insufficient evidence.
- **Privacy and limits** — Beaver reads up to the last 2 MiB each of ~/.zsh_history, ~/.bash_history and ~/.local/share/fish/fish_history locally. Counts describe simple command names across installations. Failed commands can count, while scripts, aliases and IDE tasks may be missed. No command lines are saved by the history reader. These signals never authorize a removal.
- **Review** — press Space in Installed to mark displayed installations, then R or U to review them together. Commands sharing an installation produce one action. Space toggles individual actions. Changing source, filter or library visibility clears marks. With no marks, R or U on a multi-install command opens the path picker. For high-risk batches, start with `beaver remove --force` and type each required ID. PATH can group repairs. Scroll through all review pages with Space before confirming. The final report lists recovery commands per reversible change. Reinstalling via Homebrew can yield a different version.
- **Verification** — after an interactive package change Beaver checks installed metadata without running the tool. An unverified result needs inspection before retrying. The journal records manager completion independently of this follow-up check.

## Quick start

Install via Homebrew:

```sh
brew install feng6611/tap/beaver
```

Or install from source with Go 1.27+:

```sh
go install github.com/Feng6611/beaver/cmd/beaver@latest
```

Or clone and build locally (outputs `bin/beaver`):

```sh
git clone https://github.com/Feng6611/beaver.git
cd beaver
make build
```

Optional shell completion (`zsh`, `bash`, or `fish`):

```sh
beaver completion zsh > "${fpath[1]}/_beaver"
```

Run `beaver` with no arguments for a read-only overview of multiple units, broken links, and `PATH` issues:

```
$ beaver
Overview                                                                  56 findings · 1957 scanned

  Multiple units
    pymupdf        3 units   ● pip-script unknown       ✓ 1 removable
    gemini         2 units   ● npm 0.39.1               ✓ 1 removable
    node +3        4 units   ● nvm 22.22.1              ! 3 review
    pip3           3 units   ● brew 3.13.1              ! 1 review  ◆ 2
    pip3.10        3 units   ● pip-script unknown       ! 1 review
    python3        3 units   ● brew 3.13.1              ! 1 review  ◆ 2
    idle3 +2       2 units   ● brew 3.13.1              ! 1 review  ◆ 1
    python3.10 +4  2 units   ● brew 3.10.16             ! 1 review
    · 18 more tools  (--all to expand)

  PATH
    ! /Applications/Docker.app  links: 12
    ! /Applications/Ollama.app  links: 1
    ! /Applications/Windsurf.app  links: 1
    ! ~/.nvm/versions/node/v20.9.0/lib/node_modules/@openai/codex/bin  links: 1
    ! ~/.nvm/versions/node/v22.22.1/lib/node_modules/@googleworkspace/cli  links: 1
    · ~/.local/bin  fixed (new shell)
    · /usr/bin/python  fixed (new shell)
    · 1 missing system paths  (--verbose to list)

  Next:  beaver fix --plan  ·  beaver why <cmd>
```

Inspect a single command with `beaver why <cmd>` to see every copy, its unit, its level, and what depends on it:

```
$ beaver why node
why node                                                                        14 copies · 10 units

  ● ~…e  22.22.1       nvm         active       running  unit: nvm-node:~/.nvm/versions/node/v22.22.1
    ↳ takes with it: @anthropic-ai/claude-code, @fission-ai/openspec, @getpaseo/cli +9
    ↳ version file ~/.nvm/alias/default
    ↳ used by launchd ~/Library/LaunchAgents/com.example.agent.plist
  ○ /usr/loc…bin/node  20.5.1        pkg         review       unit: pkg:org.nodejs.node.pkg
    ↳ takes with it: @modelcontextprotocol/server-github, context7-mcp-server, corepack +5
  ○ ~…e  20.9.0        nvm         review       unit: nvm-node:~/.nvm/versions/node/v20.9.0
    ↳ takes with it: @google/gemini-cli, @openai/codex, @raycast/api +10
  ○ ~…e  22.12.0       nvm         review       unit: nvm-node:~/.nvm/versions/node/v22.12.0
    ↳ takes with it: corepack, npm
  · 10 off-PATH  (--all to expand)

  PATH sources
    /usr/local/bin  /etc/paths:1

  Not checked: app internals, virtualenvs, crontab, project scripts.
  Next:  beaver fix --plan node
```

Preview changes before applying anything:

```
$ beaver fix --plan
fix --plan                                                                 dry run — nothing changed

  ✓ Broken links
    1  /Applications/Docker.app  links: 12
    2  /Applications/Ollama.app  links: 1
    3  /Applications/Windsurf.app  links: 1
    4  ~/.nvm/versions/node/v20.9.0/lib/node_modules/@openai/codex/bin  links: 1
    5  ~/.nvm/versions/node/v22.22.1/lib/node_modules/@googleworkspace/cli  links: 1

  ✓ Redundant units
    6  /opt/homebrew/bin/brew uninstall --formula pymupdf
    7  ~/.nvm/versions/node/v20.9.0/bin/npm --prefix ~/.nvm/versions/node/v20.9.0 uninstall --global @google/gemini-cli

  · Other units need review. Next:  beaver remove <cmd>
```

Preview available updates with `beaver upgrade --plan`:

```
$ beaver upgrade --plan
Available updates · partial
  ✓ Upgradable
     1  ·    @google/gemini-cli  npm         0.10.0 → 0.73.0
     2  ·    ast-grep            brew        0.41.1 → 0.51.3
     3  ·    exa-mcp-server      npm         3.0.5 → 3.5.2
     4  ·    fd                  brew        10.4.2 → 10.5.2
     5  ·    fzf                 brew        0.70.0 → 0.75.0
     6  ·    gh                  brew        2.88.0 → 2.106.1
     7  ·    go                  brew        1.27.4 → 1.27.5
     8  ·    lunarbar            brew cask   1.9.0 → 1.10.1
```

## What Beaver finds and how it decides

Beaver never executes the binaries it scans. It reads metadata from disk and reports only what it observes:

- **Recognized sources**: Homebrew formulae and casks, nvm Node versions, npm global packages (per Node prefix), `.pkg` installers (via `pkgutil` receipts, such as the nodejs.org installer), python.org Python frameworks, Mac App Store apps, pip-installed scripts, copies bundled inside `.app` bundles, and system binaries (`/usr/bin`, `/bin`, Command Line Tools). Anything else is labeled `manual` or `unknown`.
- **Metadata over guessing**: Versions and ownership come from `INSTALL_RECEIPT.json`, `package.json`, `Info.plist`, `pkgutil`, and directory names. Running processes come from `ps`.
- **PATH resolution**: Active status follows your current `PATH` from left to right. Running `beaver why <cmd> --trace-shell` spawns a clean `zsh` login shell (10 s timeout) to pinpoint the exact `file:line` in `.zshrc`, other startup files, or `/etc/paths` that added each entry.
- **Reference checks**: Before marking a unit `removable`, Beaver checks `~/Library/LaunchAgents`, MCP and agent configs (`~/.claude.json`, Claude Desktop config, `~/.cursor/mcp.json`, `~/.codex/config.toml`), VS Code and Cursor `settings.json`, shell startup files, shebangs in `~/bin` and `~/.local/bin`, project version files (`.nvmrc`, `.python-version`, `.tool-versions`), and Homebrew reverse dependencies from local receipts.
- **Explicit blind spots**: Beaver always prints what it did not check: app internals, virtualenvs, crontab, and project scripts. When no references are found, Beaver reports that nothing in the checked scope pointed to that unit; it never labels a tool "unused".

### Terms, levels, and symbols

Beaver uses consistent terms across its output:

- **copy**: One executable file on disk.
- **unit**: One install unit (an nvm Node version, a brew formula, a brew cask, an npm global package under one Node prefix, a `.pkg`, a python.org framework version, or a Mac App Store app).
- **active** (`●`): The copy your terminal runs.
- **shadowed** (`○`): On `PATH`, but behind the active copy.
- **off-PATH** (`·`): Installed on disk, not on `PATH`.
- **takes with it**: Other packages that disappear if you remove a unit (for example, global npm packages under an nvm Node version).

Each copy is assigned a level:

- **active** (`●`): Currently resolves first on `PATH`.
- **in-use**: Currently running or referenced in the checked locations.
- **review** (`!`): Needs your decision because it takes other packages with it, or is a `.pkg` or python.org framework.
- **removable** (`✓`): Managed by Homebrew, npm, or nvm, with no references found in the checked scope.
- **protected** (`◆`): System binaries.
- **app-bundled** (`◆`): Copies inside `.app` bundles.
- **untouched** (`◆`): Manual, unknown, or pip scripts that Beaver leaves alone.

## Safety and undo

- **Plan first**: `beaver fix --plan`, `beaver remove <cmd> --plan`, and `beaver upgrade --plan` are read-only previews. Before applying changes, Beaver prints the full list of commands and target files and asks for confirmation.
- **Re-scan before acting**: Right before executing each action, Beaver re-scans that unit. If its state changed since the plan was built, the action is skipped.
- **Allowlisted package manager commands**: Uninstalls and upgrades run through the original package manager and are checked against a strict allowlist: `brew uninstall|upgrade|install --formula|--cask <name>` and `npm --prefix <scanned prefix> uninstall|install --global <pkg>`.
- **Hard boundaries**: Beaver never uses `sudo`, never edits `/etc`, never permanently deletes files (it moves broken symlinks in `fix`, and shared data directories such as `~/.claude` when confirmed separately in `remove <cmd> --all --force`, to `~/.Trash`), never trusts a Homebrew tap for you, and never uninstalls `.pkg` installs, python.org frameworks, system binaries, or app-bundled copies (it prints manual instructions instead).
- **Protected shell startup edits**: Before commenting out a duplicate or missing `PATH` line, Beaver backs up the entire startup file, marks the line with `# beaver: disabled <date> <reason> :: <original line>`, and launches a fresh shell to verify that every valid `PATH` directory remains present and every active command still resolves to the same file. If verification fails, the backup is restored automatically.
- **Guardrails for `review` and `active` units**: Units that are `active`, take other packages with them, or have references require naming the unit explicitly with `beaver remove`, passing `--force`, and typing the unit ID in an interactive terminal. Without a TTY, only low-risk actions run, and only with `--yes`.
- **Execution log and `undo`**: Every action is written to `~/Library/Application Support/beaver/history.jsonl` before it runs. `beaver undo --list` displays past records with 8-character short IDs, and `beaver undo [<id>|last]` reverses a reversible record: Homebrew reinstalls the package (version may differ), npm reinstalls the original version (not available for packages with an install script), Trash moves are restored if the original path is free, and shell startup files are restored from backup. Upgrades cannot be undone.

## Commands

```
beaver [--verbose] [--json]                                   overview of findings (multiple units, broken links, PATH) + Next
beaver list [--source <name>] [--all] [--json]                inventory of installed tools and source counts
beaver why <cmd> [--all] [--trace-shell] [--json]             all copies of one command: source, unit, level, references, takes with it
beaver fix [<cmd>] [--only links|path|units] [--plan] [--yes] [--verbose] [--json]
                                                              fix broken links, PATH declarations in rc files, and redundant units
beaver remove <cmd> [--unit <id>|--all] [--force] [--plan] [--yes] [--json]
                                                              remove a specific installation unit through its package manager
beaver upgrade [<name>...] [--plan] [--all] [--refresh] [--yes] [--json]
                                                              check for and install updates (interactive in TTY; --plan for list)
beaver undo [<id>|last] [--list] [--yes] [--json]             view history (--list) or undo a reversible action
beaver completion zsh|bash|fish                               print a shell completion script
beaver <command> --help                                       help for one command
beaver --version | --help
```

### Fix

`beaver fix` processes three groups in order, and every change is either reversible or protected by shell verification:

1. **Broken links**: Symlinks in `PATH` directories whose target no longer exists and that no package manager owns are moved to `~/.Trash`. If Homebrew owns them, Beaver leaves them alone and suggests `brew cleanup`.
2. **PATH declarations in rc files**: Duplicate or missing `PATH` entries in shell startup files are commented out using the backup and fresh-shell verification rule above. Missing directories in `/etc/paths` or `/etc/paths.d` are reported only, because editing them requires `sudo`.
3. **Redundant units**: Units marked `removable` are uninstalled through their package manager. Units marked `review`, `active`, or carrying `takes with it` dependencies are excluded; use `beaver remove <cmd>` for those.

Pass `--only links|path|units` (comma-separated) to limit scope, or `beaver fix <cmd>` to scope fixes to a single command without touching global `PATH` lines. In a non-TTY environment, `beaver fix --yes` applies only low-risk items (broken links and `removable` units), skips `PATH` edits, and exits `11`.

### Upgrades

- **Original package managers**: Updates run through `brew upgrade` or `npm --prefix <prefix> install --global`.
- **Interactive and non-TTY behavior**: `beaver upgrade --plan` prints available updates without making changes. The interactive list starts unchecked. Select packages with Space and review each version, location and manager command before upgrading. In a non-TTY environment, `beaver upgrade --yes` applies patch and minor updates only; major updates are always skipped in non-TTY (even when named explicitly) and cause exit `11`.
- **Excluded items**: Beaver lists but never upgrades nvm Node versions themselves, self-updating apps (Sparkle or casks with `auto_updates`), items from untrusted Homebrew taps, or Mac App Store apps (use the App Store). npm packages under a prefix without a verified npm are listed as not checked, with the reason. npm packages with an install script (`preinstall`, `install`, `postinstall` or a native build) are listed with the npm command to run, because Beaver disables install scripts.
- **Caching**: Update checks are cached for 15 minutes (Homebrew and `mas`) and 6 hours (npm). Pass `--refresh` to bypass the cache.

### Scripting and JSON output

- **Exit codes**: `0` success (or nothing to do / `--plan` success), `1` error or not found, `2` usage error (including non-TTY write commands without `--plan`/`--yes`), `10` findings (bare `beaver` only), `11` partial completion (partial scan or items skipped by policy).
- **Colors**: Enabled only in a TTY when `NO_COLOR` is unset; symbols carry the full meaning without color.
- **JSON envelope**: `--json` wraps output as `{"schema": 1, "scan_status": "complete|partial", ...}`. Fields are only added, never changed. Schemas are documented in [Docs/JSON.md](Docs/JSON.md).

## FAQ

**How is Beaver different from Mole?**
They handle separate layers: Mole cleans disk space (caches, logs, and app leftovers) and does not manage packages, while Beaver inventories and manages CLI tools without touching caches or logs.

**Will Beaver delete my `.pkg` or python.org installs?**
No, Beaver refuses to uninstall `.pkg` installers, python.org frameworks, system binaries, or app-bundled tools. It flags them and explains the manual steps instead.

**Can Beaver run in scripts or agent workflows?**
Yes, `--plan` commands and `--json` output work non-interactively. Without a TTY, `--yes` runs only low-risk actions: `beaver fix --yes` applies broken-link moves and `removable` unit uninstalls while skipping `PATH` edits (exiting `11`), and `beaver upgrade --yes` applies patch and minor updates while skipping major updates (exiting `11`). Units in the `review` group, `active` units, and major upgrades require an interactive terminal.

**Why does `beaver list` not show every single binary on my Mac?**
By default `beaver list` shows every tool from non-system sources (Homebrew, nvm, npm, pip scripts, `.pkg`, manual, app-bundled, and so on) and only counts system tools (`/usr/bin`, `/bin`, Command Line Tools) in the `Sources` line. Pass `--all` to include system tools in the list, or `--source <name>` to filter to one source.

## About

I am [chenfeng](https://github.com/Feng6611), an indie developer building small, permission-light Mac utilities like [Command Reopen](https://commandreopen.com) and Obsidian plugins.

## Privacy

Beaver collects no telemetry and makes no network requests on its own. Only the underlying package managers (`brew outdated`, `npm outdated`, `mas outdated`, and upgrade commands) go online when you check or install updates.

Read-only commands (`beaver`, `list`, `why`, `undo --list`, and all `--plan` commands) write nothing outside `~/Library/Caches/beaver/`. Write commands only touch:

- `~/Library/Caches/beaver/`
- `~/Library/Application Support/beaver/` (history and startup backups)
- Shell startup files (only under the backup and verification rules above)
- `~/.Trash` (broken symlinks moved by `fix`, and shared data directories moved by `remove <cmd> --all --force` after separate confirmation)
- Files managed by the package manager you authorized

## License

MIT — see [LICENSE](LICENSE).
