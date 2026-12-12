逐条回复你的 8 项决定与遗漏补充：

### 一、分歧与决定确认

1. **隐藏别名策略（只留 `doctor`，其余引导 + exit 2）**
   - **同意**。产品未发布无历史包袱，彻底砍掉 `clean`/`outdated`/`update`/`history` 别名能让“6 条命令”名副其实；`beaver clean` 直接报引导并 exit 2 也能彻底避免与 `mo clean` 的磁盘清理心智混淆。
2. **`fix --yes` 跳过确认项返回 `11`**
   - **同意**。
3. **风险分级沿用现模型（rc = `medium`，removable 多余单元 = `low`，断链 = `low`）**
   - **同意**，修正我上一轮卡片中颠倒的写法。rc 文件直接修改用户手写配置、影响每次新开 shell 的体验，划为 `medium`（非 TTY 下跳过）比仅看“可回滚”更稳妥；removable 多余单元和断链划为 `low`（非 TTY `--yes` 可执行），自动化清理路径也更合理。
4. **`list` 纯盘点（轻量标记、无 PATH 诊断、不返回 `10`）**
   - **同意**。
5. **`why` 找不到命令返回 `1`**
   - **同意**。
6. **`remove` 的交互与非 TTY 禁用 `high`**
   - **同意**。“非 TTY 永远不允许 `high`”比我上一轮写的 `--yes --force` 更符合“medium 以上必须 TTY 确认”的全局安全原则。
7. **`undo` 与 `upgrade` 的 major 限制**
   - **同意**你的顾虑：**major 更新在非 TTY 下应一律不做，只能在 TTY 交互勾选**。脚本或用户传 `beaver upgrade foo --yes` 时本意通常只是常规升级，直接跨大版本风险过高。
8. **无参数 `beaver` 首次运行是否加额外引导**
   - **不需要常驻引导，Next 足够**。首次运行大概率已有 findings，此时 Next 聚焦在 `beaver fix --plan` / `beaver why <cmd>` 最不干扰判断；**仅当 0 findings（All clear）时**，由于原本没有 Next，可顺带显示一行提示引导用 `beaver list` 浏览全部工具。

---

### 二、补充遗漏

1. **`remove` 与第 3 条全局风险规则的自洽问题**：
   - 既然已定“非 TTY 下只放行 `low`，`medium` 及以上一律拒绝”，那么 `beaver remove <cmd> --unit <id> --yes` 在非 TTY 下如果目标单元是“shadowed、无连带、包管理器可逆”，建议明确归为 **`low`**（与 `fix` 一致，允许非 TTY `--yes` 执行）；而 `active`、有连带命令、或 `manual`/`pkg` 来源归为 **`high`**（非 TTY 一律拒绝，必须 TTY 点名 + `--force` + 输入单元名确认）。否则 `remove` 在非 TTY 下将完全无法使用。
2. **`upgrade --yes` 遇到目标只有 major 更新时的退出码**：
   - 无论是全量 `beaver upgrade --yes` 还是点名 `beaver upgrade <major-pkg> --yes`，只要存在因 major 策略被跳过的包，都应返回 **`11`（partial）** 并在输出中明确提示“跳过 major，需在 TTY 下勾选”，不能返回 `0`。
3. **`beaver fix <cmd>` 的作用域边界**：
   - 当传入 `<cmd>` 时，`fix` 应严格只处理与 `<cmd>` 直接相关的多余单元和断链，不顺带清理其他无关工具的断链或全局 PATH 行。

---

### 三、最终版 `beaver --help` 结构（区块与顺序）

1. **Header**：一句话产品定位 + 基础用法格式（注明无参数默认执行健康检查）。
2. **Commands（按使用心智分组，共 6 条，不含隐藏别名 `doctor`）**：
   - 检查与溯源：`list`、`why`（附一行说明无参数 `beaver` 为健康检查）
   - 清理与卸载：`fix`、`remove`
   - 升级与回滚：`upgrade`、`undo`
3. **Global Flags**：全局通用标志说明（如 `--json`、`--help`、`--version`）。
4. **Exit Codes**：`0`、`1`、`2`、`10`、`11` 的一行语义说明。
5. **Footer**：次级命令 `completion` 的提示 + 2~3 条最常用的起步命令示例。
