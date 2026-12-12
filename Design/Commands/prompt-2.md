（续上一轮 Beaver 命令设计讨论。）你的方案我基本采纳。下面是我对分歧点的决定和理由，请逐条回答“同意”或“反对+理由+替代”，并补充你发现的遗漏。只回答分歧，简洁，中文。

1. 隐藏别名：只保留 `doctor` 作为 `beaver` 的隐藏别名（brew doctor 肌肉记忆，成本低）。`clean`、`outdated`、`update`、`history` 不做别名，输入时打印一行引导并 exit 2，例如 `clean` → 指向 `beaver fix --only links,path`。理由：产品还没发布、没有老用户；别名会让“命令变少”名不副实；`beaver clean` 会让人以为和 `mo clean` 一样清磁盘。
2. `fix --yes` 跳过了需要确认的项时返回 11：同意你的建议。
3. 风险分级不重定义，沿用已实现并真机验收的模型：非 TTY 下 low 需 `--yes`，medium 及以上一律拒绝；rc 改动是 medium（改用户的 shell 配置）；规则判定 removable 的多余单元卸载是 low（可 undo 重装）；断链移到废纸篓是 low。所以非 TTY `fix --yes` 会做：断链 + 多余单元，跳过 PATH 行。你的卡片里 rc=low、多余单元=medium 的写法反过来了，请确认是否接受现模型，若反对请给出更强理由。
4. `list` 只做盘点，多副本只用轻量标记（如 `3 copies`），不再打印 PATH 诊断，不返回 10：同意你的建议。
5. `why` 找不到命令返回 1：同意。
6. `remove`：TTY 下无 `--unit` 时进入单元选择；带引用或连带的单元仍需点名 + `--force` + TTY 输入单元名确认（现规则）；非 TTY 永远不允许 high。
7. `undo`：`--list` 只读；无参数 TTY 列表选择、默认不选；ID 支持 8 位短前缀、歧义报错、`last`。`upgrade`：非 TTY 无 `--plan`/`--yes` → exit 2；`--yes` 不做 major，除非在 `<name>` 里点名——这一条我有顾虑：点名就升 major 可能是误操作，我倾向 major 在非 TTY 一律不做，只能在 TTY 勾选。请判断。
8. 无参数 `beaver` 第一次运行（没有任何历史）要不要额外一行引导（例如提示 `beaver list` 看全部工具）？还是 Next 足够？

最后：请给出你认为最终版 `beaver --help` 应包含的结构（不写具体英文措辞，只写区块与顺序）。
