# `gow migrate` —— ent schema 逆向导出 DDL

把 `app/<服务>/service/internal/data/ent` 的 ent schema 逆向为 `CREATE TABLE` 脚本。通过 ent 的 `schema.DDL` 离线规划，**无需连接数据库**；产物可直接作为 Atlas 基线迁移，或用于审查 schema 状态。

```shell
gow migrate                                  # 全部服务，mysql 方言
gow migrate admin --dialect postgres          # 指定服务与方言
gow migrate --dialect sqlite -o ./dist/sql    # 集中输出到单目录
gow migrate admin --dialect mysql --db-version 5.7
```

## 行为

- 缺省写入各服务的 `migrations/schema.<方言>.sql`；`-o` 指定目录时集中输出，文件名 `<service>.<dialect>.sql`
- 缺失的 ent 代码生成自动补齐（同 [`gow ent`](./gow-ent.md)）；非 ent（gorm）服务自动跳过
- `--db-version` 针对方言特定语法（如 mysql `8` / `5.7`、postgres `14`）

## 版本化迁移（--versioned）

基于 ent 的 `NamedDiff`，**需要 `--url` 指向真实数据库**，对比库表现状生成**增量**迁移文件（而非全量 DDL），写入各服务的 `migrations/` 目录：

```shell
# Atlas 格式版本化迁移
gow migrate admin --versioned --url "mysql://user:pass@localhost:3306/dbname"

# 指定迁移工具格式与命名
gow migrate admin --versioned --tool goose --name init_schema \
  --url "postgres://user:pass@localhost:5432/dbname"
```

## 参数

| 参数 | 说明 |
|:---|:---|
| `[service]` | 服务名（缺省全部含 ent schema 的服务） |
| `--dialect <NAME>` | 目标方言：mysql / postgres / sqlite（缺省 mysql） |
| `--db-version <VER>` | 数据库版本，生成方言特定 DDL（如 `8`、`5.7`、`14`） |
| `-o, --out <DIR>` | 集中输出目录（缺省各服务 migrations/） |
| `--versioned` | 版本化迁移模式：对真实库 diff 出增量 SQL |
| `--url <DSN>` | `--versioned` 用的开发库连接串 |
| `--tool <NAME>` | 迁移文件格式：atlas / golang-migrate / goose / db-mate / flyway / liquibase（缺省 atlas） |
| `--name <NAME>` | 迁移命名（缺省 `changes`，清洗为 `[a-z0-9_-]`） |
