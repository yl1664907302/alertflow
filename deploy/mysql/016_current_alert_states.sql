CREATE TABLE IF NOT EXISTS current_alert_states (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  namespace_name VARCHAR(128) NOT NULL,
  dedup_key VARCHAR(512) NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'active',
  acknowledged TINYINT(1) NOT NULL DEFAULT 0,
  acknowledged_by_user_id BIGINT UNSIGNED NULL,
  acknowledged_by_name VARCHAR(128) NOT NULL DEFAULT '',
  acknowledged_at DATETIME(3) NULL,
  last_event_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY uk_current_alert_states_namespace_dedup (namespace_name, dedup_key),
  KEY idx_current_alert_states_ack (namespace_name, acknowledged, updated_at),
  KEY idx_current_alert_states_status (namespace_name, status, updated_at),
  KEY idx_current_alert_states_user (acknowledged_by_user_id),
  CONSTRAINT fk_current_alert_states_user FOREIGN KEY (acknowledged_by_user_id) REFERENCES users (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS alert_state_actions (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  namespace_name VARCHAR(128) NOT NULL,
  dedup_key VARCHAR(512) NOT NULL,
  action VARCHAR(32) NOT NULL,
  actor_user_id BIGINT UNSIGNED NULL,
  actor_name VARCHAR(128) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  KEY idx_alert_state_actions_target (namespace_name, dedup_key, created_at),
  KEY idx_alert_state_actions_actor (actor_user_id, created_at),
  CONSTRAINT fk_alert_state_actions_actor FOREIGN KEY (actor_user_id) REFERENCES users (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

INSERT INTO schema_migrations (version)
VALUES ('016_current_alert_states')
ON DUPLICATE KEY UPDATE applied_at = applied_at;
