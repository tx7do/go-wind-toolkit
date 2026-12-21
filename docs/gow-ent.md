# `gow ent` —— Ent schema 管理与代码生成

管理各服务的 ent schema 并生成 Ent ORM 代码。

```shell
gow ent [service]
gow ent generate <service>
gow ent add <service> <schemas>
```

## 用法

```shell
# 为所有含 ent schema 的服务生成 Ent 代码
gow ent

# 为指定服务生成
gow ent admin

# 显式子命令形式（等价）
gow ent generate admin

# 为服务新增 schema 并自动重新生成 Ent 代码
gow ent add admin Role,Permission
```

## 行为

- `generate`：对 `app/<服务>/service/internal/data/ent/schema` 下的 schema 执行 ent 代码生成
- `add`：在服务的 `internal/data/ent/schema` 下创建新 schema 文件（多个用逗号分隔），并**链式重新生成** Ent 代码——新增即可用，不需要再跑一遍 generate
- 不带服务名时处理模块内全部服务

## 相关命令

- schema 逆向导出 DDL 见 [`gow migrate`](./gow-migrate.md)；
- 从数据库 / DDL 一步生成含 ent schema 的完整服务见 [`gow generate`](./gow-generate.md)。
