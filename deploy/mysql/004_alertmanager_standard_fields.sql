INSERT INTO standard_fields (field_key, display_name, data_type, required, builtin, description, sort_order, enabled)
VALUES
  ('fingerprint', '告警指纹', 'string', 0, 1, 'Alertmanager 单条告警指纹', 100, 1),
  ('generator_url', '详情链接', 'url', 0, 1, '图表、日志或规则链接', 110, 1),
  ('labels.instance', '实例', 'string', 0, 1, '实例、主机或 Pod', 120, 1),
  ('labels.job', '任务', 'string', 0, 1, 'Prometheus job 或等价字段', 130, 1),
  ('labels.service', '服务', 'string', 0, 1, '业务服务名', 140, 1),
  ('labels.service_name', '服务名', 'string', 0, 1, 'Alertmanager service_name 或等价业务服务名', 150, 1),
  ('labels.env', '环境', 'string', 0, 1, 'prod / staging / test 等环境标签', 160, 1),
  ('labels.idc', '机房', 'string', 0, 1, 'IDC、地域或可用区标签', 170, 1),
  ('labels.alertgroup', '告警组', 'string', 0, 1, 'Alertmanager 告警分组标签', 180, 1),
  ('annotations.runbook_url', 'Runbook', 'url', 0, 1, '处置文档链接', 190, 1),
  ('annotations.generator_url', '详情链接', 'url', 0, 1, '兼容旧映射的详情链接字段', 200, 1),
  ('source.receiver', '接收器', 'string', 0, 1, 'Alertmanager receiver', 210, 1),
  ('source.external_url', '外部地址', 'url', 0, 1, 'Alertmanager externalURL', 220, 1),
  ('source.group_key', '分组 Key', 'string', 0, 1, 'Alertmanager groupKey', 230, 1),
  ('source.truncated_alerts', '截断数量', 'number', 0, 1, 'Alertmanager truncatedAlerts', 240, 1)
ON DUPLICATE KEY UPDATE
  display_name = VALUES(display_name),
  data_type = VALUES(data_type),
  required = VALUES(required),
  builtin = VALUES(builtin),
  description = VALUES(description),
  sort_order = VALUES(sort_order),
  enabled = VALUES(enabled);

INSERT INTO schema_migrations (version)
VALUES ('004_alertmanager_standard_fields')
ON DUPLICATE KEY UPDATE applied_at = applied_at;
