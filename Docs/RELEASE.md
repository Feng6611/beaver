# 发布

1. 更新 `CHANGELOG.md`，写入版本号和日期。
2. 创建并推送 `vX.Y.Z` 标签；发布工作流会构建 universal tarball。
3. 等待 Release 工作流完成，确认 universal tarball 和 `.sha256` 资源已发布，再执行 `scripts/bump-formula.sh X.Y.Z ../homebrew-tap`，校验资源并更新、复制公式。
4. 在 tap 仓库提交并推送公式。
5. 验证：`brew install feng6611/tap/beaver && brew test beaver`。
