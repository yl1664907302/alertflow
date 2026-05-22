package mysql_test

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/yl1664907302/alertflow/backend/internal/domain/alertstate"
	mysqlrepo "github.com/yl1664907302/alertflow/backend/internal/infrastructure/mysql"
)

func TestAlertStateRepositoryAcknowledgesByDedupKey(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()
	repo := mysqlrepo.NewAlertStateRepository(db)

	at := time.Date(2026, 5, 22, 10, 0, 0, 0, time.UTC)
	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO current_alert_states
		(namespace_name, dedup_key, status, acknowledged, acknowledged_by_user_id, acknowledged_by_name, acknowledged_at, last_event_at, created_at, updated_at)
		VALUES (?, ?, ?, 1, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			acknowledged = 1,
			acknowledged_by_user_id = VALUES(acknowledged_by_user_id),
			acknowledged_by_name = VALUES(acknowledged_by_name),
			acknowledged_at = VALUES(acknowledged_at),
			updated_at = VALUES(updated_at)`)).
		WithArgs("ops", "ops|HighCPU|10.0.1.2", alertstate.StatusActive, int64(7), "李四", at, at, at, at).
		WillReturnResult(sqlmock.NewResult(1, 1))
	rows := sqlmock.NewRows([]string{"id", "namespace_name", "dedup_key", "status", "acknowledged", "acknowledged_by_user_id", "acknowledged_by_name", "acknowledged_at", "last_event_at", "created_at", "updated_at"}).
		AddRow(3, "ops", "ops|HighCPU|10.0.1.2", alertstate.StatusActive, true, int64(7), "李四", at, at, at, at)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, namespace_name, dedup_key, status, acknowledged, acknowledged_by_user_id, acknowledged_by_name, acknowledged_at, last_event_at, created_at, updated_at
		FROM current_alert_states
		WHERE namespace_name = ? AND dedup_key = ?
		LIMIT 1`)).
		WithArgs("ops", "ops|HighCPU|10.0.1.2").
		WillReturnRows(rows)

	item, err := repo.Acknowledge(context.Background(), "ops", "ops|HighCPU|10.0.1.2", alertstate.Actor{
		UserID:      7,
		Username:    "lisi",
		DisplayName: "李四",
	}, at)
	if err != nil {
		t.Fatalf("Acknowledge() error = %v", err)
	}
	if !item.Acknowledged || item.AcknowledgedByUserID != 7 || item.AcknowledgedByName != "李四" || item.AcknowledgedAt == nil {
		t.Fatalf("state = %+v", item)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestAlertStateRepositoryListsByDedupKeys(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()
	repo := mysqlrepo.NewAlertStateRepository(db)

	at := time.Date(2026, 5, 22, 10, 0, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"id", "namespace_name", "dedup_key", "status", "acknowledged", "acknowledged_by_user_id", "acknowledged_by_name", "acknowledged_at", "last_event_at", "created_at", "updated_at"}).
		AddRow(3, "ops", "ops|HighCPU|10.0.1.2", alertstate.StatusActive, true, int64(7), "李四", at, at, at, at)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, namespace_name, dedup_key, status, acknowledged, acknowledged_by_user_id, acknowledged_by_name, acknowledged_at, last_event_at, created_at, updated_at
		FROM current_alert_states
		WHERE namespace_name = ? AND dedup_key IN (?,?)`)).
		WithArgs("ops", "ops|HighCPU|10.0.1.2", "ops|DiskFull|10.0.1.3").
		WillReturnRows(rows)

	items, err := repo.ListByDedupKeys(context.Background(), "ops", []string{"ops|HighCPU|10.0.1.2", "ops|HighCPU|10.0.1.2", "ops|DiskFull|10.0.1.3"})
	if err != nil {
		t.Fatalf("ListByDedupKeys() error = %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if !items["ops|HighCPU|10.0.1.2"].Acknowledged {
		t.Fatalf("items = %+v", items)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
