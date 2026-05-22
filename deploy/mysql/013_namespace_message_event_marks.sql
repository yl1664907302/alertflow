SET @schema_name := DATABASE();

SET @has_dedup_key := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = @schema_name
    AND TABLE_NAME = 'namespace_messages'
    AND COLUMN_NAME = 'dedup_key'
);

SET @add_dedup_key := IF(
  @has_dedup_key = 0,
  'ALTER TABLE namespace_messages ADD COLUMN dedup_key VARCHAR(512) NOT NULL DEFAULT '''' AFTER event_build_rule_name',
  'SELECT 1'
);
PREPARE stmt FROM @add_dedup_key;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_group_key := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = @schema_name
    AND TABLE_NAME = 'namespace_messages'
    AND COLUMN_NAME = 'group_key'
);

SET @add_group_key := IF(
  @has_group_key = 0,
  'ALTER TABLE namespace_messages ADD COLUMN group_key VARCHAR(512) NOT NULL DEFAULT '''' AFTER dedup_key',
  'SELECT 1'
);
PREPARE stmt FROM @add_group_key;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_storm_key := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = @schema_name
    AND TABLE_NAME = 'namespace_messages'
    AND COLUMN_NAME = 'storm_key'
);

SET @add_storm_key := IF(
  @has_storm_key = 0,
  'ALTER TABLE namespace_messages ADD COLUMN storm_key VARCHAR(512) NOT NULL DEFAULT '''' AFTER group_key',
  'SELECT 1'
);
PREPARE stmt FROM @add_storm_key;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_dedup_status := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = @schema_name
    AND TABLE_NAME = 'namespace_messages'
    AND COLUMN_NAME = 'dedup_status'
);

SET @add_dedup_status := IF(
  @has_dedup_status = 0,
  'ALTER TABLE namespace_messages ADD COLUMN dedup_status VARCHAR(32) NOT NULL DEFAULT '''' AFTER storm_key',
  'SELECT 1'
);
PREPARE stmt FROM @add_dedup_status;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_duplicate_count := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = @schema_name
    AND TABLE_NAME = 'namespace_messages'
    AND COLUMN_NAME = 'duplicate_count'
);

SET @add_duplicate_count := IF(
  @has_duplicate_count = 0,
  'ALTER TABLE namespace_messages ADD COLUMN duplicate_count INT NOT NULL DEFAULT 0 AFTER dedup_status',
  'SELECT 1'
);
PREPARE stmt FROM @add_duplicate_count;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @dedup_index_exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.STATISTICS
  WHERE TABLE_SCHEMA = @schema_name
    AND TABLE_NAME = 'namespace_messages'
    AND INDEX_NAME = 'idx_namespace_messages_dedup'
);

SET @add_dedup_index := IF(
  @dedup_index_exists = 0,
  'ALTER TABLE namespace_messages ADD KEY idx_namespace_messages_dedup (namespace_name, dedup_key(191), received_at)',
  'SELECT 1'
);
PREPARE stmt FROM @add_dedup_index;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @dedup_status_index_exists := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.STATISTICS
  WHERE TABLE_SCHEMA = @schema_name
    AND TABLE_NAME = 'namespace_messages'
    AND INDEX_NAME = 'idx_namespace_messages_dedup_status'
);

SET @add_dedup_status_index := IF(
  @dedup_status_index_exists = 0,
  'ALTER TABLE namespace_messages ADD KEY idx_namespace_messages_dedup_status (namespace_name, dedup_status, received_at)',
  'SELECT 1'
);
PREPARE stmt FROM @add_dedup_status_index;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

INSERT INTO schema_migrations (version)
VALUES ('013_namespace_message_event_marks')
ON DUPLICATE KEY UPDATE applied_at = applied_at;
