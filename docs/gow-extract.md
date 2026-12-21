# `gow extract` —— 微服务模块提取

把一个服务里的实体模块（schema、proto、ORM、service、路由注册）整体搬迁到另一个服务，用于微服务的渐进式拆分演进。

```shell
# 从 admin 服务提取 role 模块到 user 服务
# 目标服务不存在时自动创建，ORM 类型自动侦测
gow extract admin user -o role
```

## 用法

```shell
# 提取多个实体（逗号分隔或重复 flag）
gow extract admin user -o role,permission
gow extract admin user -o role -o permission

# 手动指定 ORM 类型（缺省自动侦测）
gow extract admin user -o role --orm gorm

# 预览全部文件动作（复制/修改/删除），不做任何变更
gow extract admin user -o role --dry-run

# 保留源文件（默认删除）
gow extract admin user -o role --keep-source

# 脚本/CI 场景跳过删除确认
gow extract admin user -o role --yes
```

## 删除防护（重要）

提取**默认删除源端文件**，因此内置三层防护：

1. 执行前先打印完整计划（复制、就地修改、删除清单）
2. 删除前要求交互确认（**默认拒绝**）
3. `--dry-run` 零变更预览；`--keep-source` 非破坏性且免确认；`--yes` 供脚本跳过确认

建议在版本库干净态下执行，随时可整体回退。

## 参数

| 参数 | 说明 |
|:---|:---|
| `<src> <dst>` | 源服务与目标服务名（目标不存在自动创建） |
| `-o, --obj <NAME...>` | 要提取的实体名（逗号分隔或重复 flag，必填） |
| `--orm <TYPE>` | ORM 类型：ent / gorm（缺省按源服务目录结构自动侦测） |
| `--keep-source` | 保留源文件（缺省删除） |
| `-n, --dry-run` | 预览全部文件动作，不落盘 |
| `-y, --yes` | 跳过删除确认（脚本/CI 用） |
