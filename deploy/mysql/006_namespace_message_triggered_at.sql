SET @schema_name := DATABASE();

SET @column_exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = @schema_name
    AND TABLE_NAME = 'namespace_messages'
    AND COLUMN_NAME = 'triggered_at'
);
SET @ddl := IF(
  @column_exists = 0,
  'ALTER TABLE namespace_messages ADD COLUMN triggered_at DATETIME(3) NULL AFTER received_at',
  'SELECT 1'
);
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @index_exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.STATISTICS
  WHERE TABLE_SCHEMA = @schema_name
    AND TABLE_NAME = 'namespace_messages'
    AND INDEX_NAME = 'idx_namespace_messages_namespace_triggered'
);
SET @ddl := IF(
  @index_exists = 0,
  'ALTER TABLE namespace_messages ADD KEY idx_namespace_messages_namespace_triggered (namespace_name, triggered_at)',
  'SELECT 1'
);
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

UPDATE namespace_messages
SET triggered_at = STR_TO_DATE(
  LEFT(REPLACE(JSON_UNQUOTE(JSON_EXTRACT(event_json, '$.starts_at')), 'T', ' '), 19),
  '%Y-%m-%d %H:%i:%s'
)
WHERE triggered_at IS NULL
  AND event_json IS NOT NULL
  AND JSON_EXTRACT(event_json, '$.starts_at') IS NOT NULL;

INSERT INTO schema_migrations (version)
VALUES ('006_namespace_message_triggered_at')
ON DUPLICATE KEY UPDATE applied_at = applied_at;
