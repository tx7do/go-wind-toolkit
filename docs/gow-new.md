# `gow new` —— 新项目脚手架

```shell
gow new myproject && cd myproject && go mod tidy
```

用内置模板一键创建 go-kratos 标准项目。`gow new <name>` 是 `gow new project <name>` 的简写。

模板自包含：一个可直接编译运行的 kratos 服务骨架。替换机制对内置模板与外部模板一视同仁——模板 go.mod 的 module 名会被改写为目标模块名。

## 用法

```shell
# 基础创建（缺省模块名 = 项目名）
gow new myproject

# 指定模块名
gow new myproject -m github.com/yourusername/myproject

# 本地模板目录（免 clone，适合团队自持脚手架；给出 --template 时 -r 被忽略）
gow new myproject --template ./path/to/template-dir

# 任意模板仓库（等价 -r）
gow new myproject --template https://github.com/your-org/your-template.git
```

外部模板按整树拷贝，模板里是什么就是什么，替换规则与内置模板相同。

## 参数

| 参数 | 说明 |
|:---|:---|
| `-r, --repo-url <URL>` | 模板仓库地址（缺省官方 GitHub 模板仓） |
| `--template <DIR\|URL>` | 模板来源：本地目录或 git 仓库 URL（覆盖 `-r`） |
| `-b, --branch <BRANCH>` | 模板仓库分支 |
| `-t, --timeout <DURATION>` | clone 超时 |
| `-m, --module <PATH>` | go module 名（缺省用项目名） |
| `--nomod` | 保留模板 go.mod，不做模块名改写 |
| `--no-ci` | 不生成 GitHub Actions CI workflow（.github/workflows/ci.yml） |

## 生成之后

`cd myproject && go mod tidy`，然后 [`gow add service`](./gow-add-service.md) 添加微服务、[`gow generate`](./gow-generate.md) 从数据库生成 CRUD。
