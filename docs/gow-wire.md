# `gow wire` —— Wire 依赖注入生成

为 wire 形态的服务生成 google/wire 依赖注入代码。

```shell
gow wire                 # 所有服务
gow wire admin           # 指定服务
```

## 行为

- 只处理 **wire 形态**的服务（`add service --wire` 创建的服务）；手写装配（wiring.go）形态的服务自动跳过——这是默认形态，不依赖 google/wire
- 不带服务名时处理模块内全部服务

## 形态说明

| 形态 | 来源 | 维护方式 |
|:---|:---|:---|
| 手写装配（wiring.go，默认） | `gow add service` 缺省 | 手工维护，锚点注入 |
| wire（wire.go + providers） | `gow add service --wire` | `gow wire` 重新生成 |
