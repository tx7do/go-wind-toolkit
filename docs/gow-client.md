# `gow client` —— 客户端 SDK 生成

用本仓库的客户端插件（protoc-gen-typescript-http / protoc-gen-dart-http）从 proto 生成 TS / Dart HTTP 客户端，直接写入前端 / 移动端仓库。

## 用法

```shell
# TypeScript 客户端（默认目录 ./api/protos）
gow client typescript api --out ../admin-web/src/api/generated

# Dart 客户端
gow client dart api --out ../mobile/lib/api
```

## 行为

- 在指定目录（缺省 `./api/protos`）运行 `buf generate`，仅启用对应客户端插件
- `typescript` / `dart` 是两个独立子命令，参数一致；输出目录 `--out` 必填

## 参数

| 参数 | 说明 |
|:---|:---|
| `[dir]` | proto 目录（缺省 `./api/protos`） |
| `--out <DIR>` | 客户端输出目录（必填） |

## 插件本体

两个插件也可独立安装使用：

```shell
go install github.com/tx7do/go-wind-toolkit/protoc-gen-typescript-http@latest
go install github.com/tx7do/go-wind-toolkit/protoc-gen-dart-http@latest
```
