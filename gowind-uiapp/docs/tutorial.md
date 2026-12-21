# gowind-uiapp 上手教程：从一张表到完整前后端

本教程带你用 gowind-uiapp 桌面端走完一条端到端链路：**连接数据源 → 表配置 → 生成后端微服务 → 生成前端管理页 → AI 辅助 → 配置导出 → 运行调试**。截图均为真实操作录制（1440×900）。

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
| 前端代码生成 | 三步向导：导入 OpenAPI → 生成配置 → 预览 & 生成 |
| 远程配置 | 配置文件导出到 Consul / Etcd / Nacos |
| AI 助手 | 能力面板 / 新手向导双形态 |
| 开发工具 | 新建项目、添加服务、生成命令、服务启停 |

![gowind-uiapp 主界面：左侧五个功能 Tab，后端代码生成向导第一步](./images/uiapp-home.png)

## 第一步：新建或打开项目

切到「开发工具」Tab：

- **已有项目**：选择项目目录，应用会探测模块路径与服务清单（`app/*/service`）。
- **从零开始**：点「新建后端项目」，填项目名称、Go 模块名（留空同项目名）、可选模板仓库与分支、父目录——等价于 `gow new`。新建完成会自动切换到新项目。

> ⚠️ 「新建并切换项目」会清空当前项目已导入但未生成的表配置与数据库连接，先确认再点。

![创建新后端项目表单：父目录、项目名称、Go 模块名、模板仓库与分支](./images/uiapp-devtools-project.png)

## 第二步：导入 Schema（后端代码生成 · 第 1 步）

切到「后端代码生成」Tab，向导第一步提供**五种**导入方式：

| 方式 | 适用 |
|:---|:---|
| 数据库导入 | 直连 MySQL / PostgreSQL / SQLite，选库选表拉取真实结构（Oracle 会明确报错不可用） |
| 本地文件 | 本地 `.sql` DDL 文件 |
| 远程地址 | 拉取可公开访问的 SQL 文件 |
| SQL 编辑器 | 直接粘贴 DDL 文本（另有 Monaco 高级编辑器） |
| Go 源码 Schema | `ent://<schema 目录>` / `gorm://<model 目录>` |

SQLite 直接连 `.db` 文件（`sqlite://<路径>`，裸路径也可）。导入成功后表清单进入第 2 步。

![SQL 编辑器导入：粘贴 users/roles 两张表的 DDL，提示已导入 2 张表](./images/uiapp-import-schema.png)

## 第三步：表配置（第 2 步）

两张核心配置：

- **表 → 服务分配**：每张表归属哪个微服务（示例中 users / roles 都交给模板自带的 admin 服务）。同一批导入的表可以拆给多个服务，一次生成。
- **Proto 包策略**：三选一
  - *每表独立包*：避免消息类型名冲突（缺省稳妥项）
  - *按服务分包*：同服务所有表共用一个 package
  - *自定义包名*：手动指定，支持批量回车设置

![表配置：users/roles 分配给 admin 服务，Proto 包策略三选一](./images/uiapp-table-config.png)

## 第四步：生成配置与一键生成（第 3 步）

- **生成目标**：gRPC 微服务（选 ORM 类型与传输层 grpc / REST / WebSocket）/ BFF 微服务（可配 BFF 服务名）
- **生成概览**：确认项目、有效表数、生成目标后再动手

点「开始生成代码」后，应用自动跑完整条后处理链：`go mod tidy` → `buf generate`（protobuf）→ `ent generate` → `wire`，日志实时滚动在输出区，失败会在对应环节报错停下——修复后可直接重跑。

![生成配置：gRPC 微服务（Ent ORM）+ BFF 微服务双目标，生成概览显示 2/2 张表](./images/uiapp-generate-config.png)

## 第五步：生成前端管理页

切到「前端代码生成」Tab，同样是三步向导：

1. **导入 OpenAPI**：本地文件 / 远程地址 / 粘贴内容三选一（`.yaml` `.yml` `.json`）。规范可由 `gow openapi` 从 proto 一键产出。
2. **生成配置**：目标框架（Vue3 Element Plus / Vue3 Vben / React）、输出目录、生成类型（Composable 层 / 列表页 / 编辑抽屉 / 路由配置 / 国际化），并按服务勾选要生成的资源。
3. **预览 & 生成**：确认文件清单后落盘到前端项目 `src` 目录。

与 CLI `gow frontend gen` 同一引擎，产物一致：API 调用层、Composable / Hooks、列表页、编辑抽屉、路由配置、i18n 语言文件。

![前端代码生成：粘贴 OpenAPI 解析后，配置生成类型并勾选 Role 服务（列表/创建/详情/更新/删除）](./images/uiapp-frontend-codegen.png)

## 第六步：AI 助手（可选加速）

切到「AI 助手」Tab，两种形态：

- **能力面板**：每个能力独立触发——DDL 生成 / 微服务划分 / 生成后端代码 / 代码审查 / AI 配置 / OpenAPI 查找；产物自动保存到项目 `.gowind/ai/` 目录。
- **新手向导**：固定链路「生成 DDL → 微服务划分 → 生成后端代码」，从自然语言需求一路走到后端代码；产物同样落盘，可随时切回面板单独重跑某一步。

使用前先在「AI 服务配置」里选服务商（OpenAI / DeepSeek / Ollama 等预设）、填 API Key，点测试连接验证。未配置时顶部横幅会提示生成/划分/审查不可用。

![AI 助手：能力面板形态，左侧服务商配置（OpenAI gpt-4o），右侧 DDL 生成的需求描述输入](./images/uiapp-ai-panel.png)

## 第七步：远程配置导出

切到「远程配置」Tab：选配置中心类型（Consul / Etcd / Nacos）→ 填服务器地址与项目名称 → 右侧按服务导出 `app/<服务>/service/configs` 下的配置文件（示例项目 admin 服务有 auth / client / data / logger / server 五个配置）。支持全部导出与按服务导出。

> ⚠️ 配置文件常含数据库口令等敏感信息，确认目标服务器归属后再导出。

![远程配置中心：Consul 类型 + admin 服务的五个配置文件，支持全部导出](./images/uiapp-remote-config.png)

## 第八步：运行与调试

回到「开发工具」Tab：

- **服务列表**：显示各服务的 Server / 配置 / Ent / GORM 就绪状态；勾选后可运行 / 停止，支持群控与批量操作。
- **动作**：Buf Generate / Go Mod Tidy 群控，每行还有运行 / Ent Gen / Wire——输出区实时回显，日常不切终端。截图中的 `buf generate` 三个模板全部 OK。
- 更细粒度的热重载（保存即重启受影响服务）请用 CLI 的 `gow run --watch`，见 [gow-run.md](../../docs/gow-run.md)。

![开发工具：勾选 admin 服务执行 Buf Generate，输出区显示三个模板 OK](./images/uiapp-devtools-run.png)

## 下一步

- 命令行双模式速查：[cli.md](./cli.md)
- `gow` 命令深文档：根 README 的[命令文档索引](../../README.md#命令文档)
- 生成产物有问题？先跑 `gow doctor`，再按 [CONTRIBUTING.md](../../CONTRIBUTING.md) 的「本地验证」节排查环境。
