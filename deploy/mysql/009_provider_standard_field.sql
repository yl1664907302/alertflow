INSERT INTO standard_fields (field_key, display_name, data_type, required, builtin, description, sort_order, enabled)
VALUES
  ('provider', '来源平台', 'string', 1, 1, '稳定的接入来源，例如 nightingale / alertmanager', 5, 1)
ON DUPLICATE KEY UPDATE
  display_name = VALUES(display_name),
  data_type = VALUES(data_type),
  required = VALUES(required),
  builtin = VALUES(builtin),
  description = VALUES(description),
  sort_order = VALUES(sort_order),
  enabled = VALUES(enabled);

INSERT INTO schema_migrations (version)
VALUES ('009_provider_standard_field')
ON DUPLICATE KEY UPDATE applied_at = applied_at;
