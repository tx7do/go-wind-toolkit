# `gow add service` —— 添加微服务

在既有项目里添加一个标准 go-kratos 微服务布局。`gow add <name>` 是 `gow add service <name>` 的简写。

## 用法

```shell
# gRPC 服务（缺省）
gow add service admin

# REST 服务
gow add service admin -s rest

# 同时支持 gRPC + REST
gow add service admin -s rest -s grpc

# 指定 ORM（gorm / ent，缺省 ent）
gow add service admin -d gorm -s grpc

# 旧式 wire 依赖注入（缺省生成手写装配 wiring.go，见下）
gow add service admin --wire

# 预览将创建的服务布局，不做任何变更
gow add service admin -s grpc --dry-run
```

## 服务形态

- **默认手写装配**：生成 `wiring.go`（锚点注入式依赖装配，幂等可重跑），不依赖 google/wire 运行；
- **`--wire`**：生成旧式 `wire.go` + providers 形态，需要 `gow wire` 重新生成。

两者后续都可单独用 [`gow wire`](./gow-wire.md) 维护（仅 wire 形态服务会被处理，手写装配服务自动跳过）。

## 参数

| 参数 | 说明 |
|:---|:---|
| `-s, --servers <TYPE...>` | 传输层类型：`grpc` `rest` `websocket`（可重复，缺省 grpc） |
| `-d, --db-clients <TYPE...>` | 数据库客户端：`gorm` `ent` `redis` `clickhouse` 等（缺省 ent） |
| `--wire` | 生成旧式 wire 依赖注入（缺省手写装配 wiring.go） |
| `-n, --dry-run` | 只预览服务布局，不落盘 |

## 生成之后

服务出现在 `app/<名>/service` 下。数据库驱动的完整 CRUD（proto、ORM、service、server、wire、config）用 [`gow generate`](./gow-generate.md)；日常生成命令见 [`gow api`](./gow-api.md) / [`gow ent`](./gow-ent.md) / [`gow wire`](./gow-wire.md)。
