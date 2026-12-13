# Beaver 对外文案（launch）

> 起草：Gemini（agy CLI，--mode plan），原始输出与提示词见 `Design/Copy/`；主 agent 只做事实核对，未改措辞。安装命令与 License 待 owner 确认。

## 1. Tagline
Find every CLI tool on your Mac, see which copy runs, and preview removals, cleanups, upgrades, and PATH fixes before anything changes.

## 2. GitHub Repository Description
Find every CLI tool on your Mac across Homebrew, nvm, npm, pip, and .pkg installers, see which copy actually runs, and remove extras, clean leftovers, upgrade packages, and fix PATH.

Character count: 182 / 350

## 3. GitHub Topics
`macos`, `cli`, `go`, `homebrew`, `nvm`, `npm`, `path`, `developer-tools`, `command-line-tool`, `path-management`, `devtools`, `zsh`

## 4. Homebrew Formula `desc`
`Find CLI tools across sources, and manage Homebrew, nvm, npm, and PATH`

Character count: 70 / 80

## 5. Simplified Chinese One-Sentence Introduction
找出 macOS 上来自 Homebrew、nvm、npm、pip 等来源的命令行工具，看清哪一份实际生效，并在可预览的前提下完成升级，以及可撤销的删除、清理与 PATH 修复。

## 6. Style Decisions Note (for the owner)
- **Pain first, 30-second scan**: Opened with the exact symptoms (`which node` mismatch, stale versions after upgrades, pre-migration inventory) and placed install + verbatim output right below so developers immediately see what Beaver prints and how it works.
- **Trust before features**: Dedicated an explicit section to metadata-only scanning, unchecked blind spots, command allowlists, shell startup verification, and `undo`—backed by concrete file paths (`history.jsonl`, `INSTALL_RECEIPT.json`, `~/.Trash`) instead of vague safety claims.
- **Consistent CLI vocabulary**: Kept your exact terms (`copy`, `unit`, `active`, `shadowed`, `off-PATH`, `takes with it`), levels, and symbols (`●`, `○`, `·`, `◆`, `!`, `✓`, `↳`) aligned between the prose and the verbatim terminal samples.
- **Fair positioning with Mole**: Framed Mole as complementary in one sentence without implying any gap on Mole's part, and kept the waterway/deadwood naming story to a single light sentence.
- **Placeholder install paths**: Kept the Homebrew tap, `go install`, `git clone`, and `Docs/JSON.md` links clearly marked as pending release so you only need to verify them before publishing.
