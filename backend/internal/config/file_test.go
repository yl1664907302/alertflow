package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFileReadsJSONConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "alertflow.json")
	if err := os.WriteFile(path, []byte(`{
  "addr": ":18080",
  "redis": {
    "addr": "192.168.49.125:30133",
    "password": "secret",
    "db": 99
  },
  "loki": {
    "enabled": true,
    "base_url": "http://192.168.49.125:31006"
  },
  "database": {
    "conn_max_idle_time_sec": 601,
    "conn_max_lifetime_sec": 1801,
    "driver": "mysql",
    "max_idle_conns": 6,
    "max_open_conns": 12,
    "mysql_dsn": "root:mysql-secret@tcp(192.168.49.227:3306)/alertflow_test?charset=utf8mb4&parseTime=true&loc=UTC",
    "ping_timeout_sec": 7,
    "startup_max_retries": 11,
    "startup_retry_interval_sec": 3
  }
}`), 0o600); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}

	if cfg.Addr != ":18080" {
		t.Fatalf("Addr = %q, want :18080", cfg.Addr)
	}
	if cfg.Redis.Addr != "192.168.49.125:30133" || cfg.Redis.Password != "secret" || cfg.Redis.DB != 99 {
		t.Fatalf("Redis = %+v", cfg.Redis)
	}
	if !cfg.Loki.Enabled {
		t.Fatalf("Loki.Enabled = false, want true")
	}
	if cfg.Loki.BaseURL != "http://192.168.49.125:31006" {
		t.Fatalf("Loki.BaseURL = %q", cfg.Loki.BaseURL)
	}
	if cfg.Loki.PushPath != "/loki/api/v1/push" || cfg.Loki.QueryRangePath != "/loki/api/v1/query_range" {
		t.Fatalf("Loki paths = push %q query_range %q", cfg.Loki.PushPath, cfg.Loki.QueryRangePath)
	}
	if cfg.Database.Driver != "mysql" {
		t.Fatalf("Database.Driver = %q", cfg.Database.Driver)
	}
	if cfg.Database.MySQLDSN != "root:mysql-secret@tcp(192.168.49.227:3306)/alertflow_test?charset=utf8mb4&parseTime=true&loc=UTC" {
		t.Fatalf("Database.MySQLDSN = %q", cfg.Database.MySQLDSN)
	}
	if cfg.Database.MaxIdleConns != 6 || cfg.Database.MaxOpenConns != 12 {
		t.Fatalf("database pool = idle %d open %d, want idle 6 open 12", cfg.Database.MaxIdleConns, cfg.Database.MaxOpenConns)
	}
	if cfg.Database.ConnMaxIdleTimeSec != 601 || cfg.Database.ConnMaxLifetimeSec != 1801 {
		t.Fatalf("database lifetime = idle %d lifetime %d, want 601/1801", cfg.Database.ConnMaxIdleTimeSec, cfg.Database.ConnMaxLifetimeSec)
	}
	if cfg.Database.PingTimeoutSec != 7 || cfg.Database.StartupMaxRetries != 11 || cfg.Database.StartupRetryIntervalSec != 3 {
		t.Fatalf("database startup = ping %d retries %d interval %d, want 7/11/3", cfg.Database.PingTimeoutSec, cfg.Database.StartupMaxRetries, cfg.Database.StartupRetryIntervalSec)
	}
}

func TestLoadFileUsesDefaultsForMissingFields(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "alertflow.json")
	if err := os.WriteFile(path, []byte(`{"database":{"mysql_dsn":"root:secret@tcp(127.0.0.1:3306)/alertflow"}}`), 0o600); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}

	if cfg.Addr != ":8080" {
		t.Fatalf("Addr = %q, want :8080", cfg.Addr)
	}
	if cfg.Redis.Addr != "localhost:6379" || cfg.Redis.DB != 99 {
		t.Fatalf("Redis = %+v", cfg.Redis)
	}
	if cfg.Database.Driver != "mysql" || cfg.Database.MaxIdleConns != 5 || cfg.Database.MaxOpenConns != 10 {
		t.Fatalf("Database = %+v", cfg.Database)
	}
	if cfg.Loki.Enabled {
		t.Fatalf("Loki.Enabled = true, want false")
	}
	if cfg.Loki.PushPath != "/loki/api/v1/push" || cfg.Loki.QueryRangePath != "/loki/api/v1/query_range" {
		t.Fatalf("Loki default paths = push %q query_range %q", cfg.Loki.PushPath, cfg.Loki.QueryRangePath)
	}
}

func TestLoadFileRejectsEnabledLokiWithoutBaseURL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "alertflow.json")
	if err := os.WriteFile(path, []byte(`{"loki":{"enabled":true}}`), 0o600); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	_, err := LoadFile(path)
	if err == nil {
		t.Fatalf("LoadFile() error = nil, want loki base_url error")
	}
}
