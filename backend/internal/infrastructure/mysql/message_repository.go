package mysql

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/yl1664907302/alertflow/backend/internal/domain/alert"
	"github.com/yl1664907302/alertflow/backend/internal/domain/message"
)

type MessageRepository struct {
	db *sql.DB
}

func NewMessageRepository(db *sql.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

func (r *MessageRepository) Save(ctx context.Context, item message.Message) (message.Message, error) {
	if item.TriggeredAt.IsZero() && item.Event != nil && item.Event.StartsAt != nil {
		item.TriggeredAt = *item.Event.StartsAt
	}
	if item.EndedAt.IsZero() && item.Event != nil && item.Event.EndsAt != nil {
		item.EndedAt = *item.Event.EndsAt
	}
	rawJSON, err := json.Marshal(item.Raw)
	if err != nil {
		return message.Message{}, fmt.Errorf("marshal raw payload: %w", err)
	}
	var eventJSON any
	if item.Event != nil {
		data, err := json.Marshal(item.Event)
		if err != nil {
			return message.Message{}, fmt.Errorf("marshal mapped event: %w", err)
		}
		eventJSON = data
	}
	var triggeredAt any
	if !item.TriggeredAt.IsZero() {
		triggeredAt = item.TriggeredAt
	}
	var endedAt any
	if !item.EndedAt.IsZero() {
		endedAt = item.EndedAt
	}
	result, err := r.db.ExecContext(ctx, `INSERT INTO namespace_messages
		(namespace_name, provider, parse_status, error_message, event_build_rule_id, event_build_rule_name, dedup_key, group_key, storm_key, dedup_status, duplicate_count, event_json, raw_payload_json, received_at, triggered_at, ended_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.Namespace,
		item.Provider,
		item.ParseStatus,
		item.ErrorMessage,
		item.EventBuildRuleID,
		item.EventBuildRuleName,
		item.DedupKey,
		item.GroupKey,
		item.StormKey,
		item.DedupStatus,
		item.DuplicateCount,
		eventJSON,
		rawJSON,
		item.ReceivedAt,
		triggeredAt,
		endedAt,
	)
	if err != nil {
		return message.Message{}, fmt.Errorf("save namespace message: %w", err)
	}
	id, err := result.LastInsertId()
	if err == nil {
		item.ID = id
	}
	return item, nil
}

func (r *MessageRepository) ListRecent(ctx context.Context, namespaceName string, limit int, timeFields ...string) ([]message.Message, error) {
	orderBy := "received_at DESC, id DESC"
	whereClause := "namespace_name = ?"
	if len(timeFields) > 0 && message.NormalizeTimeField(timeFields[0]) == message.TimeFieldTriggered {
		whereClause = "namespace_name = ? AND triggered_at IS NOT NULL"
		orderBy = "triggered_at IS NULL ASC, triggered_at DESC, id DESC"
	} else if len(timeFields) > 0 && message.NormalizeTimeField(timeFields[0]) == message.TimeFieldEnded {
		whereClause = "namespace_name = ? AND ended_at IS NOT NULL"
		orderBy = "ended_at IS NULL ASC, ended_at DESC, id DESC"
	}
	query := fmt.Sprintf(`SELECT id, namespace_name, provider, parse_status, error_message, event_build_rule_id, event_build_rule_name, dedup_key, group_key, storm_key, dedup_status, duplicate_count, event_json, raw_payload_json, received_at, triggered_at, ended_at
		FROM namespace_messages
		WHERE %s
		ORDER BY %s
		LIMIT ?`, whereClause, orderBy)
	rows, err := r.db.QueryContext(ctx, query, namespaceName, limit)
	if err != nil {
		return nil, fmt.Errorf("list namespace messages: %w", err)
	}
	defer rows.Close()

	items := []message.Message{}
	for rows.Next() {
		item, err := scanMessage(rows)
		if err != nil {
			return nil, fmt.Errorf("scan namespace message: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate namespace messages: %w", err)
	}
	return items, nil
}

func (r *MessageRepository) ListRecentByDedupKey(ctx context.Context, namespaceName string, dedupKey string, since time.Time, limit int) ([]message.Message, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := r.db.QueryContext(ctx, `SELECT id, namespace_name, provider, parse_status, error_message, event_build_rule_id, event_build_rule_name, dedup_key, group_key, storm_key, dedup_status, duplicate_count, event_json, raw_payload_json, received_at, triggered_at, ended_at
		FROM namespace_messages
		WHERE namespace_name = ? AND dedup_key = ? AND received_at >= ?
		ORDER BY received_at DESC, id DESC
		LIMIT ?`, namespaceName, dedupKey, since, limit)
	if err != nil {
		return nil, fmt.Errorf("list namespace messages by dedup key: %w", err)
	}
	defer rows.Close()

	items := []message.Message{}
	for rows.Next() {
		item, err := scanMessage(rows)
		if err != nil {
			return nil, fmt.Errorf("scan namespace message by dedup key: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate namespace messages by dedup key: %w", err)
	}
	return items, nil
}

type messageScanner interface {
	Scan(dest ...any) error
}

func scanMessage(scanner messageScanner) (message.Message, error) {
	var item message.Message
	var eventJSON sql.NullString
	var rawJSON []byte
	var triggeredAt sql.NullTime
	var endedAt sql.NullTime
	if err := scanner.Scan(
		&item.ID,
		&item.Namespace,
		&item.Provider,
		&item.ParseStatus,
		&item.ErrorMessage,
		&item.EventBuildRuleID,
		&item.EventBuildRuleName,
		&item.DedupKey,
		&item.GroupKey,
		&item.StormKey,
		&item.DedupStatus,
		&item.DuplicateCount,
		&eventJSON,
		&rawJSON,
		&item.ReceivedAt,
		&triggeredAt,
		&endedAt,
	); err != nil {
		return message.Message{}, err
	}
	if triggeredAt.Valid {
		item.TriggeredAt = triggeredAt.Time
	}
	if endedAt.Valid {
		item.EndedAt = endedAt.Time
	}
	if eventJSON.Valid && eventJSON.String != "" {
		var event alert.Event
		if err := json.Unmarshal([]byte(eventJSON.String), &event); err != nil {
			return message.Message{}, fmt.Errorf("unmarshal mapped event: %w", err)
		}
		item.Event = &event
	}
	if len(rawJSON) > 0 {
		if err := json.Unmarshal(rawJSON, &item.Raw); err != nil {
			return message.Message{}, fmt.Errorf("unmarshal raw payload: %w", err)
		}
	}
	if item.Raw == nil {
		item.Raw = map[string]any{}
	}
	return item, nil
}

func (r *MessageRepository) StatsSince(ctx context.Context, namespaceName string, since time.Time) (message.Stats, error) {
	row := r.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(CASE WHEN parse_status = ? THEN 1 ELSE 0 END), 0)
		FROM namespace_messages
		WHERE namespace_name = ? AND received_at >= ?`, message.ParseFailed, namespaceName, since)
	var received int64
	var failed int64
	if err := row.Scan(&received, &failed); err != nil {
		return message.Stats{}, fmt.Errorf("count namespace messages: %w", err)
	}
	return message.Stats{Received: int(received), Failed: int(failed)}, nil
}

func (r *MessageRepository) ListNamespaceSummary(ctx context.Context, namespaceName string) ([]message.NamespaceSummary, error) {
	namespaceName = strings.TrimSpace(namespaceName)
	query := `SELECT namespace_name,
			COUNT(*) AS total_count,
			COALESCE(SUM(CASE WHEN parse_status = ? THEN 1 ELSE 0 END), 0) AS success_count,
			COALESCE(SUM(CASE WHEN parse_status = ? THEN 1 ELSE 0 END), 0) AS failed_count,
			COALESCE(SUM(CASE WHEN JSON_UNQUOTE(JSON_EXTRACT(event_json, '$.status')) = 'firing' THEN 1 ELSE 0 END), 0) AS firing_count,
			COALESCE(SUM(CASE WHEN JSON_UNQUOTE(JSON_EXTRACT(event_json, '$.status')) = 'resolved' THEN 1 ELSE 0 END), 0) AS resolved_count,
			MAX(received_at) AS last_received_at
		FROM namespace_messages
	`
	args := []any{message.ParseSuccess, message.ParseFailed}
	if namespaceName != "" {
		query += "\tWHERE namespace_name = ?\n"
		args = append(args, namespaceName)
	}
	query += "\tGROUP BY namespace_name\n\tORDER BY total_count DESC, namespace_name ASC"
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list namespace message summary: %w", err)
	}
	defer rows.Close()

	items := []message.NamespaceSummary{}
	for rows.Next() {
		var item message.NamespaceSummary
		if err := rows.Scan(
			&item.Namespace,
			&item.Total,
			&item.Success,
			&item.Failed,
			&item.Firing,
			&item.Resolved,
			&item.LastReceivedAt,
		); err != nil {
			return nil, fmt.Errorf("scan namespace message summary: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate namespace message summary: %w", err)
	}
	return items, nil
}
