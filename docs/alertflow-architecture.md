# AlertFlow 架构图

本文档补充 AlertFlow 的整体架构、核心处理链路和关键模型关系。

## 图片版

![总体架构](./assets/images/01-overview.svg)

![分层架构](./assets/images/02-layers.svg)

![Webhook 处理链路](./assets/images/03-webhook-flow.svg)

![Namespace 配置关系](./assets/images/04-namespace-config.svg)

![标准化与策略边界](./assets/images/05-normalization-boundary.svg)

![治理 Key 粒度关系](./assets/images/06-key-granularity.svg)

![策略引擎内部结构](./assets/images/07-strategy-engine.svg)

![告警生命周期](./assets/images/08-alert-lifecycle.svg)

![MVP 部署架构](./assets/images/09-mvp-deployment.svg)

![进阶部署架构](./assets/images/10-advanced-deployment.svg)

## 1. 总体架构

```mermaid
flowchart LR
  subgraph producers["告警生产系统"]
    alertmanager["Alertmanager"]
    grafana["Grafana Alerting"]
    zabbix["Zabbix"]
    cloud["云监控"]
    custom["自定义业务系统"]
  end

  subgraph alertflow["AlertFlow 告警治理中心"]
    gateway["Webhook Gateway<br/>/api/v1/webhooks/:namespace/:provider"]
    auth["Namespace 鉴权<br/>token / secret"]
    mapper["字段映射器<br/>raw payload -> AlertEvent"]
    normalizer["值归一化<br/>status / severity"]
    keygen["治理 Key 生成<br/>dedup_key / group_key / storm_key"]
    engine["策略引擎<br/>去重 / 聚合 / 风暴 / 升级"]
    notifier["通知分发器<br/>飞书 / 钉钉 / 企业微信 / 邮件"]
    api["管理 API"]
    ui["Web Console"]
  end

  subgraph storage["存储层"]
    db["SQLite / MySQL<br/>事件 / 当前告警 / 聚合包 / 风暴 / 时间线"]
    cache["内存缓存 / Redis 可选<br/>窗口计数 / 延迟队列 / 状态缓存"]
  end

  subgraph receivers["通知对象"]
    users["值班人"]
    groups["告警群"]
    owners["负责人"]
  end

  alertmanager --> gateway
  grafana --> gateway
  zabbix --> gateway
  cloud --> gateway
  custom --> gateway

  gateway --> auth
  auth --> mapper
  mapper --> normalizer
  normalizer --> keygen
  keygen --> engine

  engine <--> db
  engine <--> cache
  engine --> notifier
  notifier --> users
  notifier --> groups
  notifier --> owners

  api <--> db
  ui <--> api
```

## 2. 分层架构

```mermaid
flowchart TB
  layer1["接入层<br/>Webhook Gateway / Provider Adapter / Auth"]
  layer2["标准化层<br/>Field Mapping / Value Mapping / Canonical AlertEvent"]
  layer3["治理键层<br/>dedup_key / group_key / storm_key"]
  layer4["策略层<br/>Dedup / Aggregation / Storm / Inhibit / Escalation"]
  layer5["投递层<br/>Notification Dispatcher / Retry / Rate Limit"]
  layer6["展示层<br/>Current Alerts / History / Groups / Storms / Timeline"]
  layer7["存储层<br/>DB / Cache / Raw Payload Archive"]

  layer1 --> layer2
  layer2 --> layer3
  layer3 --> layer4
  layer4 --> layer5
  layer4 --> layer6
  layer4 --> layer7
  layer6 --> layer7
```

## 3. Webhook 处理链路

```mermaid
sequenceDiagram
  participant Source as 告警源
  participant Gateway as Webhook Gateway
  participant Namespace as Namespace Config
  participant Mapper as Field Mapper
  participant KeyGen as Key Generator
  participant Engine as Strategy Engine
  participant Store as Storage
  participant Notify as Notifier

  Source->>Gateway: POST /webhooks/:namespace/:provider
  Gateway->>Namespace: 查询 namespace 配置
  Namespace-->>Gateway: mapping / keys / strategy / secret
  Gateway->>Gateway: 校验 token / secret
  Gateway->>Store: 保存 raw payload
  Gateway->>Mapper: 执行字段映射
  Mapper-->>Gateway: Canonical AlertEvent
  Gateway->>Gateway: status / severity 归一化
  Gateway->>KeyGen: 渲染治理 key 模板
  KeyGen-->>Gateway: dedup_key / group_key / storm_key
  Gateway->>Engine: 提交标准告警事件
  Engine->>Store: 写入 alert_events
  Engine->>Store: 更新 alert_current / alert_groups / alert_storms
  Engine->>Engine: 执行去重 / 聚合 / 风暴 / 升级
  Engine->>Notify: 发送通知或摘要
  Notify-->>Engine: 投递结果
  Engine->>Store: 写入 timeline
  Gateway-->>Source: 200 OK
```

## 4. Namespace 配置关系

```mermaid
flowchart TB
  namespace["Namespace<br/>告警通道空间"]

  webhook["Webhook Endpoint<br/>namespace + provider"]
  auth["Auth Config<br/>token / secret"]
  mapping["Field Mapping<br/>JSONPath -> AlertEvent"]
  valuemap["Value Maps<br/>status / severity"]
  keys["Key Templates<br/>dedup / group / storm"]
  strategy["Strategy Config<br/>聚合 / 风暴 / 升级 / 静默"]
  notify["Notification Routes<br/>通知对象 / 渠道 / 模板"]

  namespace --> webhook
  namespace --> auth
  namespace --> mapping
  namespace --> valuemap
  namespace --> keys
  namespace --> strategy
  namespace --> notify
```

## 5. 标准化与策略边界

```mermaid
flowchart LR
  raw["Raw Payload<br/>任意外部 JSON"]
  mapping["Namespace Mapping<br/>理解外部字段"]
  canonical["Canonical AlertEvent<br/>统一内部事件"]
  keys["Governance Keys<br/>dedup_key / group_key / storm_key"]
  strategy["Strategy Engine<br/>只读取核心字段和 key"]

  raw --> mapping
  mapping --> canonical
  canonical --> keys
  keys --> strategy

  raw -. "仅审计 / 调试 / 回放" .-> canonical
```

策略引擎只依赖以下内容：

- `namespace`
- `provider`
- `alert_name`
- `status`
- `severity`
- `starts_at`
- `ends_at`
- `labels`
- `annotations`
- `dedup_key`
- `group_key`
- `storm_key`

策略引擎不直接依赖 `raw`。

## 6. 治理 Key 粒度关系

```mermaid
flowchart TB
  storm["storm_key<br/>最粗粒度<br/>服务 / 集群 / namespace"]
  group["group_key<br/>中等粒度<br/>同类告警聚合包"]
  dedup["dedup_key<br/>最细粒度<br/>一条具体告警"]

  storm --> group
  group --> dedup
```

示例：

```text
storm_key = payment-prod|prod-k8s|payment
group_key = payment-prod|prod-k8s|payment|HighCPU|critical
dedup_key = payment-prod|HighCPU|prod-k8s|payment|10.0.1.2
```

含义：

- `dedup_key` 判断是不是同一条告警。
- `group_key` 判断是不是同一个聚合通知包。
- `storm_key` 判断是不是同一个告警风暴范围。

## 7. 策略引擎内部结构

```mermaid
flowchart LR
  event["AlertEvent + Keys"]

  silence["Silence Matcher<br/>静默匹配"]
  dedup["Dedup Processor<br/>去重和状态更新"]
  aggregate["Aggregation Manager<br/>聚合窗口"]
  storm["Storm Detector<br/>风暴检测"]
  inhibit["Inhibit Processor<br/>抑制 / 降频"]
  escalation["Escalation Engine<br/>升级状态机"]
  notify["Notification Decision<br/>通知决策"]
  timeline["Timeline Recorder<br/>处理时间线"]

  event --> silence
  silence --> dedup
  dedup --> aggregate
  aggregate --> storm
  storm --> inhibit
  inhibit --> escalation
  escalation --> notify
  notify --> timeline
```

## 8. 告警生命周期

```mermaid
stateDiagram-v2
  [*] --> Received
  Received --> Silenced: 命中静默
  Received --> Deduplicated: 未静默
  Deduplicated --> Grouped: 进入聚合包
  Grouped --> StormMode: 触发风暴
  Grouped --> Notified: 正常通知
  StormMode --> SummaryNotified: 摘要通知
  Notified --> Acknowledged: 人工认领
  Notified --> Escalated: 超时未认领
  Escalated --> Acknowledged: 人工认领
  Acknowledged --> Investigating: 开始处理
  Investigating --> Resolved: 上游恢复
  Resolved --> Closed: 人工关闭
  SummaryNotified --> Resolved: 上游恢复
  Silenced --> [*]
  Closed --> [*]
```

## 9. MVP 部署架构

```mermaid
flowchart LR
  alertmanager["Alertmanager / Grafana / Custom Webhook"]
  app["AlertFlow 单体服务<br/>API + Worker + Web UI"]
  sqlite["SQLite<br/>MVP 默认存储"]
  feishu["飞书 / 钉钉"]
  browser["浏览器管理台"]

  alertmanager --> app
  app <--> sqlite
  app --> feishu
  browser --> app
```

MVP 建议先采用单体架构：

- 一个 Go 服务承载 API、Webhook 和策略处理。
- SQLite 作为默认存储。
- 策略执行先放在进程内。
- 通知渠道先实现一个，例如飞书或钉钉。
- 后续再拆 Redis、Worker、MySQL、队列和 Helm 部署。

## 10. 进阶部署架构

```mermaid
flowchart LR
  sources["告警源<br/>Alertmanager / Grafana / Zabbix / Custom"]
  api["API Gateway<br/>Webhook + Management API"]
  queue["Queue<br/>Redis Stream / NATS"]
  worker["Strategy Worker<br/>治理策略执行"]
  db["MySQL / PostgreSQL"]
  redis["Redis<br/>窗口计数 / 延迟任务 / 缓存"]
  notifier["Notifier Worker"]
  web["Web Console"]
  channels["通知渠道<br/>飞书 / 钉钉 / 企业微信 / 邮件"]

  sources --> api
  api --> queue
  api <--> db
  worker --> queue
  worker <--> db
  worker <--> redis
  worker --> notifier
  notifier --> channels
  web --> api
```

进阶版适合更高吞吐或多实例部署：

- Webhook API 和策略 Worker 拆分。
- 使用队列削峰。
- Redis 承载风暴窗口计数、聚合窗口和延迟升级任务。
- MySQL 或 PostgreSQL 存储长期事件。
- Notifier 独立处理通知重试和限流。
