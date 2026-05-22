package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"

	"github.com/yl1664907302/alertflow/backend/internal/application/alerting"
	identityapp "github.com/yl1664907302/alertflow/backend/internal/application/identity"
	"github.com/yl1664907302/alertflow/backend/internal/config"
	"github.com/yl1664907302/alertflow/backend/internal/domain/message"
	"github.com/yl1664907302/alertflow/backend/internal/infrastructure/loki"
	"github.com/yl1664907302/alertflow/backend/internal/infrastructure/memory"
	mysqlrepo "github.com/yl1664907302/alertflow/backend/internal/infrastructure/mysql"
	"github.com/yl1664907302/alertflow/backend/internal/interfaces/httpapi"
)

func main() {
	configPath := flag.String("config", "", "path to AlertFlow JSON config file")
	flag.Parse()
	if *configPath == "" {
		slog.Error("missing config file", "usage", "alertflow -config /path/to/alertflow.json")
		os.Exit(1)
	}

	cfg, err := config.LoadFile(*configPath)
	if err != nil {
		slog.Error("load config", "err", err)
		os.Exit(1)
	}
	slog.Info("loaded config file", "path", *configPath)

	var namespaceRepo alerting.NamespaceRepository = memory.NewNamespaceRepository()
	var messageRepo alerting.MessageRepository = memory.NewMessageRepository()
	var alertStateRepo alerting.AlertStateRepository = memory.NewAlertStateRepository()
	var identityRepo identityapp.Repository = memory.NewIdentityRepository()
	var standardFieldRepo alerting.StandardFieldRepository
	var messageSink alerting.MessageSink
	var eventReader alerting.EventReader
	if cfg.Database.MySQLDSN != "" {
		db, err := mysqlrepo.OpenDatabase(context.Background(), cfg.Database)
		if err != nil {
			slog.Error("connect database", "err", err)
			os.Exit(1)
		}
		defer db.Close()
		namespaceRepo = mysqlrepo.NewNamespaceRepository(db)
		messageRepo = mysqlrepo.NewMessageRepository(db)
		alertStateRepo = mysqlrepo.NewAlertStateRepository(db)
		identityRepo = mysqlrepo.NewIdentityRepository(db)
		standardFieldRepo = mysqlrepo.NewStandardFieldRepository(db)
	}
	if cfg.Loki.Enabled {
		lokiClient := loki.NewClient(cfg.Loki)
		messageSink = warningMessageSink{sink: lokiClient}
		eventReader = lokiClient
	}
	alertingService := alerting.NewService(
		namespaceRepo,
		alerting.WithMessageRepository(messageRepo),
		alerting.WithMessageSink(messageSink),
		alerting.WithEventReader(eventReader),
		alerting.WithAlertStateRepository(alertStateRepo),
		alerting.WithStandardFieldRepository(standardFieldRepo),
	)
	identityService := identityapp.NewService(identityRepo)
	if err := identityService.EnsureDefaultAdmin(context.Background()); err != nil {
		slog.Error("initialize identity service", "err", err)
		os.Exit(1)
	}
	server := httpapi.NewServer(alertingService, httpapi.WithIdentityService(identityService))
	slog.Info(
		"starting alertflow api",
		"addr", cfg.Addr,
		"redis", cfg.Redis.SafeURL(),
		"database_driver", cfg.Database.Driver,
		"database_dsn", cfg.Database.SafeMySQLDSN(),
		"loki_enabled", cfg.Loki.Enabled,
		"loki_base_url", cfg.Loki.BaseURL,
		"loki_push_path", cfg.Loki.PushPath,
	)
	if err := http.ListenAndServe(cfg.Addr, server); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

type warningMessageSink struct {
	sink alerting.MessageSink
}

func (s warningMessageSink) WriteMessage(ctx context.Context, item message.Message) error {
	if err := s.sink.WriteMessage(ctx, item); err != nil {
		slog.Warn(
			"write message sink",
			"err", err,
			"namespace", item.Namespace,
			"provider", item.Provider,
			"parse_status", item.ParseStatus,
		)
	}
	return nil
}
