UPDATE standard_fields
SET display_name = CASE field_key
  WHEN 'alert_name' THEN '名称'
  WHEN 'status' THEN '状态'
  WHEN 'severity' THEN '等级'
  ELSE display_name
END
WHERE field_key IN ('alert_name', 'status', 'severity');

INSERT INTO schema_migrations (version)
VALUES ('012_compact_alert_field_names')
ON DUPLICATE KEY UPDATE applied_at = applied_at;
