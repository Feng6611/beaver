# beaver

macOS CLI：查清每个工具从哪来、装了几份、哪份在生效，并安全地修复和更新。Go 单二进制（交互层使用 Bubble Tea + Lipgloss，对齐 Mole）。

- 规格以 `Docs/SPEC.md` 为准；Mole 的参考设计见 `Docs/MOLE_REFERENCE.md`。
- 原则：只摆事实 + 固定规则分级；不运行被扫描的程序；“未发现引用”≠“无引用”；不用 sudo；不做磁盘清理。
- 验证：`make vet test`。测试用 `testdata/` 的假 HOME/PATH，不依赖本机状态。
- 阶段一所有命令只读：不得写入 `~` 下任何文件（缓存目录除外）。
- 新增 flag、环境变量或配置项时，先在 PR/提交说明里写清默认值为什么不够用。
