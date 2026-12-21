# `gow openapi` —— OpenAPI 文档生成

用 gnostic 的 protoc-gen-openapi 从 proto 定义（`google.api.http` 注解）一键产出合并的 OpenAPI 3.0 文档，为 [`gow frontend`](./gow-frontend.md) 供料。

## 用法

```shell
# 在项目根目录运行（默认 ./api），产物写 api/openapi.yaml
gow openapi

# 指定 api 目录
gow openapi api

# 指定输出位置（目录时写入 <out>/openapi.yaml）
gow openapi api --out app/admin/service/cmd/server/assets
```

## 行为

- 在指定目录（缺省 `./api`）运行 `buf generate`，**仅启用** protoc-gen-openapi 插件，把全部 proto 的 HTTP 注解合并成一份 OpenAPI 3.0 文档
- 缺省写到 `<dir>/openapi.yaml`；`--out` 给文件则写该文件，给目录则写 `<out>/openapi.yaml`

## 依赖

`buf` 与 `protoc-gen-openapi`（可用 [`gow doctor`](./gow-doctor.md) 体检）：

```shell
go install github.com/google/gnostic/cmd/protoc-gen-openapi@latest
```

## 参数

| 参数 | 说明 |
|:---|:---|
| `[dir]` | proto 目录（缺省 `./api`） |
| `--out <FILE\|DIR>` | 输出目标（缺省 `<dir>/openapi.yaml`） |
