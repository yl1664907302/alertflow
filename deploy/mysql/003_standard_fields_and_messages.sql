SET @schema_name := DATABASE();

SET @column_exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = @schema_name
    AND TABLE_NAME = 'namespaces'
    AND COLUMN_NAME = 'description'
);
SET @ddl := IF(
  @column_exists = 0,
  'ALTER TABLE namespaces ADD COLUMN description VARCHAR(512) NOT NULL DEFAULT '''' AFTER display_name',
  'SELECT 1'
);
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

UPDATE namespaces
SET description = CONCAT(display_name, ' namespace')
WHERE description = '';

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

CREATE TABLE IF NOT EXISTS namespace_messages (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  namespace_name VARCHAR(128) NOT NULL,
  provider VARCHAR(64) NOT NULL,
  parse_status VARCHAR(32) NOT NULL,
  error_message VARCHAR(1024) NOT NULL DEFAULT '',
  event_json JSON NULL,
  raw_payload_json JSON NOT NULL,
  received_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  KEY idx_namespace_messages_namespace_received (namespace_name, received_at),
  KEY idx_namespace_messages_parse_status (parse_status),
  CONSTRAINT fk_namespace_messages_namespace FOREIGN KEY (namespace_name) REFERENCES namespaces (name) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

INSERT INTO schema_migrations (version)
VALUES ('003_standard_fields_and_messages')
ON DUPLICATE KEY UPDATE applied_at = applied_at;
