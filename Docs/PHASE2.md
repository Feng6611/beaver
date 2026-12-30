# 阶段二：执行动作（remove / fix / update / history / undo）

阶段一的事实模型、安装单元与 `internal/rules` 的单元评估不变；阶段二只在其上加“执行”。
本文件与 SPEC.md 冲突时以本文件为准，并回写 SPEC.md。产品名未定，代码里不要硬编码名字以外的品牌文字。

## 1. 安全原则（新增，不可违反）

1. **单一执行出口**：所有改动机器的操作都是 `model.Action`，只经过 `internal/apply.Apply(action)` 执行。别处不得调用会写入的命令或写文件。
2. **动作只来自评估**：Action 只能由 `rules` 对安装单元的评估生成；执行前**重新扫描并重新评估**该单元（防止扫描与执行之间状态变了），结果不同就中止该条并说明。
3. **委托原安装器**：卸载与升级只调用原包管理器。允许的写命令白名单（参数逐个校验，与只读白名单分开）：
   - `brew uninstall --formula|--cask <name>`、`brew upgrade --formula|--cask <name>`、`brew install --formula|--cask <name>`（仅 undo）
   - `npm --prefix <prefix> uninstall --global <pkg>`、`npm --prefix <prefix> install --global <pkg>@<version>`（prefix 必须是扫描到的 nvm/pkg/Homebrew node 前缀）
   - `mas upgrade <id>`（仅当 mas 已安装）
   - 环境变量固定：`HOMEBREW_NO_AUTO_UPDATE=1`、`HOMEBREW_NO_INSTALL_CLEANUP=1`、`HOMEBREW_NO_ENV_HINTS=1`。
4. **永不**：sudo；卸载 pkg、python.org Framework、system、app-bundled 单元（只给说明与手动步骤）；修改 `/etc`；删除文件（只移到 `~/.Trash`）；自动信任 brew tap。
5. **确认**：每次执行前显示完整清单（命令原样）并要求确认。非 TTY 时：risk=low 的动作需 `--yes`；medium 及以上一律拒绝。带引用或连带的单元（决定组）必须显式点名该单元 + `--force` + TTY 输入单元名确认。
6. **可写位置**（替换 SPEC 原则中“只写缓存”）：`~/Library/Caches/<app>/`、`~/Library/Application Support/<app>/`（history 与备份）、用户 shell 启动文件（只按 §3 规则）、`~/.Trash`。
7. **先备份后修改，可撤销**：每个动作执行前写 history 记录（状态 pending），完成后更新为 done/failed，并记录撤销方法。

## 2. 命令

| 命令 | 作用 |
|---|---|
| `remove <cmd> [--unit <id>] [--all] [--force] [--yes]` | 卸载某命令的多余安装单元。默认只处理“可做组”的单元；`--unit` 指定决定组单元（需 `--force`）；`--all` 卸载该工具全部可卸单元（含 active 那份，需 `--force`），并单独询问共享数据目录。 |
| `fix [--yes]` | 执行 `fix --plan` 的“可做组”：PATH 修复（§3）+ 可卸单元。逐组确认。 |
| `outdated [--json] [--refresh]` | 列出可更新项，只读。 |
| `update` | 交互：扫描 → 并发检查版本 → 分组清单（默认勾选按 §4 策略）→ 选择 → 执行清单 → 确认 → 执行。 |
| `upgrade --plan \| --apply [--only <name>...] [--yes]` | 非交互版，给 cron/agent：只执行默认勾选的（patch/minor）；major 必须 `--only` 点名。 |
| `history [--json]` | 列出执行记录。 |
| `undo [<id>]` | 撤销最近一条（或指定一条）可撤销记录，需确认。 |

`fix --plan` 保留为只读预览；`fix` 不带 `--plan` 才执行。

## 3. 动作类型与撤销

| 动作 | 执行 | 撤销 |
|---|---|---|
| `uninstall-unit` | 委托原安装器卸载 | brew：`brew install` 同名（版本可能不同，history 里写明原版本）；npm：`npm --prefix P install -g pkg@原版本` |
| `upgrade-unit` | 委托原安装器升级 | 不可撤销（标 reversible=false，确认时说明） |
| `rc-disable-line` | 在启动文件中把该行注释掉：`# <app>: disabled <date> <原因> :: <原行>`。只处理阶段一发现的：重复的 PATH 行（保留第一次出现）、指向不存在目录或非目录的 PATH 行。修改前把整个文件备份到 Application Support/backups/<id>/。修改后用新 shell（与 `--trace-shell` 同样的干净环境，10s 超时）验证：PATH 中原有的有效目录仍都在，且每个 active 命令的解析结果不变；否则自动恢复备份并标记 failed。 | 恢复备份（若文件在此之后又被改过，则只反注释对应行，并提示） |
| `trash-path` | 移到 `~/.Trash/<name> <timestamp>` | 移回原路径（原路径已存在则拒绝） |
| `remove` 的残留 | npm/brew 卸载本身处理 bin、man、补全。只额外处理：rc 中**只**引用该单元路径的行（按 rc-disable-line 规则）。共享数据目录（如 `~/.claude`）仅在 `--all` 且用户单独确认后 trash-path。MCP 配置、launchd plist、下游包只提示，不改。 |

## 4. 更新检查

- brew：`brew outdated --json=v2`（含 cask，`--greedy` 不用）；npm：每个 nvm/pkg/Homebrew node prefix 运行 `npm --prefix P outdated --global --json`；mas：`mas outdated`（若有）。只读白名单要加这些。
- 缓存到 `~/Library/Caches/<app>/outdated.json`：brew/mas 15 分钟，npm 6 小时；`--refresh` 忽略缓存。网络失败按 partial 处理。
- 默认勾选策略：patch 与 minor 勾选；major 列出不勾；nvm 的 node 版本本身不升级（只列）；自带更新机制的 app（Sparkle / 自更新 cask，`auto_updates: true`）只列出不勾；来自未信任 tap 的项标红、不可勾选并说明原因。
- 交互选择只用标准库：编号列表 + 输入编号切换勾选、`a` 全选默认、回车确认；非 TTY 时 `update` 报错并提示用 `upgrade`。

## 5. history

`~/Library/Application Support/<app>/history.jsonl`，每行：`{schema:1, id, time, command_line, action, unit_id, argv, before:{version,path}, status: pending|done|failed|undone, undo:{action, argv|backup_path|trash_path}, output_tail}`。追加写，写前 fsync。启动时发现 pending 记录要提示上次中断。

## 6. 输出与文字

交互结构按 Docs/UX.md 的风格（先结论后证据、三组、编号、可照抄命令）；新界面：执行前确认清单、逐条进度（`[1/3] brew uninstall --cask claude-code … done`）、结束摘要（成功/失败/跳过计数 + `undo` 提示）。所有新文字只加 `TODO_<Name>` 常量，由主 agent 交给 Gemini。

## 7. 测试与验收

- 所有写操作经可替换的 Runner/FS 接口；测试只用夹具，绝不在测试里执行真实卸载或改真实文件。
- 必测：白名单拒绝（多余参数、sudo、非扫描 prefix）、执行前重扫状态变化时中止、非 TTY 拒绝 medium、rc 修改后验证失败自动回滚、undo 各类型、pending 记录恢复提示、`upgrade --apply` 不碰 major。
- 真机执行由主 agent 在用户明确同意后进行；实现者不得在沙箱外运行任何写操作。
- 顺带修：阶段一 doctor 中 `node +1` 与 `npm +1` 应合并为一行（node 与其附带组件 npm/npx/corepack 的单元集合在 pkg 精确成员化后不再完全相同；合并键改为“主程序所在单元集合”）。
