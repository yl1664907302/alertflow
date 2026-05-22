CREATE TABLE IF NOT EXISTS schema_migrations (
  version VARCHAR(64) NOT NULL PRIMARY KEY,
  applied_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS namespaces (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(128) NOT NULL,
  display_name VARCHAR(128) NOT NULL DEFAULT '',
  description VARCHAR(512) NOT NULL DEFAULT '',
  provider VARCHAR(64) NOT NULL,
  source VARCHAR(128) NOT NULL DEFAULT '',
  array_path VARCHAR(512) NOT NULL DEFAULT '',
  mapping_json JSON NOT NULL,
  event_build_rules_json JSON NULL,
  value_maps_json JSON NOT NULL,
  key_templates_json JSON NOT NULL,
  dedup_policy_json JSON NOT NULL DEFAULT (JSON_OBJECT('enabled', true, 'window_seconds', 600, 'reset_on_resolved', true)),
  enabled TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_namespaces_name (name),
  KEY idx_namespaces_provider (provider),
  KEY idx_namespaces_enabled (enabled)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS standard_fields (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  field_key VARCHAR(128) NOT NULL,
  display_name VARCHAR(128) NOT NULL,
  data_type VARCHAR(32) NOT NULL,
  required TINYINT(1) NOT NULL DEFAULT 0,
  builtin TINYINT(1) NOT NULL DEFAULT 1,
  system_field TINYINT(1) NOT NULL DEFAULT 0,
  description VARCHAR(512) NOT NULL DEFAULT '',
  sort_order INT NOT NULL DEFAULT 0,
  enabled TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_standard_fields_key (field_key),
  KEY idx_standard_fields_enabled_sort (enabled, sort_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS namespace_messages (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  namespace_name VARCHAR(128) NOT NULL,
  provider VARCHAR(64) NOT NULL,
  parse_status VARCHAR(32) NOT NULL,
  error_message VARCHAR(1024) NOT NULL DEFAULT '',
  event_build_rule_id VARCHAR(128) NOT NULL DEFAULT '',
  event_build_rule_name VARCHAR(128) NOT NULL DEFAULT '',
  event_json JSON NULL,
  raw_payload_json JSON NOT NULL,
  received_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  triggered_at DATETIME(3) NULL,
  ended_at DATETIME(3) NULL,
  KEY idx_namespace_messages_namespace_received (namespace_name, received_at),
  KEY idx_namespace_messages_namespace_triggered (namespace_name, triggered_at),
  KEY idx_namespace_messages_namespace_ended (namespace_name, ended_at),
  KEY idx_namespace_messages_parse_status (parse_status),
  CONSTRAINT fk_namespace_messages_namespace FOREIGN KEY (namespace_name) REFERENCES namespaces (name) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS alert_events (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  namespace_id BIGINT UNSIGNED NULL,
  namespace_name VARCHAR(128) NOT NULL,
  provider VARCHAR(64) NOT NULL,
  source VARCHAR(128) NOT NULL DEFAULT '',
  event_kind VARCHAR(64) NOT NULL DEFAULT '',
  alert_name VARCHAR(256) NOT NULL,
  status VARCHAR(32) NOT NULL,
  severity VARCHAR(32) NOT NULL,
  starts_at DATETIME(3) NULL,
  ends_at DATETIME(3) NULL,
  summary VARCHAR(1024) NOT NULL DEFAULT '',
  description TEXT NULL,
  labels_json JSON NOT NULL,
  annotations_json JSON NOT NULL,
  custom_json JSON NOT NULL,
  raw_payload_json JSON NOT NULL,
  dedup_key VARCHAR(96) NOT NULL,
  group_key VARCHAR(96) NOT NULL,
  storm_key VARCHAR(96) NOT NULL,
  dedup_raw VARCHAR(1024) NOT NULL,
  group_raw VARCHAR(1024) NOT NULL,
  storm_raw VARCHAR(1024) NOT NULL,
  repeat_count INT UNSIGNED NOT NULL DEFAULT 1,
  received_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  KEY idx_alert_events_namespace_received (namespace_name, received_at),
  KEY idx_alert_events_status_severity (status, severity),
  KEY idx_alert_events_alert_name (alert_name),
  KEY idx_alert_events_dedup_key (dedup_key),
  KEY idx_alert_events_group_key (group_key),
  KEY idx_alert_events_storm_key (storm_key),
  CONSTRAINT fk_alert_events_namespace FOREIGN KEY (namespace_id) REFERENCES namespaces (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS alert_groups (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  namespace_id BIGINT UNSIGNED NULL,
  namespace_name VARCHAR(128) NOT NULL,
  group_key VARCHAR(96) NOT NULL,
  group_raw VARCHAR(1024) NOT NULL,
  status VARCHAR(32) NOT NULL,
  severity VARCHAR(32) NOT NULL,
  event_count INT UNSIGNED NOT NULL DEFAULT 0,
  latest_event_id BIGINT UNSIGNED NULL,
  first_seen_at DATETIME(3) NOT NULL,
  last_seen_at DATETIME(3) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_alert_groups_namespace_group (namespace_name, group_key),
  KEY idx_alert_groups_status_severity (status, severity),
  KEY idx_alert_groups_last_seen (last_seen_at),
  CONSTRAINT fk_alert_groups_namespace FOREIGN KEY (namespace_id) REFERENCES namespaces (id) ON DELETE SET NULL,
  CONSTRAINT fk_alert_groups_latest_event FOREIGN KEY (latest_event_id) REFERENCES alert_events (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS storm_windows (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  namespace_id BIGINT UNSIGNED NULL,
  namespace_name VARCHAR(128) NOT NULL,
  storm_key VARCHAR(96) NOT NULL,
  storm_raw VARCHAR(1024) NOT NULL,
  window_started_at DATETIME(3) NOT NULL,
  window_seconds INT UNSIGNED NOT NULL,
  event_count INT UNSIGNED NOT NULL DEFAULT 0,
  severity VARCHAR(32) NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'open',
  action VARCHAR(128) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_storm_windows_bucket (namespace_name, storm_key, window_started_at, window_seconds),
  KEY idx_storm_windows_status_count (status, event_count),
  KEY idx_storm_windows_started (window_started_at),
  CONSTRAINT fk_storm_windows_namespace FOREIGN KEY (namespace_id) REFERENCES namespaces (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS alert_timelines (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  alert_event_id BIGINT UNSIGNED NULL,
  namespace_id BIGINT UNSIGNED NULL,
  namespace_name VARCHAR(128) NOT NULL,
  action_type VARCHAR(64) NOT NULL,
  actor VARCHAR(128) NOT NULL DEFAULT '',
  note TEXT NULL,
  metadata_json JSON NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  KEY idx_alert_timelines_event (alert_event_id, created_at),
  KEY idx_alert_timelines_namespace_created (namespace_name, created_at),
  KEY idx_alert_timelines_action_type (action_type),
  CONSTRAINT fk_alert_timelines_event FOREIGN KEY (alert_event_id) REFERENCES alert_events (id) ON DELETE SET NULL,
  CONSTRAINT fk_alert_timelines_namespace FOREIGN KEY (namespace_id) REFERENCES namespaces (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS silence_rules (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  namespace_id BIGINT UNSIGNED NULL,
  namespace_name VARCHAR(128) NOT NULL,
  name VARCHAR(128) NOT NULL,
  matcher_json JSON NOT NULL,
  starts_at DATETIME(3) NOT NULL,
  ends_at DATETIME(3) NOT NULL,
  created_by VARCHAR(128) NOT NULL DEFAULT '',
  enabled TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  KEY idx_silence_rules_namespace_enabled (namespace_name, enabled),
  KEY idx_silence_rules_time_range (starts_at, ends_at),
  CONSTRAINT fk_silence_rules_namespace FOREIGN KEY (namespace_id) REFERENCES namespaces (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

INSERT INTO standard_fields (field_key, display_name, data_type, required, builtin, system_field, description, sort_order, enabled)
VALUES
  ('namespace', 'Namespace', 'string', 1, 1, 1, 'AlertFlow 接入空间标识，由系统上下文注入', 1, 1),
  ('provider', '来源平台', 'string', 1, 1, 1, '稳定的接入来源，例如 nightingale / alertmanager', 5, 1),
  ('alert_name', '名称', 'string', 1, 1, 0, '统一告警名称', 10, 1),
  ('status', '状态', 'enum', 1, 1, 0, 'firing / resolved / unknown', 20, 1),
  ('severity', '等级', 'enum', 1, 1, 0, 'critical / warning / info', 30, 1),
  ('source', '告警源', 'string', 0, 1, 0, '来源系统或采集器', 40, 1),
  ('event_kind', '事件类型', 'string', 0, 1, 0, '平台侧事件类型', 50, 1),
  ('summary', '摘要', 'string', 0, 1, 0, '短描述', 60, 1),
  ('description', '详情', 'string', 0, 1, 0, '长描述', 70, 1),
  ('starts_at', '开始时间', 'datetime', 0, 1, 0, '告警开始时间', 80, 1),
  ('ends_at', '结束时间', 'datetime', 0, 1, 0, '告警结束时间', 90, 1),
  ('fingerprint', '告警指纹', 'string', 0, 1, 0, 'Alertmanager 单条告警指纹', 100, 1),
  ('generator_url', '详情链接', 'url', 0, 1, 0, '图表、日志或规则链接', 110, 1),
  ('labels.instance', '实例', 'string', 0, 1, 0, '实例、主机或 Pod', 120, 1),
  ('labels.job', '任务', 'string', 0, 1, 0, 'Prometheus job 或等价字段', 130, 1),
  ('labels.service', '服务', 'string', 0, 1, 0, '业务服务名', 140, 1),
  ('labels.service_name', '服务名', 'string', 0, 1, 0, 'Alertmanager service_name 或等价业务服务名', 150, 1),
  ('labels.env', '环境', 'string', 0, 1, 0, 'prod / staging / test 等环境标签', 160, 1),
  ('labels.idc', '机房', 'string', 0, 1, 0, 'IDC、地域或可用区标签', 170, 1),
  ('labels.alertgroup', '告警组', 'string', 0, 1, 0, 'Alertmanager 告警分组标签', 180, 1),
  ('annotations.runbook_url', 'Runbook', 'url', 0, 1, 0, '处置文档链接', 190, 1),
  ('annotations.generator_url', '详情链接', 'url', 0, 1, 0, '兼容旧映射的详情链接字段', 200, 1),
  ('source.receiver', '接收器', 'string', 0, 1, 0, 'Alertmanager receiver', 210, 1),
  ('source.external_url', '外部地址', 'url', 0, 1, 0, 'Alertmanager externalURL', 220, 1),
  ('source.group_key', '分组 Key', 'string', 0, 1, 0, 'Alertmanager groupKey', 230, 1),
  ('source.truncated_alerts', '截断数量', 'number', 0, 1, 0, 'Alertmanager truncatedAlerts', 240, 1)
ON DUPLICATE KEY UPDATE
  display_name = VALUES(display_name),
  data_type = VALUES(data_type),
  required = VALUES(required),
  builtin = VALUES(builtin),
  system_field = VALUES(system_field),
  description = VALUES(description),
  sort_order = VALUES(sort_order),
  enabled = VALUES(enabled);

INSERT INTO schema_migrations (version)
VALUES ('001_init_schema')
ON DUPLICATE KEY UPDATE applied_at = applied_at;
