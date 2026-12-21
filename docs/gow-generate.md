# `gow generate` —— 数据库驱动 CRUD 全链生成

从数据源（数据库连接 / DDL 文本 / Go schema 源码）生成一条完整 CRUD 微服务链：proto、ORM（Ent / GORM）、service 实现、HTTP/gRPC server、依赖装配、配置文件。不带参数进入交互式（提示输入 DSN 与服务名）。

## 用法

```shell
# 交互式
gow generate

# 校验数据源、解析表清单并预览计划，不写入任何文件
gow generate --dsn "mysql://user:pass@tcp(localhost:3306)/dbname" --service user --dry-run

# 完整命令行
gow generate --dsn "mysql://user:pass@tcp(localhost:3306)/dbname" --service user

# 指定 ORM 与表清单
gow generate --dsn "mysql://..." --service user --orm ent --servers grpc --tables users,roles

# 仅生成 proto 文件
gow generate --dsn "postgres://user:pass@localhost:5432/dbname" --service admin --proto-only

# REST 服务（代理自已生成的 gRPC 服务）
gow generate --dsn "mysql://..." --service user-admin \
  --servers rest --source-module user --skip-orm

# 追加 CRUD service 单测骨架（fake 仓储，不依赖数据库）
gow generate --dsn "mysql://..." --service user --tests

# 漂移守卫：重新生成到临时目录与工作区比对，有漂移退出码非 0（CI 挡手改生成文件）
gow generate --dsn "mysql://..." --service user --check
```

## 数据源

| 形式 | 示例 |
|:---|:---|
| MySQL / PostgreSQL DSN | `mysql://user:pass@tcp(localhost:3306)/dbname`、`postgres://...` |
| SQLite 库文件 | 指向已存在的 `.db` 文件即可（自动补 `sqlite://`，裸路径也可） |
| ent schema 目录 | `ent://app/admin/service/internal/data/ent/schema` |
| gorm model 目录 | `gorm://<model 目录>`（解析模型后在 daoPath 下经临时包回转生成 DAO，目标 models 目录只补缺失文件、绝不覆盖手写模型） |

用 `--dry-run` 先校验数据源与表解析结果，再真跑。

## 参数

| 参数 | 说明 |
|:---|:---|
| `--dsn <DSN>` | 数据源（必填；格式见上表） |
| `--driver <NAME>` | 数据库驱动：mysql / postgres（缺省 mysql；SQLite 由 DSN 形态自动识别） |
| `--service <NAME>` | 服务名（必填） |
| `--orm <TYPE>` | ORM 类型：ent / gorm（缺省 ent） |
| `-s, --servers <TYPE...>` | 传输层：grpc / rest / websocket（缺省 grpc） |
| `-t, --tables <NAME...>` | 只生成这些表（缺省全部） |
| `--exclude-tables <NAME...>` | 排除这些表 |
| `--module-version <V>` | API 模块版本（缺省 v1） |
| `--proto-only` | 只生成 proto 文件 |
| `--skip-orm` | 跳过 ORM 生成（REST 代理场景用） |
| `--skip-config` | 跳过配置文件生成 |
| `--skip-makefile` | 跳过 Makefile 生成 |
| `--tests` | 生成 CRUD service 单测骨架（fake 仓储） |
| `--check` | 漂移守卫：临时目录重生成后与目标比对，非 0 退出 |
| `--source-module <NAME>` | REST 代理的源 gRPC 服务模块名 |
| `-n, --dry-run` | 校验数据源、解析表清单并预览计划，不写盘 |

## 生成之后

后处理链 `go mod tidy` → [`gow api`](./gow-api.md) → [`gow ent`](./gow-ent.md) → [`gow wire`](./gow-wire.md) 按需执行；前端管理页用 [`gow frontend`](./gow-frontend.md) 从 OpenAPI 生成。
