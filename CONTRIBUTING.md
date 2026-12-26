# 贡献指南

感谢关注 GoWind Toolkit！提交 PR 前请花几分钟读完本页。

## 行为准则

参与本项目即代表你同意遵守[行为准则](./.github/CODE_OF_CONDUCT.md)。请在讨论、Issue 与 PR 中保持友善与专业。

## 仓库结构：一个仓库、九个独立 Go 模块

仓库根**没有** `go.mod`，各模块独立构建、独立发版。CI 显式 `GOWORK=off`——任何杂散 workspace（开发者自己建的、或落在上层目录的）都不允许把模块串起来改变构建语义。

| 模块 | 说明 |
|------|------|
| `gowind` | `gow` CLI 与共享生成库（sqlkratos / sqlorm / sqlproto / frontendgen 等） |
| `gowind-uiapp` | Wails 桌面客户端（Go + Vue 3），本地经 `replace => ../gowind` 引用 gowind |
| `protoc-gen-common` | 插件公共库，被 go-http / typescript-http / dart-http 三个插件依赖（require 已发布版本，非 replace） |
| `protoc-gen-go-http` / `protoc-gen-typescript-http` / `protoc-gen-dart-http` | HTTP / 客户端代码生成插件，独立发布 |
| `protoc-gen-fieldmap` / `protoc-gen-go-redact` / `protoc-gen-wind-errors` | 其余独立发布插件 |

**改哪个模块就进哪个模块目录构建与测试**——仓库根 `go test ./...` 跑不了（没有根 go.mod）。`examples/`、`.sage/` 下的嵌套模块不在门禁范围内。

## 开发环境

| 工具 | 版本 | 用途 |
|------|------|------|
| Go | 1.26+（go.mod 要求；CI 钉 `1.27.5`，不用 go-version-file——上游 go-crud v0.2.6 起要求 go ≥1.26.4，`GOTOOLCHAIN=local` 的 1.26.0 会解析失败） | 全部模块 |
| Node.js | `^20.19.0 \|\| >=22.12.0`（Vite 7 要求，21.x 不满足） | 仅 gowind-uiapp 前端 |
| buf | CI 钉 `1.66.0` | golden 生成回归、compile e2e（examples 依赖 buf.build/googleapis/googleapis，拉不到先怀疑网络） |
| protoc + 插件 | `protoc-gen-go` / `protoc-gen-go-grpc` / `protoc-gen-go-http` 等 | compile e2e |

装完可在任意 Kratos 项目里跑 `gow doctor` 体检外部工具链。

## 本地验证

逐模块跑，与 CI（`test.yml`）同口径：

```bash
cd <module>
go build ./... && go vet ./... && go test -count=1 ./...
```

几个**不照做就会静默失去门禁**的坑：

- **`-count=1` 不是性能选项**：golden 测试的二进制不链接生成器代码（goldentest 运行时才编译插件再 `buf generate`），只改生成器时测试二进制哈希不变，Go 会直接复用缓存里的 PASS。
- **不装 buf，golden 回归静默跳过**：goldentest 在 PATH 里找不到 buf 会自行 Skip，只剩普通单测——基线漂移无人察觉。
- **不装 protoc 插件，compile e2e 对应变体静默 Skip**，等于没有门禁。
- sqlkratos 有两条连库用例（无库时按设计跳过）；本机 MySQL 凭据不同用 `GOWIND_TEST_MYSQL_ROOT_DSN` 覆盖，不要把用例改回跳过。
- entimport 的 TestMySQL / TestPostgres 在部分 Windows 本机环境会挂起，可用 `-run` 过滤聚焦其他用例。
- gowind-uiapp 前端没有测试运行器，类型检查用 `npx vue-tsc --noEmit`（CI 的 frontend-typecheck 同款）；先 `npm ci && npx vite build`——Go 侧 `//go:embed all:frontend/dist` 要求真实产物，dist 不入库。

## Golden 文件

生成器（frontendgen / typescript-http / dart-http 等）的回归靠黄金样本：改了生成逻辑后用 `-update` 重新生成 golden，并**连同生成器改动一并提交**——评审者直接看 golden diff 判断行为变化。

Windows 注意：本仓在 Windows 下 `gofmt -w` 会把未改动文件重写为 LF，`git status` 出现 diff 为空的幻影 M——`git checkout -- <file>` 清掉即可，不是你的改动。

## 文档

- 根 README 是三语（`README.md` / `README.en-US.md` / `README.ja-JP.md`），改了功能或命令请三份同步更新。
- `**.md` 与 `docs/**` 不触发 CI（paths-ignore）——文档 PR 没有门禁，请在描述里说清改动内容。

## 提交规范

Conventional Commits：`<type>(<scope>): <subject>`。scope 用模块名（`feat(gowind): ...`、`fix(protoc-gen-go-http): ...`），跨模块文档用 `docs:`，CI 用 `ci:`。PR 标题同理；一个 PR 只解决一个问题。

## 发布（维护者）

- tag 格式 `<module>/vX.Y.Z`（如 `gowind/v1.4.1`、`protoc-gen-go-http/v0.3.0`），推送后对应 release workflow 自动测试并发版。
- **先发被依赖的模块**：改了 `protoc-gen-common` 先发它，再发依赖它的三个插件（go-http / typescript-http / dart-http，它们 require 的是已发布版本）；改了 `gowind` 先发 `gowind`，再发 `gowind-uiapp`。
- 新 tag 刚推送时 goproxy.cn 等镜像可能未同步，`@latest` 拉不到或 GOSUM 校验失败时，用 `GOPROXY=direct GOSUMDB=off go install <module path>@<显式版本>` 立即验证。

## 报告问题

提 issue 请附：模块名与版本（或 commit hash）、Go / Node 版本、最小复现（生成器问题附 DSN / DDL / OpenAPI 样例，桌面端附操作步骤与日志）。**安全漏洞请按 [SECURITY.md](./SECURITY.md) 私下上报，勿开公开 Issue。**
