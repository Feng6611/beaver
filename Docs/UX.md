# beaver 交互与输出样式（v0.1）

本文件只定**结构、层次、符号、颜色、对齐**。所有用户可见文字由 Gemini 撰写，这里用 `{key}` 占位，
key 对应 `internal/report/messages.go` 中的条目。JSON 输出不受本文件约束。

## 1. 总则

- 一屏读完：默认输出只回答“要不要管、管哪个”；细节放到 `--all`、`--verbose` 或 `why`。
- 先结论后证据：每个块第一行是结论，下面缩进两格是证据。
- 只有三种强调：**生效**（亮色）、**需要你决定**（黄）、**不能动**（暗色）。红色只用于工具自身错误。
- 颜色只在 TTY 且未设置 `NO_COLOR` 时启用；无颜色时信息不丢（靠符号）。
- 宽度按终端列数截断路径中段（`~/.nvm/…/v20.9.0/bin/node`），`--all` 不截断。
- 家目录一律显示为 `~`。
- 每个命令最后最多一行“下一步”提示，给出可照抄的命令。

## 2. 符号

| 符号 | 含义 | 颜色 |
|---|---|---|
| `●` | 终端里生效的那份 | 亮/粗 |
| `○` | 被遮蔽的副本 | 常规 |
| `·` | 不在 PATH 上（app 内置、未链接） | 暗 |
| `◆` | 不能动（系统、app 内置） | 暗 |
| `!` | 需要你决定（review） | 黄 |
| `✓` | 可以安全处理（removable） | 绿 |
| `↳` | 证据行、连带行 | 暗 |

等级显示用短标签，固定宽度对齐：`{level_active}` `{level_in_use}` `{level_review}` `{level_removable}`
`{level_protected}` `{level_app_bundled}` `{level_untouched}`。

## 3. `beaver why <cmd>`

```
{why_title} node                                     {summary_copies:4} · {summary_units:4}

  ● ~/.nvm/versions/node/v22.22.1/bin/node   22.22.1   nvm        {level_active}    {running}
    ↳ {ref_launch_agent} com.example.agent
    ↳ {ref_version_file} ~/coding/prompt-to-extension/.nvmrc
  ○ /usr/local/bin/node                       20.5.1    {ch_pkg}   {level_review}
    ↳ {takes_with_it}: pnpm, mcp-remote, context7-mcp-server +4
  ○ ~/.nvm/versions/node/v20.9.0/bin/node    20.9.0    nvm        {level_review}
    ↳ {takes_with_it}: claude-code, gemini-cli, codex +10
  ○ ~/.nvm/versions/node/v22.12.0/bin/node   22.12.0   nvm        {level_review}
  · {other_contexts_count:3}                                              ({hint_all})

  {path_section}
    ~/.nvm/…/v22.22.1/bin      {path_origin_inherited}
    /usr/local/bin             /etc/paths

  {not_checked_line}
  {next_step}  beaver fix --plan node
```

- 列：标记、路径、版本、渠道、等级、运行中（只在运行时显示 `{running}`）。
- 每个副本下最多 3 行证据；连带清单最多列 3 个，其余 `+N`。
- app 内置与不在 PATH 上的副本默认折叠成一行计数，`--all` 展开。
- PATH 来源段只在用了 `--trace-shell` 或能静态判定时显示。
- 末尾固定一行“没查到的地方”摘要（不是长清单），一行下一步。

## 4. `beaver doctor`

```
{doctor_title}                                {summary_issues:N} · {summary_scanned:T}

  {section_duplicates}
    claude    {n_units:3}   ● npm (nvm 22) 2.1.295     ✓ {can_tidy:2}
    node      {n_units:4}   ● nvm 22.22.1             ! {needs_decision:3}
    python3   {n_units:3}   ● brew 3.13.1             ! {needs_decision:1}   ◆ 1
    pymupdf   {n_units:2}   ● pip-script              ✓ {can_tidy:1}

  {section_path}
    ! ~/.zshrc:9-12        {path_not_a_dir}  /usr/bin/python
    ! ~/.local/bin         {path_duplicate}  ×3
    · ~/.nvm/…/v20.9.0     {path_inherited}

  {section_updates_blocked}
    ! hipixel, codexbar    {tap_untrusted}

  {next_step}  beaver why node   ·   beaver fix --plan
```

- 按“问题类型”分段，段内一行一个工具，按严重度排序（有 `!` 的在前）。
- 每行只给：工具名、单元数、生效的那份、可处理数、待决定数。细节交给 `why`。
- 没有问题的段整段不显示；全部无问题时只输出一行 `{doctor_all_clear}`。

## 5. `beaver list`

```
{list_title}                                   {summary_tools:T} · {summary_sources}

  {section_multi}                    ← 只列有多个安装单元的工具，格式同 doctor 的重复段
  {section_sources}
    brew 34 · cask 13 · App Store 9 · npm 45 · pip 2 · {ch_manual} 174 · {ch_system} …
  {hint_all}
```

`--all`：按工具字母序，每个工具一组，格式同 why 的副本行（不含证据行）。

## 6. `beaver fix --plan`

```
{plan_title}                                      {plan_note_no_execution}

  ✓ {group_can_do}
    1  brew uninstall --cask claude-code                {reversible}
       ↳ claude 2.1.274 · /opt/homebrew/bin/claude
    2  npm --prefix ~/.nvm/versions/node/v20.9.0 uninstall -g @anthropic-ai/claude-code
       ↳ claude 2.0.27

  ! {group_decide}
    node 20.5.1 ({ch_pkg})   {reason_takes_with_it}: pnpm, mcp-remote +5
    python 3.10 (python.org) {reason_referenced}: VS Code settings.json

  ◆ {group_kept_count:N}                                          ({hint_verbose})
```

- 三组固定顺序：可以做的（编号，命令可照抄）→ 需要你决定的（一行一个单元，给出卡住的原因）→ 不动的（只给计数）。
- 受保护单元（系统、app 内置、active 所在单元）不逐条列出，`--verbose` 才展开。
- 阶段二的交互确认沿用同一结构：编号可选，`Enter` 生成执行清单。

## 7. 错误与提示

- 错误：一行 `{error_prefix} …`，必要时下一行给可照抄的命令；退出码见 SPEC。
- `--trace-shell` 的警告在运行前单独一行，暗色。
- 扫描不完整（partial）：标题行右侧加 `{partial_badge}`，末尾列出跳过的来源（最多 3 条 + 计数）。
