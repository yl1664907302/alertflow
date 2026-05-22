SET @schema_name := DATABASE();

SET @column_exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = @schema_name
    AND TABLE_NAME = 'namespaces'
    AND COLUMN_NAME = 'event_build_rules_json'
);
SET @ddl := IF(
  @column_exists = 0,
  'ALTER TABLE namespaces ADD COLUMN event_build_rules_json JSON NULL AFTER mapping_json',
  'SELECT 1'
);
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

INSERT INTO schema_migrations (version)
VALUES ('008_namespace_event_build_rules')
ON DUPLICATE KEY UPDATE applied_at = applied_at;
