# `gow doctor` —— 环境体检

gow 及生成管线依赖的外部工具一次探明，必需工具缺失时退出码非 0。

```shell
gow doctor
```

## 检查内容

- 外部工具可用性：go / git / protoc / buf / wire / node / 各 protoc-gen-* 插件
- `go install` 落点（GOBIN）是否在 PATH 上——protoc 找不到插件的最常见原因

## 用法提示

- CI 里建议先跑 doctor 再跑生成命令，失败即短路；
- 缺什么按提示 `go install` 补装即可。
