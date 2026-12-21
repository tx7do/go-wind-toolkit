# gowind-uiapp 上手教程：从一张表到完整前后端

> **截图待补**：文中 📷 占位框标注了建议截图的画面与目标路径（`docs/images/uiapp-*.png`）。截图就位后替换占位框即可，正文无需改动。

本教程带你用 gowind-uiapp 桌面端走完一条端到端链路：**连接数据源 → 表配置 → 生成后端微服务 → 生成前端管理页 → AI 辅助 → 配置导出 → 运行调试**。读完你将对 GUI 的每个面板有一条完整的主线认知。

CLI 用户注意：本文只讲图形界面。命令行等价能力见 [cli.md](./cli.md)（gowind-uiapp 无头模式）与根 README 的 [命令文档索引](../../README.md#命令文档)（`gow` CLI）。

## 准备

1. 获取应用：从 [Releases](https://github.com/tx7do/go-wind-toolkit/releases) 下载对应平台的 gowind-uiapp，或本机构建（见 [README](../README.md#构建与发布)）。
2. 可执行文件是**双模式**的：不带参数启动图形界面；带参数进入无头 CLI。本教程全程不带参数启动。
3. 建议先在终端跑一次 `gow doctor` 体检生成管线的外部依赖（buf / protoc 插件 / wire / node 等），缺什么按提示补装——GUI 生成走的是同一条管线。

## 界面总览

主界面左侧五个 Tab，即本文的行进路线：

| Tab | 职责 |
|:---|:---|
| 后端代码生成 | 三步向导：导入 Schema → 表配置 → 生成配置 |
| 前端代码生成 | 从 OpenAPI 生成三种框架的管理页 |
| 远程配置 | 配置文件导出到 Consul / Etcd / Nacos |
| AI 助手 | 能力面板 / 新手向导双形态 |
| 开发工具 | 新建项目、添加服务、生成命令、服务启停 |

> 📷 截图占位：`docs/images/uiapp-home.png` —— 启动后的主界面全貌（左侧五 Tab 可见）

## 第一步：新建或打开项目

切到「开发工具」Tab：

- **已有项目**：选择项目目录，应用会探测模块路径与服务清单（`app/*/service`）。
- **从零开始**：点「新建后端项目」，填项目名称、Go 模块名（留空同项目名）、可选模板仓库与分支、父目录——等价于 `gow new`。新建完成会自动切换到新项目。

> ⚠️ 「新建并切换项目」会清空当前项目已导入但未生成的表配置与数据库连接，先确认再点。

> 📷 截图占位：`docs/images/uiapp-devtools-project.png` —— 开发工具页的「新建后端项目」表单

## 第二步：导入 Schema（后端代码生成 · 第 1 步）

切到「后端代码生成」Tab，向导第一步提供四种导入方式：

| 方式 | 适用 |
|:---|:---|
| 数据库导入 | 直连 MySQL / PostgreSQL / SQLite，选库选表拉取真实结构（Oracle 会明确报错不可用） |
| SQL 文件 | 本地 `.sql` DDL 文件 |
| 远程 URL | 拉取可公开访问的 SQL 文件 |
| 在线编辑器 | 直接粘贴 DDL 文本（Monaco 编辑器） |

Go 源码目录也能作为数据源：`ent://<schema 目录>` / `gorm://<model 目录>`。SQLite 直接连 `.db` 文件（`sqlite://<路径>`，裸路径也可）。

导入成功后表清单出现在第 2 步。

> 📷 截图占位：`docs/images/uiapp-import-schema.png` —— 导入 Schema 步骤（建议展示「数据库导入」弹窗，数据源类型下拉可见 mysql/postgresql/sqlite）

## 第三步：表配置（第 2 步）

两张核心配置：

- **表 → 服务分配**：每张表归属哪个微服务。同一批导入的表可以拆给多个服务，一次生成。
- **Proto 包策略**：三选一
  - *每表独立包*：避免消息类型名冲突（缺省稳妥项）
  - *按服务分包*：同服务所有表共用一个 package
  - *自定义包名*：手动指定，支持批量回车设置

> 📷 截图占位：`docs/images/uiapp-table-config.png` —— 表配置步骤（表→服务分配与 Proto 包策略下拉同时可见）

## 第四步：生成配置与一键生成（第 3 步）

- **生成目标**：gRPC 微服务 / BFF 微服务
- **ORM 类型**：Ent / GORM
- **传输层**：grpc / rest 等

点生成后，应用自动跑完整条后处理链：`go mod tidy` → `buf generate`（protobuf）→ `ent generate` → `wire`。日志实时滚动在输出区，失败会在对应环节报错停下——修复后可直接重跑。

生成完成，后端服务即拥有 proto、ORM 模型、service 实现、server 装配与依赖注入。

> 📷 截图占位：`docs/images/uiapp-generate-result.png` —— 生成完成后的输出区日志（可见 tidy/buf/ent/wire 四段依次执行）

## 第五步：生成前端管理页

切到「前端代码生成」Tab：

1. **导入 OpenAPI**：本地文件 / 远程地址 / 粘贴内容三选一（`.yaml` `.yml` `.json`）。规范可由 `gow openapi` 从 proto 一键产出。
2. **目标框架**三选一：Vue3 Element Plus / Vue3 Vben / React。
3. 选择要生成的服务与文件类型，输出到前端项目 `src` 目录。

产物为完整页面组：API 调用层、Composable / Hooks、列表页、编辑抽屉、路由配置、i18n 语言文件——与 CLI `gow frontend gen` 同一引擎，产物一致。

> 📷 截图占位：`docs/images/uiapp-frontend-codegen.png` —— 前端代码生成页（OpenAPI 导入 + 框架选择可见）

## 第六步：AI 助手（可选加速）

切到「AI 助手」Tab，两种形态：

- **能力面板**：每个能力独立触发——生成 DDL / 微服务划分 / 生成后端代码 / 代码审查 / AI 配置 / OpenAPI 查找；产物自动保存到项目 `.gowind/ai/` 目录。
- **新手向导**：固定链路「生成 DDL → 微服务划分 → 生成后端代码」，从自然语言需求一路走到后端代码；产物同样落盘，可随时切回面板单独重跑某一步。

使用前先在「AI 配置」里选提供商（OpenAI / DeepSeek / Ollama 等预设）、填 API Key，点测试连接验证。未配置时顶部横幅会提示生成/划分/审查不可用。

> 📷 截图占位：`docs/images/uiapp-ai-panel.png` —— AI 能力面板（六能力卡片可见）

## 第七步：远程配置导出

切到「远程配置」Tab：打开项目 → 选配置中心类型（Consul / Etcd / Nacos）→ 填服务器地址与项目名 → 导出 `app/<服务>/service/configs` 下的配置文件。支持批量导出与按服务选择。

> ⚠️ 配置文件常含数据库口令等敏感信息，确认目标服务器归属后再导出。

> 📷 截图占位：`docs/images/uiapp-remote-config.png` —— 远程配置页（类型下拉与导出按钮可见）

## 第八步：运行与调试

回到「开发工具」Tab：

- **服务列表**：勾选服务后可运行 / 停止，支持群控与批量操作。
- **动作**：Buf Generate / Ent Gen / Wire / Go Mod Tidy 一键执行，输出区实时回显——日常不切终端。
- 更细粒度的热重载（保存即重启受影响服务）请用 CLI 的 `gow run --watch`，见 [gow-run.md](../../docs/gow-run.md)。

> 📷 截图占位：`docs/images/uiapp-devtools-run.png` —— 服务列表勾选 + 运行输出

## 下一步

- 命令行双模式速查：[cli.md](./cli.md)
- `gow` 命令深文档：根 README 的[命令文档索引](../../README.md#命令文档)
- 生成产物有问题？先跑 `gow doctor`，再按 [CONTRIBUTING.md](../../CONTRIBUTING.md) 的「本地验证」节排查环境。
