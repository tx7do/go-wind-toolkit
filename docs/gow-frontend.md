# `gow frontend` —— 前端 CRUD 页面生成

从 OpenAPI 3.0 规范生成前端管理页代码，三种框架并列可选：**Vue 3 + Element Plus**、**Vue 3 + Vben Admin**（VxeGrid + useVbenDrawer）、**React + Ant Design Pro**（ProTable + DrawerForm）。与桌面端共用同一生成引擎（`pkg/frontendgen`），产物一致。

两个子命令：

- `frontend parse` —— 解析规范，列出可生成的服务（tag）
- `frontend gen` —— 真正生成

## 用法

```shell
# 列出规范中可生成的服务
gow frontend parse --openapi ./api/openapi.yaml

# 预览文件清单，不写盘
gow frontend gen --openapi http://localhost:8000/q/openapi.yaml \
  --framework vue-vben --dry-run

# 生成到前端项目 src 目录
gow frontend gen --openapi ./api/openapi.yaml \
  --framework vue-element --out ./admin-web/src

# 只生成指定服务 / 文件类型
gow frontend gen --openapi ./api/openapi.yaml --framework react \
  --out ./admin-web/src --tags RoleService --types composable,page,drawer

# 不落盘，输出全部文件内容 JSON（供脚本加工）
gow frontend gen --openapi ./api/openapi.yaml --framework vue-vben --stdout
```

## 生成物

每种框架生成：API 调用层（generated）、Composable / Hooks（Vue Query / React Query）、列表页（表格 + 搜索 + 分页）、编辑抽屉、路由配置、i18n 语言文件。react 的 `composable` 类型自动映射为 `hooks`。

## 参数

### frontend gen

| 参数 | 说明 |
|:---|:---|
| `--openapi <PATH\|URL>` | OpenAPI 3.0 YAML 文件路径或 http(s) URL（缺省自动查找当前目录） |
| `--framework <NAME>` | 目标框架：`vue-element` \| `vue-vben` \| `react`（必填） |
| `--tags <TAG...>` | 只生成这些服务 tag（缺省全部） |
| `--types <TYPE...>` | 文件类型：composable, page, drawer, router, locale（缺省全部） |
| `--service-name <NAME>` | 生成代码的服务名（generated 导入路径前缀，缺省 admin） |
| `--module-path-map <JSON>` | 文件名→模块路径映射（如 `{"role":"permission/role"}`），支持 `@file` |
| `--router-modules <JSON>` | 路由模块分组 JSON 数组（`@file`），缺省 `auto` 按 basePath 自动检测 |
| `--error-i18n <FILE...>` | wind 错误词表（`*_errors_i18n.<lang>.json`），合并产出 `locales/<lang>/errors.json` |
| `--out <DIR>` | 输出目录（前端项目 src 目录） |
| `--dry-run` | 只输出文件清单，不写盘 |
| `--stdout` | 不写盘，输出全部文件内容 JSON |

### frontend parse

| 参数 | 说明 |
|:---|:---|
| `--openapi <PATH\|URL>` | OpenAPI 3.0 YAML 文件路径或 http(s) URL（必填） |

## 上游供料

规范由 [`gow openapi`](./gow-openapi.md) 从 proto 定义一键产出；按模块拆分路由 / 导入路径时用 `--module-path-map` 与 `--router-modules` 对齐目标前端工程的目录约定。
