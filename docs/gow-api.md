# `gow api` —— Protobuf / API 代码生成

为模块内服务生成 proto 与 API 代码（buf generate 链）。

```shell
gow api                  # 所有服务
```

## 行为

- 自动发现 `app/*/service`，逐服务执行 proto / API 生成
- 修改 `.proto` 后跑一遍即可拿到最新的 Go API / gRPC / HTTP 代码

## 相关命令

- OpenAPI 文档（给 [`gow frontend`](./gow-frontend.md) 供料）：[`gow openapi`](./gow-openapi.md)
- 客户端 SDK：[`gow client`](./gow-client.md)
- [`gow run --watch`](./gow-run.md) 下 `.proto` 变更只触发重启，需先跑本命令再验证
