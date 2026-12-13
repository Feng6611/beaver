# 发布

1. 更新 `CHANGELOG.md`，写入版本号和日期。
2. 创建并推送 `vX.Y.Z` 标签；发布工作流会构建 universal tarball。
3. 执行 `scripts/bump-formula.sh X.Y.Z ../homebrew-tap`，更新源码校验和并复制公式。
4. 在 tap 仓库提交并推送公式。
5. 验证：`brew install feng6611/tap/beaver && brew test beaver`。
