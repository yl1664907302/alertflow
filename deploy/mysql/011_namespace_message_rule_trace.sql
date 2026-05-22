SET @has_rule_id := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'namespace_messages'
    AND COLUMN_NAME = 'event_build_rule_id'
);

SET @add_rule_id := IF(
  @has_rule_id = 0,
  'ALTER TABLE namespace_messages ADD COLUMN event_build_rule_id VARCHAR(128) NOT NULL DEFAULT '''' AFTER error_message',
  'SELECT 1'
);
PREPARE stmt FROM @add_rule_id;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_rule_name := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'namespace_messages'
    AND COLUMN_NAME = 'event_build_rule_name'
);

SET @add_rule_name := IF(
  @has_rule_name = 0,
  'ALTER TABLE namespace_messages ADD COLUMN event_build_rule_name VARCHAR(128) NOT NULL DEFAULT '''' AFTER event_build_rule_id',
  'SELECT 1'
);
PREPARE stmt FROM @add_rule_name;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

INSERT INTO schema_migrations (version)
VALUES ('011_namespace_message_rule_trace')
ON DUPLICATE KEY UPDATE applied_at = applied_at;
