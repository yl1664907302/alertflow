SET @schema_name := DATABASE();

SET @column_exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = @schema_name
    AND TABLE_NAME = 'standard_fields'
    AND COLUMN_NAME = 'system_field'
);
SET @ddl := IF(
  @column_exists = 0,
  'ALTER TABLE standard_fields ADD COLUMN system_field TINYINT(1) NOT NULL DEFAULT 0 AFTER builtin',
  'SELECT 1'
);
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

INSERT INTO standard_fields (field_key, display_name, data_type, required, builtin, system_field, description, sort_order, enabled)
VALUES
  ('namespace', 'Namespace', 'string', 1, 1, 1, 'AlertFlow 接入空间标识，由系统上下文注入', 1, 1),
  ('provider', '来源平台', 'string', 1, 1, 1, '稳定的接入来源，例如 nightingale / alertmanager', 5, 1)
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
VALUES ('010_standard_field_system_tag')
ON DUPLICATE KEY UPDATE applied_at = applied_at;
