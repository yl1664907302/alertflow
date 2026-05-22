SET @schema_name := DATABASE();

SET @has_dedup_policy := (
  SELECT COUNT(*)
  FROM INFORMATION_SCHEMA.COLUMNS
  WHERE TABLE_SCHEMA = @schema_name
    AND TABLE_NAME = 'namespaces'
    AND COLUMN_NAME = 'dedup_policy_json'
);

SET @add_dedup_policy := IF(
  @has_dedup_policy = 0,
  'ALTER TABLE namespaces ADD COLUMN dedup_policy_json JSON NOT NULL DEFAULT (JSON_OBJECT(''enabled'', true, ''window_seconds'', 600, ''reset_on_resolved'', true)) AFTER key_templates_json',
  'SELECT 1'
);
PREPARE stmt FROM @add_dedup_policy;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

INSERT INTO schema_migrations (version)
VALUES ('014_namespace_dedup_policy')
ON DUPLICATE KEY UPDATE applied_at = applied_at;
