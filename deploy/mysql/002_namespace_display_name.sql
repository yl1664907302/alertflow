SET @schema_name := DATABASE();
SET @column_exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = @schema_name
    AND TABLE_NAME = 'namespaces'
    AND COLUMN_NAME = 'display_name'
);
SET @ddl := IF(
  @column_exists = 0,
  'ALTER TABLE namespaces ADD COLUMN display_name VARCHAR(128) NOT NULL DEFAULT '''' AFTER name',
  'SELECT 1'
);
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

UPDATE namespaces
SET display_name = name
WHERE display_name = '';

INSERT INTO schema_migrations (version)
VALUES ('002_namespace_display_name')
ON DUPLICATE KEY UPDATE applied_at = applied_at;
