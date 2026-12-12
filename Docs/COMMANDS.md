# 命令与交互定稿（v1）

2026-12-12 主 agent 与 Gemini 两轮讨论后共同决定（讨论原文：`Design/Commands/gemini-1.md`、`gemini-2.md`）。用户要求：命令少、好理解；每条命令专项设计、充分测试。本文取代 PHASE2.md 与 PRODUCT.md 中关于命令集合的部分；风险模型、白名单、history 与 undo 机制不变。

## 1. 命令集合：6 条 + 无参数概览

| 命令 | 职责 | 吸收 |
|---|---|---|
| `beaver` | 健康概览：问题 + Next | doctor（保留为隐藏别名） |
| `beaver list` | 盘点：有哪些工具、来自哪些来源 | |
| `beaver why <cmd>` | 单个命令：几份、哪份 active、为何、删了连带什么 | |
| `beaver fix [<cmd>]` | 按规则推荐整理：断链、PATH 行、多余单元 | clean、remove 的默认行为 |
| `beaver remove <cmd>` | 用户自己选删哪个单元 | |
| `beaver upgrade [<name>...]` | 查看并升级 | outdated、update |
| `beaver undo [<id>]` | 查看历史并撤销 | history |

次级：`beaver completion zsh|bash|fish`，只在帮助页脚出现。

**被移除的名字**：`clean`、`outdated`、`update`、`history` 不做别名。输入时打印一行引导并 exit 2：
- `clean` → `beaver fix --only links,path`
- `outdated` → `beaver upgrade --plan`
- `update` → `beaver upgrade`
- `history` → `beaver undo --list`

## 2. 全局约定

- **风险模型沿用现实现**：
  - low：规则判定 removable 的多余单元卸载（可 undo 重装）、孤立断链移入废纸篓、patch/minor 升级。
  - medium：rc 文件 PATH 行注释（新 shell 验证 + 失败自动回滚）。
  - high：active 单元、带引用或连带的单元、manual/pkg 来源、major 升级。
- **非 TTY**：没有 `--plan` 也没有 `--yes` 的写命令 → exit 2，不读 stdin。`--yes` 只放行 low；medium 及以上跳过并说明原因。
- **TTY**：先展示完整计划（命令原样），再确认。medium 默认 N；high 需按现规则点名、`--force`、输入单元名。
- **退出码**：
  - 0：成功，或无事可做，或 `--plan` 成功。
  - 1：运行错误，或未找到。
  - 2：用法错误，或非 TTY 缺少 `--plan`/`--yes`。
  - 10：仅无参数概览使用，表示有发现。
  - 11：部分完成，包括因策略跳过的项。
- 所有写命令执行前重新扫描；`--json` 输出不混入提示，提示走 stderr。
- 所有用户可见文字进 `internal/report/messages.go`；新文字用 `TODO_` 占位，交 Gemini。

## 3. 专项设计卡片

### `beaver`（无参数；隐藏别名 `doctor`）
- **场景**：想知道“环境有什么问题、下一步敲什么”。
- **行为**：只读全量扫描，不运行被扫描程序、不联网。flag：`--verbose`、`--json`。
- **输出**：
  1. 顶行：发现数与扫描数。
  2. 分组：多副本（removable / review）、PATH（失效行、断链按失效 .app 或目录分组、缺失系统路径折叠成一行）。
  3. Next。
  - 0 发现时，额外一行提示用 `beaver list` 浏览全部工具。
- **退出码**：0 无发现；10 有发现；11 部分来源失败；1 致命错误。

### `beaver list`
- **场景**：盘点装了什么、从哪来。
- **flag**：`--source <name>`、`--all`、`--json`。
- **输出**：
  1. 顶行：工具数与来源数。
  2. 来源分布。
  3. 工具列表：active 来源、版本、路径。多副本只加轻量标记（如 `3 copies`）。
  - 不输出 PATH 诊断。
- **退出码**：有发现也返回 0；11 部分来源失败；2 无效 `--source`。

### `beaver why <cmd>`
- **场景**：版本不对，或删之前想看清楚。
- **flag**：`--all`、`--trace-shell`、`--json`。
- **输出**：
  1. 顶行：active 的那份与总份数。
  2. 按 PATH 顺序列出各单元：● active / ○ shadowed、单元 ID、判定、连带命令（takes with it）。
  3. PATH 溯源。
- **退出码**：0 找到；1 未找到；2 缺参数。

### `beaver fix [<cmd>]`
- **场景**：按规则一次整理。
- **三组，顺序固定**：
  1. 断链：Clean，移入废纸篓。
  2. PATH 行：rc。
  3. 多余单元：removable。
- review、active、带连带的单元不进 fix，只提示改用 `beaver remove <cmd>`。
- **flag**：`--only links|path|units`（可逗号组合）、`--plan`、`--yes`、`--verbose`、`--json`。
- **`<cmd>`**：只处理与该命令直接相关的单元与断链，不碰无关项和全局 PATH 行。
- **TTY**：展示分组计划，逐组确认；medium 组单独确认。
- **非 TTY**：`--yes` 做断链和多余单元，跳过 PATH 行，返回 11。
- **结束**：输出成功、跳过、回滚数，以及 `beaver undo <短ID>` 提示。
- **退出码**：0 全部成功或无事可做；11 部分完成或有跳过；1 失败，含自动回滚；2 用法错误。

### `beaver remove <cmd>`
- **场景**：用户主动指定删哪一份，可以是 active 的那份。
- **TTY**：
  - 无 `--unit` 时进入单元选择，列出状态、风险、连带。
  - shadowed、无连带、包管理器可逆的单元为 low。
  - active、有引用或连带、manual/pkg 来源的单元为 high：需 `--force`，并在 TTY 输入单元名确认。
- **非 TTY**：必须 `--unit <id>` 或 `--all`；`--yes` 只做 low，high 一律拒绝。
- **flag**：`--unit`、`--all`、`--force`、`--plan`、`--yes`、`--json`。
- **退出码**：0 成功；1 未找到或失败；2 用法错误，或非 TTY 遇到 high；11 `--all` 部分失败。

### `beaver upgrade [<name>...]`
- **场景**：看有什么能升级，再升级。
- **`--plan`**：只读清单（原 outdated），支持 `--all`、`--refresh`、`--json`。
- **TTY 默认**：
  - 检查后进入编号勾选。patch/minor 默认勾，major 列出不勾，自更新 app 和未信任 tap 照旧。
  - mas 跳过并说明。
  - `<name>...` 过滤进入勾选的范围。
- **非 TTY**：
  - 无 `--plan`/`--yes` 时 exit 2。
  - `--yes` 只升 patch/minor。
  - **major 在非 TTY 一律不做**，点名也不做。
  - 有任何项因策略跳过时返回 11。
- **退出码**：0；11 部分失败或有跳过；1 全部失败；2 用法错误。

### `beaver undo [<id>]`
- **`--list`**：只读历史，替代 history，支持 `--json`。ID 显示 8 位短前缀。
- **TTY 无参数**：列出最近操作，默认不选；`q` 或空回车退出。选中后展示撤销计划，再确认。
- **`<id>`**：
  - 接受完整 ID、8 位以上短前缀或 `last`。
  - 前缀歧义时报错，不猜。
  - 已 undone 的记录拒绝。
- **非 TTY**：必须带 `<id>` 和 `--yes`，按现风险规则执行。
- **退出码**：0；1 不存在、已撤销、失败；2 用法错误。空历史时提示后返回 0。

## 4. `beaver --help` 结构

1. 一句定位 + 用法，注明无参数即健康概览。
2. 命令分三组，各两条：
   - 检查：`list`、`why`
   - 整理：`fix`、`remove`
   - 升级与回滚：`upgrade`、`undo`
3. 全局 flag：`--json`、`--help`、`--version`。
4. 退出码，一行一个。
5. 页脚：`completion` 与 2–3 个起步示例。

每条子命令都有独立的 `--help`：用法、一句职责、flag 列表、一个示例。

## 5. 测试清单（行为测试，全部用 testdata 假 HOME/PATH）

**概览与 list**
- 退出码矩阵：0 / 10 / 11；`list` 有发现仍返回 0。
- active 严格取假 PATH 的第一个命中。
- 不执行被扫描的二进制：桩脚本有副作用时，验证副作用没有发生。
- `--json` 合法，提示只在 stderr。
- 0 发现时出现 list 引导行。
- `doctor` 别名的输出与无参数完全一致。

**why**
- 输出顺序与 PATH 一致。
- 连带归属正确。
- 未找到返回 1。
- `--trace-shell` 忽略已注释的行，命中有效行号。

**fix**
- 执行前重扫：计划生成后环境变化，按新状态处理或中止。
- rc 修改：
  - 只注释、不删。
  - 新 shell 验证失败时字节级回滚，返回 1。
- 断链：
  - 移入假 Trash。
  - 目标在执行前恢复存在时拒绝。
  - 有效软链不动。
- 非 TTY：
  - 无 flag 返回 2。
  - `--yes` 执行 low、跳过 PATH 行，返回 11。
- `--only` 各组合。
- `fix <cmd>` 不碰无关项。
- review、active 单元从不进入 fix 计划。

**remove**
- 非 TTY：low + `--yes` 成功；high 拒绝，返回 2。
- TTY：high 缺 `--force` 拒绝；单元名输错拒绝。
- 不存在的 `--unit` 返回 1。
- `--all` 部分失败返回 11，history 只记成功的部分。

**upgrade**
- 桩数据含 patch、minor、major、mas。
  - mas 不执行。
  - 非 TTY `--yes` 不做 major，点名也不做，返回 11。
- 无 flag 的非 TTY 返回 2，不读 stdin。
- 部分失败返回 11。
- `--refresh` 绕过缓存。
- `--plan` 等价于原 outdated 的输出。

**undo**
- 空历史返回 0。
- 无效 ID 返回 1。
- 已 undone 的记录拒绝。
- 短前缀歧义时报错。
- `last` 可用。
- 各类型闭环：
  - rc 恢复并经新 shell 验证。
  - 断链从 Trash 恢复，原位已被占用时拒绝、不覆盖。
  - 卸载后重装原版本，原版本不可得时报错。
- 非 TTY 缺 `<id>` 或 `--yes` 时返回 2。
- `--list --json`。

**被移除的名字**
- `clean`、`outdated`、`update`、`history` 各自打印对应引导，exit 2。
