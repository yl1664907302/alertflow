SET @schema_name := DATABASE();

SET @column_exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = @schema_name
    AND TABLE_NAME = 'namespaces'
    AND COLUMN_NAME = 'array_path'
);
SET @ddl := IF(
  @column_exists = 0,
  'ALTER TABLE namespaces ADD COLUMN array_path VARCHAR(512) NOT NULL DEFAULT '''' AFTER source',
  'SELECT 1'
);
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

INSERT INTO schema_migrations (version)
VALUES ('005_namespace_array_path')
ON DUPLICATE KEY UPDATE applied_at = applied_at;
