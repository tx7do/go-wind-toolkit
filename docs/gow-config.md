# `gow config` —— 远程配置中心导出

把 `app/<服务>/service/configs` 下的配置文件一键导出到远程配置中心（Consul / Etcd / Nacos），与桌面端（gowind-uiapp）共用同一引擎。

两个子命令：

- `config services` —— 列出可导出的服务
- `config export` —— 真正导出

## 用法

```shell
# 列出可导出的服务
gow config services --path ./backend

# 导出全部服务到 Consul
gow config export --type consul --endpoint http://localhost:8500 \
  --project demo --path ./backend

# 只导出指定服务到 Nacos，先预览
gow config export --type nacos --endpoint http://nacos:8848 \
  --project demo --group DEFAULT_GROUP --service admin --dry-run
```

## 参数

### config export

| 参数 | 说明 |
|:---|:---|
| `--type <NAME>` | 配置中心类型：`consul` \| `etcd` \| `nacos`（必填） |
| `--endpoint <URL>` | 配置中心地址（必填） |
| `--project <NAME>` | 项目名（配置 key 前缀，必填） |
| `--group <NAME>` | Nacos 分组 |
| `--env <NAME>` | Nacos 环境 |
| `--namespace-id <ID>` | Nacos 命名空间 |
| `--username <NAME>` | Etcd / Nacos 用户名（服务端开启认证时） |
| `--password <VALUE>` | Etcd / Nacos 密码（服务端开启认证时） |
| `--ca-cert <FILE>` | Etcd TLS：CA 证书 PEM 文件路径 |
| `--client-cert <FILE>` | Etcd TLS：客户端证书 PEM 文件路径 |
| `--client-key <FILE>` | Etcd TLS：客户端私钥 PEM 文件路径 |
| `--service <NAME>` | 只导出指定服务（缺省全部） |
| `--path <DIR>` | 项目根目录（缺省 `.`） |
| `--dry-run` | 只列出将导出的服务，不实际写入 |

### config services

| 参数 | 说明 |
|:---|:---|
| `--path <DIR>` | 项目根目录（缺省 `.`） |

> 配置文件里常含数据库口令等敏感信息——确认 endpoint 与凭据归属后再导出。
