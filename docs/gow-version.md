# `gow version` —— 版本与构建信息

```shell
gow version
# gow version v1.2.3 (commit: abc1234, built: 2026-09-12T08:00:00Z)
```

## 版本来源

- **发布构建**：通过 ldflags 注入（发布流程已内置）：

  ```shell
  go build -ldflags "-X main.version=v1.2.3 -X main.commit=abc1234 -X main.date=..."
  ```

- **`go install` 安装**：自动回落显示模块版本
- **本地源码构建**：显示 `dev`
