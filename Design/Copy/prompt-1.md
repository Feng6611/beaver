# Task

You are the copywriter for an open-source macOS command-line tool called **Beaver** (command: `beaver`).
You decide the style, the structure, what to include and what to leave out. Write in English.

Produce two documents in one reply, in this exact order, separated by the marker lines shown:

```
=====README.md=====
<the full README.md>
=====COPY-launch.md=====
<the launch copy file>
```

Output nothing else: no preface, no explanation, no "Here is".

Readers:
- README: a Mac developer who landed on the GitHub repo from a link, a search, or a Homebrew listing.
  They have many command-line tools installed (Homebrew, nvm, npm global packages, pip, python.org installers,
  AI coding CLIs such as claude, codex, gemini). Something went wrong: `which node` is not the one they expected,
  an upgrade did not change the version, or they want an inventory before moving to a new Mac.
  In about 30 seconds they want to know: what does this do, is it safe to run on my machine, how do I install it,
  what is the first command to type. Then they skim the command reference.
- Launch copy: the GitHub repo sidebar, the Homebrew formula, and short announcements.

# Fact brief (use only these facts; do not invent features, numbers, or comparisons)

## What it is
- Beaver is an open-source macOS CLI. Single binary, written in Go, standard library only.
- Owner's positioning, in their own words (translated from Chinese): "First, find out which command-line tools are on the Mac.
  Then manage them: remove, clean, upgrade, and fix."
- Find: it builds one table across sources: for each command, how many copies exist, where each copy came from,
  and which copy actually runs in the terminal.
- Manage: remove extra copies by install unit (showing what each removal takes with it first), clean leftovers
  tools left behind, upgrade through the original package manager, and fix PATH order and duplicates.
  Every change is planned first and recorded so it can be undone (except upgrades).
- Relationship to Mole (https://github.com/tw93/Mole, a popular macOS cleanup CLI by tw93): complementary.
  Owner's line: "Mole cleans the disk, Beaver manages the tools." Beaver does no disk cleanup: no caches, no logs.
  Mole explicitly does not do package management. Be fair to Mole; do not imply it lacks anything it does not aim to do.

## Sources it recognizes
Homebrew formulae and casks; nvm Node versions; npm global packages (per Node prefix); `.pkg` installers
(via `pkgutil` receipts, e.g. the nodejs.org Node installer); python.org Python frameworks; Mac App Store apps;
pip-installed scripts; copies bundled inside apps; system copies (`/usr/bin`, `/bin`, Command Line Tools);
anything else is `manual` or `unknown`.

## How it decides (facts, not guesses)
- Scanning does not run the programs it scans. Versions and owners come from metadata: Homebrew
  `INSTALL_RECEIPT.json`, `package.json`, `Info.plist`, `pkgutil`, directory names. Running status comes from `ps`.
- "Which copy runs" follows the current PATH left to right. `why --trace-shell` additionally traces where each PATH
  entry was added (file:line in `.zshrc` etc., or `/etc/paths`) using a clean `zsh` login shell with a 10 s timeout.
- References it checks: `~/Library/LaunchAgents`, MCP/agent configs (`~/.claude.json`, Claude Desktop config,
  `~/.cursor/mcp.json`, `~/.codex/config.toml`), VS Code and Cursor `settings.json`, shell startup files,
  shebangs in `~/bin` and `~/.local/bin`, project version files (`.nvmrc`, `.python-version`, `.tool-versions`),
  and Homebrew reverse dependencies from local receipts.
- It always states what it did not check: app internals, virtualenvs, crontab, project scripts.
  "No references found" is never presented as "unused".
- Terms used in the CLI output (keep identical in the README):
  copy (one executable file), unit (one install unit: an nvm Node version, a brew formula, a brew cask, an npm global
  package under one Node prefix, a pkg, a python.org framework version, a Mac App Store app), active (the copy the
  terminal runs), shadowed (on PATH but behind the active copy), off-PATH, takes with it (what a removal also removes,
  e.g. the global npm packages under a Node version).
- Levels shown per copy: `active`, `in-use` (running or referenced), `review` (needs your decision: has things it takes
  with it, or is a pkg / python.org framework), `removable` (managed by brew/npm/nvm and nothing found referencing it
  in the checked scope), `protected` (system), `app-bundled`, `untouched` (manual/unknown/pip scripts; Beaver leaves them alone).

## Commands (exact syntax; do not add flags)
```
beaver list [--all] [--json]                      every tool grouped by command; default shows only tools with several units + counts by source
beaver why <cmd> [--json] [--trace-shell]         all copies of one command: source, version, level, references, what it takes with it
beaver doctor [--json]                            tools with several units + PATH problems (duplicates, missing dirs, entries that are files)
beaver fix --plan [<cmd>] [--json]                read-only preview: what can be done, what needs your decision, what is kept
beaver fix [--yes]                                apply the "can do" group: PATH fixes + removable units, confirmed per group
beaver remove <cmd> [--unit <id> | --all] [--force] [--yes]   uninstall extra units of one command through their package manager
beaver clean --plan [--json]                      read-only preview of leftovers (see below)
beaver clean [--yes]                              apply the clean plan
beaver outdated [--all] [--json] [--refresh]      list available updates (Homebrew, each nvm/pkg npm prefix, mas if installed)
beaver upgrade --plan | --apply [--only <name>...] [--yes]   non-interactive upgrade, for scripts and agents
beaver update                                     interactive: check, pick by number, confirm, run
beaver history [--json]                           execution history
beaver undo [<id>] [--yes]                        undo the latest (or a given) reversible record
beaver completion zsh|bash|fish                   print a shell completion script
beaver <command> --help                           help for one command
beaver --version | --help
```
Exit codes: 0 ok, 1 error, 2 usage, 10 findings, 11 partial scan.
Colors only in a TTY and only when `NO_COLOR` is not set; symbols carry the meaning without color.
`--json` output is wrapped as `{"schema": 1, "scan_status": "complete|partial", ...}`; fields are only added, never changed.
(A `Docs/JSON.md` schema document is planned; you may link to it.)

## `clean` (new in this release)
Only things tools left behind that no longer work. Everything is reversible.
- Broken symlinks in PATH directories whose target no longer exists and that no package manager records
  → moved to `~/.Trash`. If Homebrew owns them, Beaver does not touch them and prints `brew cleanup` as the next step.
- PATH lines in shell startup files that add a directory that does not exist → the line is commented out (same rule as `fix`).
- Missing directories listed in `/etc/paths` or `/etc/paths.d` → reported only (changing them needs sudo; Beaver never uses sudo).

## Upgrades
- Delegated to the original package manager (`brew upgrade`, `npm --prefix <prefix> install --global`).
- Default selection: patch and minor updates. Major updates are listed but not selected; select them by name with `--only`,
  and they need confirmation in a terminal.
- Listed only, never upgraded: nvm Node versions themselves, apps that update themselves (Sparkle, casks with auto_updates),
  items from untrusted Homebrew taps (Beaver never trusts a tap for you), Mac App Store updates (use the App Store).
- Update checks are cached: Homebrew and mas 15 minutes, npm 6 hours; `--refresh` ignores the cache.
- Upgrades cannot be undone.

## Safety rules (these are the trust core; state them plainly)
- Plan first. `fix --plan`, `clean --plan`, `upgrade --plan` change nothing. Before running, Beaver shows the full list
  with exact commands or file targets and asks for confirmation.
- Before each action it re-scans that unit; if the result changed since the plan, that action is skipped.
- Uninstalls and upgrades go through the package manager that installed the unit. Every write command is checked
  against an allowlist: `brew uninstall|upgrade|install --formula|--cask <name>`, `npm --prefix <scanned prefix> uninstall|install --global <pkg>`, `mas upgrade <id>`.
- Never: sudo; editing `/etc`; deleting files (it moves them to `~/.Trash`); trusting a Homebrew tap;
  uninstalling `.pkg` installs, python.org frameworks, system or app-bundled copies (it explains the manual steps instead).
- Shell startup file edits: the whole file is backed up first; only one line is commented out, with a marker
  `# beaver: disabled <date> <reason> :: <original line>`; a fresh shell then verifies that every valid PATH directory is
  still there and every active command still resolves to the same file; otherwise the backup is restored automatically.
- Units in the "needs your decision" group (they have references or take other packages with them) need the unit named
  explicitly, `--force`, and typing the unit ID in a terminal. Without a TTY, only low-risk actions run, and only with `--yes`.
- History: `~/Library/Application Support/beaver/history.jsonl`. Each record is written before the action runs.
  Undo: Homebrew reinstalls the same package (version may differ), npm reinstalls the original version,
  Trash moves go back if the original path is still free, startup files are restored from backup.

## Privacy
- No telemetry. Beaver itself makes no network requests. Only the package managers it calls for update checks
  (`brew outdated`, `npm outdated`, `mas outdated`) and for upgrades go online.
- It writes only to: `~/Library/Caches/beaver/`, `~/Library/Application Support/beaver/` (history and backups),
  shell startup files (only under the rule above), `~/.Trash`, and whatever the package manager itself changes.
- List, why, doctor, outdated and all `--plan` commands write nothing outside the cache directory.

## Install (PLACEHOLDERS, not yet published; write them, the owner will verify before release)
- Homebrew: `brew install feng6611/tap/beaver`
- From source with Go 1.27+: `go install github.com/Feng6611/beaver/cmd/beaver@latest`
- Or clone and `make build` (binary at `bin/beaver`).
- Repository: https://github.com/Feng6611/beaver

## Real output (trimmed; home folder shown as `~`; one LaunchAgent name anonymized)
```
$ beaver why node
why node                                                                        14 copies · 10 units

  ● ~/.nvm/versions/node/v22.22.1/bin/node            22.22.1       nvm         active       running
    ↳ takes with it: @anthropic-ai/claude-code, @openai/codex, typescript +9
    ↳ version file ~/.nvm/alias/default
    ↳ used by launchd ~/Library/LaunchAgents/com.example.agent.plist
  ○ ~/.nvm/versions/node/v20.9.0/bin/node             20.9.0        nvm         review
    ↳ takes with it: @google/gemini-cli, @raycast/api, pnpm +10
  ○ ~/.nvm/versions/node/v22.12.0/bin/node            22.12.0       nvm         review
    ↳ takes with it: corepack, npm
  ○ /usr/local/bin/node                               20.5.1        pkg         review
    ↳ takes with it: @modelcontextprotocol/server-github, context7-mcp-server, corepack +5
  · 10 off-PATH  (--all to expand)

  PATH sources
    /usr/local/bin  /etc/paths:1

  Not checked: app internals, virtualenvs, crontab, project scripts.
  Next:  beaver fix --plan node
```
```
$ beaver doctor
doctor                                                                    35 findings · 1957 scanned

  Multiple units
    pymupdf        3 units   ● pip-script unknown       ✓ 1 removable
    gemini         2 units   ● npm 0.39.1               ✓ 1 removable
    node +3        4 units   ● nvm 22.22.1              ! 3 review
    python3        3 units   ● brew 3.13.1              ! 1 review  ◆ 2
    · 22 more tools  (--all to expand)

  PATH
    · ~/.local/bin  fixed (new shell)
    · 4 missing system paths  (--verbose to list)

  Next:  beaver fix --plan  ·  beaver why <cmd>
```
```
$ beaver fix --plan
fix --plan                                                                 dry run — nothing changed

  ✓ Removable (no refs found)
    1  /opt/homebrew/bin/brew uninstall --formula pymupdf  reversible
       ↳ pymupdf 1.25.1_2 · /opt/homebrew/Cellar/pymupdf/1.25.1_2/bin/pymupdf
    2  ~/.nvm/versions/node/v20.9.0/bin/npm --prefix ~/.nvm/versions/node/v20.9.0 uninstall --global @google/gemini-cli  reversible
       ↳ gemini 0.10.0 · ~/.nvm/versions/node/v20.9.0/bin/gemini

  ! Needs manual decision
    node 20.9.0 (nvm) ~/.nvm/versions/node/v20.9.0  takes with it: @google/gemini-cli, @openai/codex, @raycast/api +10
    node 20.5.1 (pkg) /usr/local  takes with it: @modelcontextprotocol/server-github, context7-mcp-server, corepack +5
    python3 3.10.4 (manual) /Library/Framewo…rk/Versions/3.10  referenced by ~/Library/Application Support/Code/User/settings.json

  ◆ 38 kept untouched  (--verbose to list)
```
If you use a sample, copy it verbatim (you may cut lines, not change them). The symbols: `●` active, `○` shadowed,
`·` off-PATH, `◆` cannot be changed, `!` needs your decision, `✓` can be handled, `↳` evidence.

## Name story (use it or not; your call)
Beaver was chosen from a naming round. A beaver patrols its waterway, clears deadwood, and repairs the dam so the
water runs in one channel. Mapping: clearing deadwood = removing extra copies and dead PATH entries; one channel =
one active copy per command on PATH. Mole works underground (disk), Beaver works on the water (tools).
Do NOT claim the "beavers find leaks by the sound of running water" story; it is unverified and is the opposite of
a tool that reports only facts. Weakness the owner knows about: a beaver does not "count", so "find" must be carried
by plain wording, not by the metaphor. At most one light sentence of story; no puns.

## Author (for the README footer)
- Built by chenfeng: https://github.com/Feng6611. Indie developer. Other work: small, permission-light Mac apps such as
  Command Reopen (https://commandreopen.com), and Obsidian plugins.
- The README speaks in first person singular ("I"), never "we". (The CLI output itself uses no "I"/"we"/"you";
  that rule is for terminal text only.)
- No donation or funding links.
- License: MIT (pending owner confirmation; mark it as such only in the License section if you think that helps,
  otherwise just say MIT and the owner will check).

# What not to say
- No features beyond the fact brief. No benchmarks or speed claims. No "safe to delete" without scope; no "unused".
- No claims about Mole beyond: it cleans disk space (caches, logs, app leftovers) and does not manage packages.
- Do not say Beaver is signed or notarized. Do not give a macOS version requirement.
- Banned words: powerful, seamless, seamlessly, blazing fast, best-in-class, cutting-edge, revolutionary, game-changer,
  effortless, robust, unleash, elevate, supercharge, delve, leverage, pivotal, crucial, empower, "Say goodbye to",
  "Whether you're...". No "It's not just X, it's Y". No rhetorical questions. No emoji. At most one em dash per paragraph.
- No marketing triplets ("fast, simple, and safe").

# README conventions from the owner's other repos (follow unless you have a reason not to)
- Pain first: let the reader recognise their problem before the feature list.
- Every claim backed by a fact, a file name, or real output.
- Bullets over paragraphs; in feature bullets, bold the first words.
- FAQ answers start with a sentence that answers on its own.
- Be honest about limits (what is not checked, what it will not uninstall).
- Footer order: `## About` (author + links) → `## Privacy` (may be earlier if you judge it belongs with safety) → `## License`.
- Images: none exist yet. Do not reference image files. You may suggest where a GIF would go with an HTML comment.

# COPY-launch.md must contain
1. Tagline: one sentence.
2. GitHub repository description: at most 350 characters.
3. GitHub topics: lowercase, hyphenated, at most 20.
4. Homebrew formula `desc`: at most 80 characters, must not start with an article ("A", "An", "The"),
   must not end with a period, should not contain the formula name "Beaver". (Homebrew audit rules.)
5. One-sentence introduction in Simplified Chinese, written natively in Chinese (not translated from your English):
   plain tool register, no 赋能/一站式/强大/轻松, Chinese full-width punctuation, a half-width space between Chinese and Latin words.
6. A short note (3–6 bullets) explaining your style decisions for the README, addressed to the owner.
Show the character count after items 2 and 4.
