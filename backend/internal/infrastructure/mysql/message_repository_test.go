package mysql_test

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/yl1664907302/alertflow/backend/internal/domain/message"
	mysqlrepo "github.com/yl1664907302/alertflow/backend/internal/infrastructure/mysql"
)

func TestMessageRepositoryListRecentOrdersByTriggeredAt(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()
	repo := mysqlrepo.NewMessageRepository(db)

	receivedAt := time.Date(2026, 5, 19, 10, 0, 0, 0, time.UTC)
	triggeredAt := time.Date(2026, 5, 19, 9, 0, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"id", "namespace_name", "provider", "parse_status", "error_message", "event_build_rule_id", "event_build_rule_name", "dedup_key", "group_key", "storm_key", "dedup_status", "duplicate_count", "event_json", "raw_payload_json", "received_at", "triggered_at", "ended_at"}).
		AddRow(1, "ops", "generic", message.ParseSuccess, "", "default", "默认生成规则", "ops|HighCPU|10.0.1.2", "ops|HighCPU|warning", "ops|HighCPU", message.DedupFirst, 1, `{"alert_name":"HighCPU","status":"firing","severity":"warning"}`, `{}`, receivedAt, triggeredAt, nil)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, namespace_name, provider, parse_status, error_message, event_build_rule_id, event_build_rule_name, dedup_key, group_key, storm_key, dedup_status, duplicate_count, event_json, raw_payload_json, received_at, triggered_at, ended_at
		FROM namespace_messages
		WHERE namespace_name = ? AND triggered_at IS NOT NULL
		ORDER BY triggered_at IS NULL ASC, triggered_at DESC, id DESC
		LIMIT ?`)).
		WithArgs("ops", 5).
		WillReturnRows(rows)

	items, err := repo.ListRecent(context.Background(), "ops", 5, message.TimeFieldTriggered)
	if err != nil {
		t.Fatalf("ListRecent() error = %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if !items[0].TriggeredAt.Equal(triggeredAt) {
		t.Fatalf("TriggeredAt = %v, want %v", items[0].TriggeredAt, triggeredAt)
	}
	if items[0].EventBuildRuleID != "default" || items[0].EventBuildRuleName != "默认生成规则" {
		t.Fatalf("EventBuildRule = %q/%q", items[0].EventBuildRuleID, items[0].EventBuildRuleName)
	}
	if items[0].DedupStatus != message.DedupFirst || items[0].DuplicateCount != 1 {
		t.Fatalf("DedupStatus = %q/%d", items[0].DedupStatus, items[0].DuplicateCount)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestMessageRepositoryListRecentOrdersByEndedAt(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()
	repo := mysqlrepo.NewMessageRepository(db)

	receivedAt := time.Date(2026, 5, 19, 10, 0, 0, 0, time.UTC)
	endedAt := time.Date(2026, 5, 19, 9, 30, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"id", "namespace_name", "provider", "parse_status", "error_message", "event_build_rule_id", "event_build_rule_name", "dedup_key", "group_key", "storm_key", "dedup_status", "duplicate_count", "event_json", "raw_payload_json", "received_at", "triggered_at", "ended_at"}).
		AddRow(1, "ops", "generic", message.ParseSuccess, "", "default", "默认生成规则", "ops|Recovered|10.0.1.2", "ops|Recovered|warning", "ops|Recovered", message.DedupResolved, 1, `{"alert_name":"Recovered","status":"resolved","severity":"warning"}`, `{}`, receivedAt, nil, endedAt)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, namespace_name, provider, parse_status, error_message, event_build_rule_id, event_build_rule_name, dedup_key, group_key, storm_key, dedup_status, duplicate_count, event_json, raw_payload_json, received_at, triggered_at, ended_at
		FROM namespace_messages
		WHERE namespace_name = ? AND ended_at IS NOT NULL
		ORDER BY ended_at IS NULL ASC, ended_at DESC, id DESC
		LIMIT ?`)).
		WithArgs("ops", 5).
		WillReturnRows(rows)

	items, err := repo.ListRecent(context.Background(), "ops", 5, message.TimeFieldEnded)
	if err != nil {
		t.Fatalf("ListRecent() error = %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if !items[0].EndedAt.Equal(endedAt) {
		t.Fatalf("EndedAt = %v, want %v", items[0].EndedAt, endedAt)
	}
	if items[0].EventBuildRuleID != "default" || items[0].EventBuildRuleName != "默认生成规则" {
		t.Fatalf("EventBuildRule = %q/%q", items[0].EventBuildRuleID, items[0].EventBuildRuleName)
	}
	if items[0].DedupStatus != message.DedupResolved || items[0].DuplicateCount != 1 {
		t.Fatalf("DedupStatus = %q/%d", items[0].DedupStatus, items[0].DuplicateCount)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestMessageRepositorySaveStoresEventBuildRuleTrace(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()
	repo := mysqlrepo.NewMessageRepository(db)

	receivedAt := time.Date(2026, 5, 19, 10, 0, 0, 0, time.UTC)
	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO namespace_messages
		(namespace_name, provider, parse_status, error_message, event_build_rule_id, event_build_rule_name, dedup_key, group_key, storm_key, dedup_status, duplicate_count, event_json, raw_payload_json, received_at, triggered_at, ended_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)).
		WithArgs("ops", "generic", message.ParseFailed, "missing required fields: severity", "default", "默认生成规则", "", "", "", "", 0, nil, []byte(`{"rule_name":"HighCPU"}`), receivedAt, nil, nil).
		WillReturnResult(sqlmock.NewResult(9, 1))

	saved, err := repo.Save(context.Background(), message.Message{
		Namespace:          "ops",
		Provider:           "generic",
		ParseStatus:        message.ParseFailed,
		ErrorMessage:       "missing required fields: severity",
		EventBuildRuleID:   "default",
		EventBuildRuleName: "默认生成规则",
		Raw:                map[string]any{"rule_name": "HighCPU"},
		ReceivedAt:         receivedAt,
	})
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if saved.ID != 9 {
		t.Fatalf("saved ID = %d, want 9", saved.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestMessageRepositoryListRecentByDedupKey(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()
	repo := mysqlrepo.NewMessageRepository(db)

	since := time.Date(2026, 5, 21, 12, 0, 0, 0, time.UTC)
	receivedAt := since.Add(time.Minute)
	rows := sqlmock.NewRows([]string{"id", "namespace_name", "provider", "parse_status", "error_message", "event_build_rule_id", "event_build_rule_name", "dedup_key", "group_key", "storm_key", "dedup_status", "duplicate_count", "event_json", "raw_payload_json", "received_at", "triggered_at", "ended_at"}).
		AddRow(8, "ops", "generic", message.ParseSuccess, "", "default", "默认生成规则", "ops|HighCPU|10.0.1.2", "ops|HighCPU|critical", "ops|HighCPU", message.DedupDuplicate, 2, `{"alert_name":"HighCPU","status":"firing","severity":"critical"}`, `{}`, receivedAt, nil, nil)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, namespace_name, provider, parse_status, error_message, event_build_rule_id, event_build_rule_name, dedup_key, group_key, storm_key, dedup_status, duplicate_count, event_json, raw_payload_json, received_at, triggered_at, ended_at
		FROM namespace_messages
		WHERE namespace_name = ? AND dedup_key = ? AND received_at >= ?
		ORDER BY received_at DESC, id DESC
		LIMIT ?`)).
		WithArgs("ops", "ops|HighCPU|10.0.1.2", since, 100).
		WillReturnRows(rows)

	items, err := repo.ListRecentByDedupKey(context.Background(), "ops", "ops|HighCPU|10.0.1.2", since, 100)
	if err != nil {
		t.Fatalf("ListRecentByDedupKey() error = %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if items[0].DedupStatus != message.DedupDuplicate || items[0].DuplicateCount != 2 {
		t.Fatalf("event mark = %q/%d", items[0].DedupStatus, items[0].DuplicateCount)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestMessageRepositoryStatsSinceCountsFailedMessages(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()
	repo := mysqlrepo.NewMessageRepository(db)

	since := time.Date(2026, 5, 21, 0, 0, 0, 0, time.Local)
	rows := sqlmock.NewRows([]string{"received", "failed"}).AddRow(8, 2)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT COUNT(*), COALESCE(SUM(CASE WHEN parse_status = ? THEN 1 ELSE 0 END), 0)
		FROM namespace_messages
		WHERE namespace_name = ? AND received_at >= ?`)).
		WithArgs(message.ParseFailed, "ops", since).
		WillReturnRows(rows)

	stats, err := repo.StatsSince(context.Background(), "ops", since)
	if err != nil {
		t.Fatalf("StatsSince() error = %v", err)
	}
	if stats.Received != 8 {
		t.Fatalf("received = %d, want 8", stats.Received)
	}
	if stats.Failed != 2 {
		t.Fatalf("failed = %d, want 2", stats.Failed)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestMessageRepositoryListsNamespaceSummaryFromAllMessages(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()
	repo := mysqlrepo.NewMessageRepository(db)

	lastReceived := time.Date(2026, 5, 22, 7, 21, 40, 150000000, time.UTC)
	rows := sqlmock.NewRows([]string{"namespace_name", "total_count", "success_count", "failed_count", "firing_count", "resolved_count", "last_received_at"}).
		AddRow("test01", 997, 779, 218, 775, 4, lastReceived)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT namespace_name,
			COUNT(*) AS total_count,
			COALESCE(SUM(CASE WHEN parse_status = ? THEN 1 ELSE 0 END), 0) AS success_count,
			COALESCE(SUM(CASE WHEN parse_status = ? THEN 1 ELSE 0 END), 0) AS failed_count,
			COALESCE(SUM(CASE WHEN JSON_UNQUOTE(JSON_EXTRACT(event_json, '$.status')) = 'firing' THEN 1 ELSE 0 END), 0) AS firing_count,
			COALESCE(SUM(CASE WHEN JSON_UNQUOTE(JSON_EXTRACT(event_json, '$.status')) = 'resolved' THEN 1 ELSE 0 END), 0) AS resolved_count,
			MAX(received_at) AS last_received_at
		FROM namespace_messages
		GROUP BY namespace_name
		ORDER BY total_count DESC, namespace_name ASC`)).
		WithArgs(message.ParseSuccess, message.ParseFailed).
		WillReturnRows(rows)

	summaries, err := repo.ListNamespaceSummary(context.Background(), "")
	if err != nil {
		t.Fatalf("ListNamespaceSummary() error = %v", err)
	}
	if len(summaries) != 1 {
		t.Fatalf("summaries = %d, want 1", len(summaries))
	}
	if summaries[0].Namespace != "test01" || summaries[0].Total != 997 || summaries[0].Success != 779 || summaries[0].Failed != 218 || summaries[0].Firing != 775 || summaries[0].Resolved != 4 {
		t.Fatalf("summary = %+v", summaries[0])
	}
	if !summaries[0].LastReceivedAt.Equal(lastReceived) {
		t.Fatalf("LastReceivedAt = %v, want %v", summaries[0].LastReceivedAt, lastReceived)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestMessageRepositoryListsNamespaceSummaryForOneNamespace(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()
	repo := mysqlrepo.NewMessageRepository(db)

	lastReceived := time.Date(2026, 5, 22, 8, 30, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"namespace_name", "total_count", "success_count", "failed_count", "firing_count", "resolved_count", "last_received_at"}).
		AddRow("test01", 12, 10, 2, 8, 2, lastReceived)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT namespace_name,
			COUNT(*) AS total_count,
			COALESCE(SUM(CASE WHEN parse_status = ? THEN 1 ELSE 0 END), 0) AS success_count,
			COALESCE(SUM(CASE WHEN parse_status = ? THEN 1 ELSE 0 END), 0) AS failed_count,
			COALESCE(SUM(CASE WHEN JSON_UNQUOTE(JSON_EXTRACT(event_json, '$.status')) = 'firing' THEN 1 ELSE 0 END), 0) AS firing_count,
			COALESCE(SUM(CASE WHEN JSON_UNQUOTE(JSON_EXTRACT(event_json, '$.status')) = 'resolved' THEN 1 ELSE 0 END), 0) AS resolved_count,
			MAX(received_at) AS last_received_at
		FROM namespace_messages
		WHERE namespace_name = ?
		GROUP BY namespace_name
		ORDER BY total_count DESC, namespace_name ASC`)).
		WithArgs(message.ParseSuccess, message.ParseFailed, "test01").
		WillReturnRows(rows)

	summaries, err := repo.ListNamespaceSummary(context.Background(), " test01 ")
	if err != nil {
		t.Fatalf("ListNamespaceSummary(test01) error = %v", err)
	}
	if len(summaries) != 1 || summaries[0].Namespace != "test01" || summaries[0].Total != 12 || summaries[0].Failed != 2 {
		t.Fatalf("summary = %+v", summaries)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
