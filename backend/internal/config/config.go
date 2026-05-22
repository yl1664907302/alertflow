package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
)

const (
	defaultAddr      = ":8080"
	defaultRedisAddr = "localhost:6379"
	defaultRedisDB   = 99

	defaultDatabaseDriver                  = "mysql"
	defaultDatabaseMaxIdleConns            = 5
	defaultDatabaseMaxOpenConns            = 10
	defaultDatabaseConnMaxIdleTimeSec      = 600
	defaultDatabaseConnMaxLifetimeSec      = 1800
	defaultDatabasePingTimeoutSec          = 5
	defaultDatabaseStartupMaxRetries       = 10
	defaultDatabaseStartupRetryIntervalSec = 2

	defaultLokiPushPath       = "/loki/api/v1/push"
	defaultLokiQueryRangePath = "/loki/api/v1/query_range"
	defaultLokiLabelsPath     = "/loki/api/v1/labels"
)

type Config struct {
	Addr     string         `json:"addr"`
	Redis    RedisConfig    `json:"redis"`
	Loki     LokiConfig     `json:"loki"`
	Database DatabaseConfig `json:"database"`
}

type RedisConfig struct {
	Addr     string `json:"addr"`
	Password string `json:"password"`
	DB       int    `json:"db"`
}

type LokiConfig struct {
	Enabled        bool   `json:"enabled"`
	BaseURL        string `json:"base_url"`
	PushPath       string `json:"push_path"`
	QueryRangePath string `json:"query_range_path"`
}

type DatabaseConfig struct {
	Driver                  string `json:"driver"`
	MySQLDSN                string `json:"mysql_dsn"`
	MaxIdleConns            int    `json:"max_idle_conns"`
	MaxOpenConns            int    `json:"max_open_conns"`
	ConnMaxIdleTimeSec      int    `json:"conn_max_idle_time_sec"`
	ConnMaxLifetimeSec      int    `json:"conn_max_lifetime_sec"`
	PingTimeoutSec          int    `json:"ping_timeout_sec"`
	StartupMaxRetries       int    `json:"startup_max_retries"`
	StartupRetryIntervalSec int    `json:"startup_retry_interval_sec"`
}

func Default() Config {
	return Config{
		Addr: defaultAddr,
		Redis: RedisConfig{
			Addr: defaultRedisAddr,
			DB:   defaultRedisDB,
		},
		Loki: LokiConfig{
			PushPath:       defaultLokiPushPath,
			QueryRangePath: defaultLokiQueryRangePath,
		},
		Database: DatabaseConfig{
			Driver:                  defaultDatabaseDriver,
			MaxIdleConns:            defaultDatabaseMaxIdleConns,
			MaxOpenConns:            defaultDatabaseMaxOpenConns,
			ConnMaxIdleTimeSec:      defaultDatabaseConnMaxIdleTimeSec,
			ConnMaxLifetimeSec:      defaultDatabaseConnMaxLifetimeSec,
			PingTimeoutSec:          defaultDatabasePingTimeoutSec,
			StartupMaxRetries:       defaultDatabaseStartupMaxRetries,
			StartupRetryIntervalSec: defaultDatabaseStartupRetryIntervalSec,
		},
	}
}

func LoadFile(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open config file %s: %w", path, err)
	}
	defer file.Close()

	cfg := Default()
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config file %s: %w", path, err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.Redis.DB < 0 {
		return fmt.Errorf("redis db must be greater than or equal to 0")
	}
	if err := c.Loki.Validate(); err != nil {
		return err
	}
	if c.Database.MaxIdleConns < 0 {
		return fmt.Errorf("database max_idle_conns must be greater than or equal to 0")
	}
	if c.Database.MaxOpenConns < 0 {
		return fmt.Errorf("database max_open_conns must be greater than or equal to 0")
	}
	if c.Database.ConnMaxIdleTimeSec < 0 {
		return fmt.Errorf("database conn_max_idle_time_sec must be greater than or equal to 0")
	}
	if c.Database.ConnMaxLifetimeSec < 0 {
		return fmt.Errorf("database conn_max_lifetime_sec must be greater than or equal to 0")
	}
	if c.Database.PingTimeoutSec < 0 {
		return fmt.Errorf("database ping_timeout_sec must be greater than or equal to 0")
	}
	if c.Database.StartupMaxRetries < 0 {
		return fmt.Errorf("database startup_max_retries must be greater than or equal to 0")
	}
	if c.Database.StartupRetryIntervalSec < 0 {
		return fmt.Errorf("database startup_retry_interval_sec must be greater than or equal to 0")
	}
	return nil
}

func (c LokiConfig) Validate() error {
	if !c.Enabled {
		return nil
	}
	if strings.TrimSpace(c.BaseURL) == "" {
		return fmt.Errorf("loki base_url is required when loki is enabled")
	}
	parsed, err := url.Parse(c.BaseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("loki base_url must be an absolute URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("loki base_url scheme must be http or https")
	}
	if !strings.HasPrefix(c.PushPath, "/") {
		return fmt.Errorf("loki push_path must start with /")
	}
	if !strings.HasPrefix(c.QueryRangePath, "/") {
		return fmt.Errorf("loki query_range_path must start with /")
	}
	return nil
}

func (c LokiConfig) PushURL() string {
	return joinURLPath(c.BaseURL, c.PushPath)
}

func (c LokiConfig) QueryRangeURL() string {
	return joinURLPath(c.BaseURL, c.QueryRangePath)
}

func (c LokiConfig) LabelsURL() string {
	return joinURLPath(c.BaseURL, defaultLokiLabelsPath)
}

func (c LokiConfig) LabelValuesURL(label string) string {
	return joinURLPath(c.BaseURL, "/loki/api/v1/label/"+url.PathEscape(label)+"/values")
}

func (c RedisConfig) URL() string {
	return c.urlWithPassword(c.Password)
}

func (c RedisConfig) SafeURL() string {
	password := ""
	if c.Password != "" {
		password = "xxxxx"
	}
	return c.urlWithPassword(password)
}

func (c RedisConfig) urlWithPassword(password string) string {
	redisURL := url.URL{
		Scheme: "redis",
		Host:   c.Addr,
		Path:   fmt.Sprintf("/%d", c.DB),
	}
	if password != "" {
		redisURL.User = url.UserPassword("", password)
	}
	return redisURL.String()
}

func (c DatabaseConfig) SafeMySQLDSN() string {
	if c.MySQLDSN == "" {
		return ""
	}
	at := strings.Index(c.MySQLDSN, "@")
	if at < 0 {
		return "xxxxx"
	}
	return "xxxxx" + c.MySQLDSN[at:]
}

func joinURLPath(baseURL string, apiPath string) string {
	base := strings.TrimRight(baseURL, "/")
	path := "/" + strings.TrimLeft(apiPath, "/")
	if base == "" {
		return path
	}
	return base + path
}
