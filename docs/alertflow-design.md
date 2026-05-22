# AlertFlow 告警治理中心设计文档

配套架构图见：[AlertFlow 架构图](./alertflow-architecture.md)。

存储与运行组件选型见：[AlertFlow 存储与运行组件方案](./storage-runtime-components.md)。

前端卡片样式规范见：[AlertFlow 前端卡片样式规范](./card-style-spec.md)。

## 1. 项目定位

AlertFlow 是一个轻量级告警治理中心，专注处理已经由外部系统产生的告警事件。

它不负责采集指标、不执行 PromQL、不制造原始告警，而是接收来自 Alertmanager、Grafana Alerting、Zabbix、夜莺、云监控或自定义业务系统的 webhook 告警，然后统一完成标准化、去重、聚合、告警风暴治理、升级和通知分发。

核心定位：

```text
任意告警系统
  -> Webhook
  -> AlertFlow
  -> 标准化 / 去重 / 聚合 / 风暴治理 / 升级 / 通知
```

一句话描述：

> AlertFlow 不负责发现问题，而负责治理告警流。

## 2. 与传统告警平台的区别

传统监控告警平台通常负责从数据源中查询数据并生成告警。

例如：

```text
Prometheus / Loki / SQL / 探针
  -> 规则评估
  -> 生成告警
  -> 通知
```

AlertFlow 的模式不同：

```text
外部系统已经产生告警
  -> Webhook 推送
  -> AlertFlow 统一治理
```

因此 AlertFlow 第一阶段不做以下能力：

- 不做 PromQL 查询
- 不做数据源管理
- 不做指标采集
- 不做日志查询
- 不做探针检测
- 不做完整监控平台

AlertFlow 聚焦以下能力：

- 多平台 webhook 接入
- 告警字段标准化
- 告警去重
- 告警聚合
- 告警风暴检测
- 告警抑制与降频
- 告警升级
- 通知分发
- 处理时间线

## 3. 核心概念

### 3.1 Namespace 告警通道空间

Namespace 是 AlertFlow 的核心隔离单位。

一个 namespace 表示一个告警通道空间，它包含一组 webhook 入口、一套字段映射规则、一套告警治理策略和一组通知配置。

Namespace 不等于 Kubernetes namespace，也不等于租户。它更像：

```text
一个 webhook 接入空间 + 一套告警治理策略
```

示例：

```text
payment-prod
  接收生产支付系统告警
  聚合维度：service + alert_name + severity
  风暴维度：service
  critical 5 分钟未认领升级

infra-prod
  接收基础设施 Alertmanager 告警
  聚合维度：cluster + node + alert_name
  风暴维度：cluster
  warning 默认降频

database
  接收 DBA 自定义巡检 webhook
  聚合维度：db_cluster + alert_name
  critical 立即通知 DBA 群
```

推荐 webhook 路由：

```text
POST /api/v1/webhooks/:namespace/:provider
```

示例：

```text
POST /api/v1/webhooks/payment-prod/alertmanager
POST /api/v1/webhooks/payment-prod/grafana
POST /api/v1/webhooks/database/custom
```

### 3.2 标准告警事件 AlertEvent

不同平台的 webhook 数据结构可以完全不同，但进入策略引擎之前，必须被转换成统一的标准告警事件。

策略引擎只处理标准 AlertEvent，不直接读取原始 webhook。

标准事件模型：

```json
{
  "namespace": "payment-prod",
  "provider": "alertmanager",
  "source": "prod-alertmanager-01",
  "event_kind": "metric_alert",
  "alert_name": "HighCPU",
  "status": "firing",
  "severity": "critical",
  "starts_at": "2026-05-17T10:00:00Z",
  "ends_at": null,
  "summary": "CPU usage too high",
  "description": "instance 10.0.1.2 CPU usage is above 90%",
  "labels": {
    "cluster": "prod-k8s",
    "service": "payment",
    "instance": "10.0.1.2",
    "team": "sre"
  },
  "annotations": {
    "grafana": "https://grafana.example.com/...",
    "runbook": "https://wiki.example.com/runbook/high-cpu"
  },
  "custom": {},
  "raw": {}
}
```

核心字段固定，业务差异进入 `labels`、`annotations`、`custom` 和 `raw`。

### 3.3 Raw Payload 原始数据

`raw` 保存 webhook 原始 payload。

它只用于：

- 审计
- 调试字段映射
- 查看原始告警
- 回放测试
- 重新映射

治理策略不直接依赖 `raw`。

## 4. Namespace 字段映射

为了支持任意 webhook 平台，每个 namespace 都需要独立配置字段映射。

字段映射负责把外部 JSON 转换为标准 AlertEvent。

示例配置：

```yaml
namespace: payment-prod
provider: custom

mapping:
  source: $.source
  alert_name: $.alarm.name
  status: $.alarm.state
  severity: $.alarm.level
  starts_at: $.alarm.start_time
  summary: $.message
  description: $.detail
  labels.service: $.service.name
  labels.instance: $.host.ip
  labels.cluster: $.cluster
  labels.team: $.owner.team
  annotations.grafana: $.links.grafana
  annotations.runbook: $.links.runbook
```

### 4.1 状态映射

不同平台的告警状态值不一致，需要映射到统一状态。

标准状态：

```text
firing
resolved
```

示例：

```yaml
value_maps:
  status:
    ALARM: firing
    FIRING: firing
    PROBLEM: firing
    OK: resolved
    RESOLVED: resolved
```

### 4.2 等级映射

不同平台的等级也需要归一化。

标准等级：

```text
critical
warning
info
```

示例：

```yaml
value_maps:
  severity:
    P0: critical
    P1: critical
    P2: warning
    P3: info
    严重: critical
    警告: warning
    提示: info
```

## 5. 治理 Key 模板

字段映射之后，系统需要生成治理 key。

治理 key 是后续去重、聚合和风暴检测的基础。

至少包含三类：

```text
dedup_key
group_key
storm_key
```

### 5.1 dedup_key

`dedup_key` 用于判断是不是同一条告警。

典型粒度：

```text
namespace + alert_name + cluster + service + instance
```

示例：

```yaml
keys:
  dedup_key: "{{ namespace }}|{{ alert_name }}|{{ labels.cluster }}|{{ labels.service }}|{{ labels.instance }}"
```

场景：

```text
10:00 HighCPU instance=10.0.1.2 firing
10:05 HighCPU instance=10.0.1.2 firing
10:20 HighCPU instance=10.0.1.2 resolved
```

这三次事件应该命中同一个 `dedup_key`。

### 5.2 group_key

`group_key` 用于判断哪些告警应该进入同一个聚合包。

它比 `dedup_key` 粗。

示例：

```yaml
keys:
  group_key: "{{ namespace }}|{{ labels.cluster }}|{{ labels.service }}|{{ alert_name }}|{{ severity }}"
```

例如：

```text
HighCPU instance=10.0.1.1
HighCPU instance=10.0.1.2
HighCPU instance=10.0.1.3
```

这些告警是不同告警，因此 `dedup_key` 不同。

但它们可以进入同一个聚合包，因此 `group_key` 相同。

### 5.3 storm_key

`storm_key` 用于判断哪个范围正在发生告警风暴。

它通常比 `group_key` 更粗。

示例：

```yaml
keys:
  storm_key: "{{ namespace }}|{{ labels.cluster }}|{{ labels.service }}"
```

也可以配置成整个 namespace 一个风暴桶：

```yaml
keys:
  storm_key: "{{ namespace }}"
```

### 5.4 Key 生成流程

```text
raw payload
  -> field mapping
  -> canonical AlertEvent
  -> value maps
  -> key template render
  -> raw key
  -> hash key
  -> strategy engine
```

建议数据库同时保存 hash key 和 raw key：

```json
{
  "dedup_key": "sha256:xxx",
  "dedup_key_raw": "payment-prod|HighCPU|prod-k8s|payment|10.0.1.2",
  "group_key": "sha256:yyy",
  "group_key_raw": "payment-prod|prod-k8s|payment|HighCPU|critical",
  "storm_key": "sha256:zzz",
  "storm_key_raw": "payment-prod|prod-k8s|payment"
}
```

## 6. 策略引擎设计

策略引擎只读取统一 AlertEvent 和治理 key。

它不直接读取原始 webhook 字段。

### 6.1 去重策略

目标：

```text
同一条告警重复到达时，不重复创建告警，不重复通知。
```

处理逻辑：

```text
收到 firing:
  如果 dedup_key 不存在:
    创建当前告警
    发送首次通知
  如果 dedup_key 已存在:
    更新 last_received_at
    repeat_count + 1
    不发送重复通知，或按降频策略发送

收到 resolved:
  根据 dedup_key 找到当前告警
  更新 status = resolved
  记录 resolved_at
  结束升级流程
  可选发送恢复通知
```

### 6.2 聚合策略

目标：

```text
把同类告警合并成一个通知包，减少刷屏。
```

示例策略：

```yaml
aggregation:
  enabled: true
  window: 5m
  group_by: group_key
  flush_interval: 1m
```

通知内容示例：

```text
payment 服务发生 HighCPU 告警
等级：critical
聚合窗口：5 分钟
告警数量：23
影响实例：8
最高等级：critical
首次发生：10:00
最近发生：10:04
```

### 6.3 告警风暴检测

目标：

```text
识别短时间内大量告警涌入的异常状态，进入风暴治理模式。
```

示例策略：

```yaml
storm:
  enabled: true
  key: storm_key
  window: 5m
  thresholds:
    total_alerts: 100
    distinct_dedup_keys: 50
    distinct_instances: 20
```

触发条件示例：

```text
5 分钟内 payment-prod|prod-k8s|payment 下：
- 总告警数超过 100
- 或不同告警超过 50
- 或影响实例超过 20
```

风暴模式动作：

- 停止逐条通知
- 改为摘要通知
- 降低通知频率
- 自动抑制低等级告警
- 生成风暴摘要
- 记录根因候选

风暴摘要示例：

```text
payment 服务进入告警风暴模式
5 分钟内收到 132 条告警
影响 46 个实例
最高等级 critical
最早告警 PodCrashLoop
关联告警 HighErrorRate、HighLatency、InstanceDown
当前策略：每 5 分钟发送一次摘要，warning 告警暂时抑制
```

### 6.4 告警升级策略

目标：

```text
严重告警长时间无人处理时，自动升级通知对象。
```

告警处理状态：

```text
new
notified
acknowledged
investigating
resolved
closed
escalated
suppressed
silenced
```

示例状态机：

```text
new
  -> notified
  -> acknowledged
  -> investigating
  -> resolved
  -> closed

notified
  -> timeout
  -> escalated

escalated
  -> still_firing
  -> escalated_again
```

示例策略：

```yaml
escalation:
  enabled: true
  rules:
    - match:
        severity: critical
      steps:
        - after: 0m
          notify: feishu_primary
        - after: 5m
          if: not_acknowledged
          notify: feishu_oncall
        - after: 15m
          if: not_resolved
          notify: feishu_manager
```

### 6.5 抑制与静默

静默用于主动屏蔽某些告警。

示例：

```yaml
silence:
  - name: dev environment warning silence
    match:
      labels.env: dev
      severity: warning
    starts_at: "2026-05-17T00:00:00+08:00"
    ends_at: "2026-05-18T00:00:00+08:00"
```

抑制用于在更高级别告警存在时压制低级别告警。

示例：

```yaml
inhibit:
  - name: suppress warning when critical exists
    source_match:
      severity: critical
      labels.service: "{{ labels.service }}"
    target_match:
      severity: warning
      labels.service: "{{ labels.service }}"
```

## 7. 整体处理流程

```text
1. 接收 webhook
2. 根据 namespace 和 provider 找到配置
3. 校验 token / secret
4. 保存 raw payload
5. 执行字段映射
6. 执行 status / severity 归一化
7. 生成标准 AlertEvent
8. 渲染 dedup_key / group_key / storm_key
9. 执行静默规则
10. 执行去重
11. 执行聚合
12. 执行风暴检测
13. 执行抑制和降频
14. 执行升级状态机
15. 发送通知
16. 记录事件时间线
```

## 8. API 草案

### 8.1 Webhook 接入

```text
POST /api/v1/webhooks/:namespace/:provider
```

示例：

```text
POST /api/v1/webhooks/payment-prod/alertmanager
POST /api/v1/webhooks/payment-prod/grafana
POST /api/v1/webhooks/database/custom
```

### 8.2 Namespace 管理

```text
GET    /api/v1/namespaces
POST   /api/v1/namespaces
GET    /api/v1/namespaces/:namespace
PUT    /api/v1/namespaces/:namespace
DELETE /api/v1/namespaces/:namespace
```

### 8.3 字段映射测试

```text
POST /api/v1/namespaces/:namespace/mapping/test
```

请求：

```json
{
  "payload": {
    "alarm": {
      "name": "HighCPU",
      "state": "ALARM",
      "level": "P0"
    },
    "host": {
      "ip": "10.0.1.2"
    }
  }
}
```

响应：

```json
{
  "alert_event": {
    "alert_name": "HighCPU",
    "status": "firing",
    "severity": "critical",
    "labels": {
      "instance": "10.0.1.2"
    }
  },
  "keys": {
    "dedup_key_raw": "payment-prod|HighCPU|10.0.1.2",
    "group_key_raw": "payment-prod|HighCPU|critical",
    "storm_key_raw": "payment-prod"
  },
  "warnings": [
    "starts_at is missing, receive time will be used"
  ]
}
```

### 8.4 告警处理

```text
GET  /api/v1/alerts/current
GET  /api/v1/alerts/history
GET  /api/v1/alerts/:id
POST /api/v1/alerts/:id/ack
POST /api/v1/alerts/:id/close
POST /api/v1/alerts/:id/comment
```

### 8.5 聚合包与风暴

```text
GET /api/v1/groups/current
GET /api/v1/groups/:id
GET /api/v1/storms/current
GET /api/v1/storms/:id
```

## 9. 存储模型草案

### 9.1 namespaces

```text
id
name
display_name
description
provider_configs
mapping_config
value_maps
key_templates
strategy_config
notification_config
secret_hash
enabled
created_at
updated_at
```

### 9.2 alert_events

保存标准化后的告警事件。

```text
id
namespace
provider
source
alert_name
status
severity
starts_at
ends_at
received_at
summary
description
labels_json
annotations_json
custom_json
raw_json
dedup_key
dedup_key_raw
group_key
group_key_raw
storm_key
storm_key_raw
created_at
updated_at
```

### 9.3 alert_current

保存当前活跃告警。

```text
id
namespace
dedup_key
latest_event_id
alert_name
status
severity
first_triggered_at
last_received_at
resolved_at
repeat_count
ack_status
ack_by
ack_at
closed_by
closed_at
group_key
storm_key
created_at
updated_at
```

### 9.4 alert_groups

保存聚合包。

```text
id
namespace
group_key
group_key_raw
status
severity_max
alert_count
distinct_alert_count
distinct_instance_count
first_seen_at
last_seen_at
last_notified_at
created_at
updated_at
```

### 9.5 alert_storms

保存告警风暴事件。

```text
id
namespace
storm_key
storm_key_raw
status
window_start
window_end
total_alerts
distinct_dedup_keys
distinct_instances
severity_max
first_alert_name
root_candidate_json
summary
started_at
ended_at
created_at
updated_at
```

### 9.6 alert_timelines

保存告警处理时间线。

```text
id
namespace
alert_id
event_type
operator
message
metadata_json
created_at
```

事件类型示例：

```text
received
deduplicated
grouped
storm_detected
notified
acknowledged
escalated
resolved
closed
commented
silenced
suppressed
```

## 10. MVP 范围

第一阶段只做最核心闭环：

1. Namespace 管理
2. 通用 webhook 接入
3. Alertmanager provider 内置适配
4. 自定义 JSON 字段映射
5. status / severity 值映射
6. dedup_key / group_key / storm_key 模板
7. 去重
8. 聚合
9. 告警风暴检测
10. 飞书或钉钉通知
11. 当前告警列表
12. 历史告警列表
13. 认领和关闭
14. 处理时间线
15. 映射测试工具

第一阶段不做：

- PromQL 规则引擎
- 数据源管理
- K8s 事件采集
- 日志查询
- 链路追踪
- 复杂多租户
- LDAP / OIDC
- AI 分析
- 复杂值班排班

## 11. 技术选型建议

后端：

```text
Go + Gin/Fiber
SQLite 起步，后续兼容 MySQL/PostgreSQL
Redis 可选，MVP 可先不用
```

前端：

```text
Vue 3 + TypeScript
Element Plus / Naive UI
```

部署：

```text
单二进制 + 配置文件
Docker Compose
后续 Helm
```

策略执行：

```text
MVP：进程内执行
后续：队列化处理，支持 Redis Stream / NATS
```

## 12. 产品差异化

AlertFlow 的优势不在于功能更多，而在于告警治理更强。

核心卖点：

```text
1000 条告警进入系统
不是转发 1000 条通知
而是压缩成少数几个事件包
识别告警风暴
抑制低价值噪音
升级无人处理的严重告警
沉淀完整处理时间线
```

可以重点打磨以下能力：

- 字段映射测试
- 策略 dry-run
- 历史告警回放
- 聚合解释
- 风暴摘要
- 升级时间线
- 通知预览

这些能力能让 AlertFlow 和普通告警平台拉开差距。

## 13. 后续路线

### Phase 1：告警接入与标准化

- Namespace
- Webhook 接入
- AlertEvent 标准模型
- 字段映射
- 映射测试

### Phase 2：告警治理核心

- 去重
- 聚合
- 风暴检测
- 静默
- 通知

### Phase 3：处理闭环

- 当前告警
- 历史告警
- 认领
- 关闭
- 评论
- 时间线
- 升级策略

### Phase 4：高级能力

- 策略 dry-run
- 历史回放
- 风暴根因候选
- 通知预览
- 多通知渠道
- 多存储后端

## 14. 核心原则

1. 外部格式可以灵活，内部事件必须统一。
2. 字段映射负责理解外部世界，策略引擎负责执行内部规则。
3. 策略只依赖元信息、核心字段、labels 和 annotations。
4. raw payload 只用于审计、调试和回放，不直接参与治理策略。
5. namespace 必须参与所有 key，避免不同告警空间互相污染。
6. dedup_key 决定同一条告警，group_key 决定同一组告警，storm_key 决定同一个风暴范围。
7. 第一版不做监控平台，只做告警治理中心。
