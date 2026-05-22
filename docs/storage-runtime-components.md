# AlertFlow 存储与运行组件方案

本文档定义 AlertFlow 在告警治理场景下的组件分工、数据边界和演进路径。

结论先行：

```text
MySQL = 控制面 + 当前事实 + 少量近期消息
Redis = 实时策略状态 + 短期窗口 + 异步队列
Loki  = 处理后事件流 + 历史检索 + 审计回放
```

第一阶段采用：

```text
Go API + MySQL + Redis + Redis Streams
```

第二阶段补充：

```text
Loki + Grafana
```

ClickHouse、Kafka、NATS 暂不引入，等事件量和分析诉求明确后再评估。

## 1. 数据分类

AlertFlow 内部数据可以分为四类：

| 类型 | 示例 | 读写特征 | 推荐组件 |
| --- | --- | --- | --- |
| 配置数据 | Namespace、标准字库、字段映射、策略规则、通知路由 | 低频修改，需要事务和审计 | MySQL |
| 当前状态 | 当前告警、聚合组、风暴窗口、认领状态、静音规则 | 高频读取，中频更新，需要准确事实 | MySQL |
| 实时窗口 | 去重窗口、聚合窗口、风暴计数、升级定时器 | 高频读写，短 TTL，过期即失效 | Redis |
| 历史过程 | 处理后的 AlertEvent、策略决策、通知投递记录、风暴回放 | 追加写，按时间查询，长期检索 | Loki |

关键原则：

```text
Redis 负责实时判断。
MySQL 负责留下事实。
Loki 负责回看过程。
```

## 2. 总体架构

```mermaid
flowchart LR
  source["外部告警平台"] --> gateway["Go Webhook API"]
  gateway --> mapping["Namespace 字段映射"]
  mapping --> event["标准 AlertEvent"]

  event --> engine["策略引擎"]
  engine <--> redis["Redis<br/>短期窗口状态"]
  engine --> mysql["MySQL<br/>当前事实和配置"]
  engine --> stream["Redis Streams<br/>异步任务队列"]

  stream --> lokiWriter["Loki Writer"]
  stream --> notifier["Notifier"]

  lokiWriter --> loki["Loki<br/>事件流和审计"]
  notifier --> channels["通知渠道"]

  ui["Semi Console"] <--> mysql
  grafana["Grafana"] --> loki
```

核心链路：

```text
Webhook
  -> 字段映射
  -> 标准 AlertEvent
  -> 策略引擎
  -> Redis 判断窗口状态
  -> MySQL 更新当前状态
  -> Redis Streams 投递异步任务
  -> Loki / 通知渠道
```

## 3. MySQL 的职责

MySQL 是 AlertFlow 的控制面和事实库。

适合存储：

- Namespace
- 标准字库
- 字段映射
- 策略配置
- 通知路由
- 当前告警状态
- 当前聚合组
- 当前风暴窗口
- 静音规则
- 认领、解决、升级等处理记录
- 最近经过消息

不建议 MySQL 承担：

- 长期海量 raw payload 存储
- 每条告警的实时窗口判断
- 高频风暴计数
- 大规模历史检索和统计分析

### 3.1 当前建议表

```text
namespaces
standard_fields
namespace_messages
alert_events
current_alerts
alert_groups
storm_windows
silence_rules
strategy_rules
alert_timelines
notification_records
```

`namespace_messages` 的定位要明确：

```text
它是近期消息表，不是长期日志仓库。
```

用途：

- 字段映射时查看当前 Namespace 最新 raw payload。
- Namespace 详情展示最近几条经过消息。
- 短期排障和审计。

建议保留策略：

```text
默认保留 7-14 天。
详情页默认只查最近 5 条。
管理页最多分页查询最近 N 天。
raw payload 不做复杂查询。
```

## 4. Redis 的职责

Redis 是策略引擎的临时记忆。

它不负责保存告警历史，而负责回答这类问题：

```text
这条告警最近来过吗？
这个聚合窗口还开着吗？
这个 storm_key 5 分钟内来了多少次？
这个告警是否到升级时间了？
这个通知任务是否已经投递过？
```

### 4.1 去重窗口

目标：同一条告警短时间内重复出现时，不重复通知。

Key 示例：

```text
dedup:{namespace}:{dedup_key}
```

处理逻辑：

```text
SET dedup:payment-prod:abc123 1 NX EX 60
```

结果：

- 设置成功：说明这是窗口内第一次出现，允许进入通知或聚合流程。
- 设置失败：说明窗口内已出现过，认为是重复告警，只增加重复计数。

### 4.2 聚合窗口

目标：将短时间内同组告警合并成一次通知。

Key 示例：

```text
group:{namespace}:{group_key}
group:{namespace}:{group_key}:events
```

处理逻辑：

```text
首次出现 group_key:
  创建 group 窗口，设置 TTL，例如 30 秒

窗口内继续出现:
  追加事件到 group events

窗口结束:
  worker 生成聚合通知
```

### 4.3 告警风暴计数

目标：识别某类告警在一个时间窗口内爆发。

Key 示例：

```text
storm:{namespace}:{storm_key}:{window_bucket}
```

处理逻辑：

```text
INCR storm:payment-prod:checkout:202605191530
EXPIRE 300
```

当计数超过阈值：

```text
进入风暴模式
降低通知频率
合并展示
升级到值班负责人
```

### 4.4 升级定时器

目标：告警超过指定时间无人处理时触发升级。

使用 Redis ZSET：

```text
ZADD escalation:due 1716106200 alert_id_123
```

worker 周期扫描：

```text
ZRANGEBYSCORE escalation:due -inf now
```

查到到期项后，再去 MySQL 确认当前状态：

- 已认领：取消升级。
- 已解决：取消升级。
- 仍未处理：执行升级策略。

### 4.5 Redis Streams

Redis Streams 用作 MVP 阶段的异步任务队列。

推荐 Stream：

```text
stream:events:loki
stream:notify
stream:timeline
```

用途：

- Loki 写入异步化。
- 通知投递异步化。
- 策略时间线落库异步化。

约束：

- 使用 consumer group。
- 设置 maxlen 裁剪，避免无限增长。
- worker 失败时通过 pending entries 重试。

## 5. Loki 的职责

Loki 用于保存 AlertFlow 的历史过程。

它不参与在线策略判断，不替代 Redis，也不替代 MySQL。

适合写入 Loki 的内容：

- 标准化后的 AlertEvent。
- 策略决策日志。
- 去重命中记录。
- 聚合窗口记录。
- 风暴检测记录。
- 通知投递结果。
- 映射失败事件。

示例事件：

```json
{
  "type": "alert_event",
  "namespace": "payment-prod",
  "provider": "alertmanager",
  "alert_name": "ApiHighErrorRate",
  "status": "firing",
  "severity": "critical",
  "dedup_key": "sha256:xxx",
  "group_key": "sha256:yyy",
  "storm_key": "sha256:zzz",
  "summary": "checkout api error rate high",
  "received_at": "2026-05-19T10:20:00Z"
}
```

策略决策示例：

```json
{
  "type": "strategy_decision",
  "namespace": "payment-prod",
  "alert_name": "ApiHighErrorRate",
  "decision": "dedup_suppressed",
  "reason": "dedup_key exists in 60s window",
  "dedup_key": "sha256:xxx",
  "decided_at": "2026-05-19T10:20:03Z"
}
```

### 5.1 Loki Label 设计

Loki label 只放低基数字段：

```text
namespace
provider
severity
status
parse_status
event_type
```

谨慎作为 label：

```text
alert_name
source
```

禁止作为 label：

```text
instance
dedup_key
group_key
storm_key
raw payload 字段
trace_id
uuid
```

这些字段放到 JSON body 中，通过 LogQL `| json` 查询。

查询示例：

```logql
{namespace="payment-prod", severity="critical", status="firing"}
| json
| alert_name="ApiHighErrorRate"
```

策略决策查询：

```logql
{namespace="payment-prod", event_type="strategy_decision"}
| json
| decision="dedup_suppressed"
```

## 6. 为什么 Loki 不做实时策略

实时策略要求：

- 低延迟。
- 可控状态。
- 明确的过期窗口。
- 可原子更新。
- 可在每条 webhook 到来时高频调用。

Loki 的强项是日志检索，不是在线状态判断。

不建议这样做：

```text
每来一条 webhook
  -> 查询 Loki 最近 5 分钟
  -> 用查询结果判断去重 / 风暴 / 聚合
```

原因：

- 延迟不可控。
- 查询压力大。
- LogQL 结果不是策略状态源。
- 高并发下不适合作为决策锁。

正确方式：

```text
Redis 做实时判断。
MySQL 记录当前结果。
Loki 异步保存过程。
```

## 7. 为什么 MySQL 不做实时窗口

MySQL 可以做窗口查询，但不适合作为高频实时策略状态。

不推荐每条 webhook 都执行：

```sql
SELECT COUNT(*)
FROM alert_events
WHERE namespace = ?
  AND storm_key = ?
  AND received_at > NOW() - INTERVAL 5 MINUTE;
```

问题：

- 高频查询会影响配置和当前状态读写。
- 窗口状态本身是临时数据，过期后没有业务价值。
- 去重、风暴、升级更需要 TTL、计数器、ZSET、SETNX 这类原子能力。

MySQL 只保留最终事实：

```text
重复了多少次
归属哪个 group
是否进入风暴
是否升级过
谁处理了
```

## 8. 可靠性策略

### 8.1 Redis 异常

Redis 影响实时策略判断。

建议策略：

```text
MVP 阶段:
  Redis 不可用时返回 503，避免错误通知风暴。

后续阶段:
  可配置降级模式：
    - 只落 MySQL
    - 不做去重和风暴判断
    - 通知进入保守模式
```

### 8.2 MySQL 异常

MySQL 是事实库。

建议策略：

```text
MySQL 不可用时:
  webhook 返回 503
  不执行通知
```

原因：如果无法记录当前状态和处理结果，继续通知会造成不可审计的行为。

### 8.3 Loki 异常

Loki 不在主链路。

建议策略：

```text
Loki 写入失败:
  不影响 webhook 返回
  Redis Streams 中保留 pending
  worker 重试
  超过阈值后写入失败记录
```

### 8.4 通知异常

通知投递通过异步队列处理。

建议策略：

```text
投递失败:
  重试
  记录 notification_records
  写入策略时间线
  必要时升级到备用渠道
```

## 9. 阶段规划

### Phase 1: 当前 MVP

组件：

```text
Go API
MySQL
Redis
Semi Console
```

目标：

- Namespace 管理。
- 标准字库。
- 字段映射。
- Webhook 接入。
- 最近经过消息。
- Redis 接入准备。

### Phase 2: 实时策略

组件：

```text
Redis TTL
Redis counter
Redis ZSET
Redis Streams
```

目标：

- 去重。
- 聚合。
- 风暴检测。
- 升级定时器。
- 通知异步化。

### Phase 3: Loki 事件流

组件：

```text
Loki
Grafana
Loki Writer Worker
```

目标：

- AlertEvent 异步写 Loki。
- 策略决策异步写 Loki。
- 处理链路可查询。
- 风暴复盘和历史审计。

### Phase 4: 分析增强

只有当 Loki 和 MySQL 不满足分析需求时，再考虑 ClickHouse。

触发条件：

- 长期保留半年以上。
- 大量按标签做统计报表。
- 需要复杂 SQL 分析。
- Loki 查询体验不满足运营分析。

## 10. 暂不引入的组件

### Kafka / NATS

暂不引入。

理由：

- MVP 阶段 Redis Streams 足够。
- 告警治理链路当前不需要大型事件总线。
- 过早引入会增加部署和运维复杂度。

后续触发条件：

- 多个独立服务都要消费事件。
- Redis Streams 成为吞吐瓶颈。
- 需要跨集群事件总线。

### ClickHouse

暂不引入。

理由：

- 当前核心不是报表分析。
- Loki 已能覆盖事件流检索和审计。
- MySQL 能覆盖当前状态和近期消息。

后续触发条件见 Phase 4。

## 11. 最终决策

AlertFlow 当前推荐组件组合：

```text
Go + MySQL + Redis + Redis Streams + Loki
```

其中：

```text
MySQL:
  配置、当前状态、近期消息、处理事实

Redis:
  去重窗口、聚合窗口、风暴计数、升级定时器、异步任务队列

Loki:
  处理后事件流、策略决策日志、历史检索、审计回放
```

这套方案复杂度可控，同时保留后续扩展空间。

## 12. 参考

- Grafana Loki label best practices: <https://grafana.com/docs/loki/latest/get-started/labels/bp-labels/>
- Grafana Loki labels: <https://grafana.com/docs/loki/latest/get-started/labels/>
- Redis Streams: <https://redis.io/docs/latest/develop/data-types/streams/>
- ClickHouse time-series guide: <https://clickhouse.com/engineering-resources/what-is-time-series-database>
