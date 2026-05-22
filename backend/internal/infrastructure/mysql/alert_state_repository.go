package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/yl1664907302/alertflow/backend/internal/domain/alertstate"
)

type AlertStateRepository struct {
	db *sql.DB
}

func NewAlertStateRepository(db *sql.DB) *AlertStateRepository {
	return &AlertStateRepository{db: db}
}

func (r *AlertStateRepository) UpsertEvent(ctx context.Context, item alertstate.State) (alertstate.State, error) {
	now := time.Now().UTC()
	if item.Status == "" {
		item.Status = alertstate.StatusActive
	}
	if item.LastEventAt.IsZero() {
		item.LastEventAt = now
	}
	_, err := r.db.ExecContext(ctx, `INSERT INTO current_alert_states
		(namespace_name, dedup_key, status, last_event_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			status = VALUES(status),
			last_event_at = GREATEST(last_event_at, VALUES(last_event_at)),
			updated_at = VALUES(updated_at)`,
		item.Namespace,
		item.DedupKey,
		item.Status,
		item.LastEventAt,
		now,
		now,
	)
	if err != nil {
		return alertstate.State{}, fmt.Errorf("upsert current alert state: %w", err)
	}
	return r.findByDedupKey(ctx, item.Namespace, item.DedupKey)
}

func (r *AlertStateRepository) Acknowledge(ctx context.Context, namespaceName string, dedupKey string, actor alertstate.Actor, at time.Time) (alertstate.State, error) {
	actorName := alertstate.ActorName(actor)
	_, err := r.db.ExecContext(ctx, `INSERT INTO current_alert_states
		(namespace_name, dedup_key, status, acknowledged, acknowledged_by_user_id, acknowledged_by_name, acknowledged_at, last_event_at, created_at, updated_at)
		VALUES (?, ?, ?, 1, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			acknowledged = 1,
			acknowledged_by_user_id = VALUES(acknowledged_by_user_id),
			acknowledged_by_name = VALUES(acknowledged_by_name),
			acknowledged_at = VALUES(acknowledged_at),
			updated_at = VALUES(updated_at)`,
		namespaceName,
		dedupKey,
		alertstate.StatusActive,
		nullableActorID(actor.UserID),
		actorName,
		at,
		at,
		at,
		at,
	)
	if err != nil {
		return alertstate.State{}, fmt.Errorf("acknowledge current alert state: %w", err)
	}
	return r.findByDedupKey(ctx, namespaceName, dedupKey)
}

func (r *AlertStateRepository) Unacknowledge(ctx context.Context, namespaceName string, dedupKey string, _ alertstate.Actor, at time.Time) (alertstate.State, error) {
	_, err := r.db.ExecContext(ctx, `INSERT INTO current_alert_states
		(namespace_name, dedup_key, status, acknowledged, acknowledged_by_user_id, acknowledged_by_name, acknowledged_at, last_event_at, created_at, updated_at)
		VALUES (?, ?, ?, 0, NULL, '', NULL, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			acknowledged = 0,
			acknowledged_by_user_id = NULL,
			acknowledged_by_name = '',
			acknowledged_at = NULL,
			updated_at = VALUES(updated_at)`,
		namespaceName,
		dedupKey,
		alertstate.StatusActive,
		at,
		at,
		at,
	)
	if err != nil {
		return alertstate.State{}, fmt.Errorf("unacknowledge current alert state: %w", err)
	}
	return r.findByDedupKey(ctx, namespaceName, dedupKey)
}

func (r *AlertStateRepository) ListByDedupKeys(ctx context.Context, namespaceName string, dedupKeys []string) (map[string]alertstate.State, error) {
	keys := uniqueNonEmptyStrings(dedupKeys)
	if len(keys) == 0 {
		return map[string]alertstate.State{}, nil
	}
	placeholders := strings.TrimRight(strings.Repeat("?,", len(keys)), ",")
	args := make([]any, 0, len(keys)+1)
	args = append(args, namespaceName)
	for _, dedupKey := range keys {
		args = append(args, dedupKey)
	}
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`SELECT id, namespace_name, dedup_key, status, acknowledged, acknowledged_by_user_id, acknowledged_by_name, acknowledged_at, last_event_at, created_at, updated_at
		FROM current_alert_states
		WHERE namespace_name = ? AND dedup_key IN (%s)`, placeholders), args...)
	if err != nil {
		return nil, fmt.Errorf("list current alert states: %w", err)
	}
	defer rows.Close()

	items := map[string]alertstate.State{}
	for rows.Next() {
		item, err := scanAlertState(rows)
		if err != nil {
			return nil, fmt.Errorf("scan current alert state: %w", err)
		}
		items[item.DedupKey] = item
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate current alert states: %w", err)
	}
	return items, nil
}

func (r *AlertStateRepository) ListCurrent(ctx context.Context, query alertstate.Query) ([]alertstate.State, error) {
	if query.Limit <= 0 {
		query.Limit = 100
	}
	if query.Limit > 500 {
		query.Limit = 500
	}
	where := []string{"1 = 1"}
	args := []any{}
	if strings.TrimSpace(query.Namespace) != "" {
		where = append(where, "namespace_name = ?")
		args = append(args, strings.TrimSpace(query.Namespace))
	}
	if strings.TrimSpace(query.Status) != "" {
		where = append(where, "status = ?")
		args = append(args, strings.TrimSpace(query.Status))
	}
	if query.Acknowledged != nil {
		where = append(where, "acknowledged = ?")
		args = append(args, *query.Acknowledged)
	}
	args = append(args, query.Limit)
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`SELECT id, namespace_name, dedup_key, status, acknowledged, acknowledged_by_user_id, acknowledged_by_name, acknowledged_at, last_event_at, created_at, updated_at
		FROM current_alert_states
		WHERE %s
		ORDER BY last_event_at DESC, id DESC
		LIMIT ?`, strings.Join(where, " AND ")), args...)
	if err != nil {
		return nil, fmt.Errorf("list current alert states: %w", err)
	}
	defer rows.Close()

	items := []alertstate.State{}
	for rows.Next() {
		item, err := scanAlertState(rows)
		if err != nil {
			return nil, fmt.Errorf("scan current alert state: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate current alert states: %w", err)
	}
	return items, nil
}

func (r *AlertStateRepository) ListNamespaceSummary(ctx context.Context) ([]alertstate.NamespaceSummary, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT namespace_name,
			COUNT(*) AS total_count,
			SUM(CASE WHEN status = ? THEN 1 ELSE 0 END) AS active_count,
			SUM(CASE WHEN status = ? THEN 1 ELSE 0 END) AS resolved_count,
			SUM(CASE WHEN acknowledged = 1 THEN 1 ELSE 0 END) AS acknowledged_count,
			SUM(CASE WHEN acknowledged = 0 THEN 1 ELSE 0 END) AS unacknowledged_count,
			MAX(last_event_at) AS last_event_at
		FROM current_alert_states
		GROUP BY namespace_name
		ORDER BY active_count DESC, total_count DESC, namespace_name ASC`, alertstate.StatusActive, alertstate.StatusResolved)
	if err != nil {
		return nil, fmt.Errorf("list current alert namespace summary: %w", err)
	}
	defer rows.Close()

	items := []alertstate.NamespaceSummary{}
	for rows.Next() {
		var item alertstate.NamespaceSummary
		if err := rows.Scan(
			&item.Namespace,
			&item.Total,
			&item.Active,
			&item.Resolved,
			&item.Acknowledged,
			&item.Unacknowledged,
			&item.LastEventAt,
		); err != nil {
			return nil, fmt.Errorf("scan current alert namespace summary: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate current alert namespace summary: %w", err)
	}
	return items, nil
}

func (r *AlertStateRepository) RecordAction(ctx context.Context, item alertstate.Action) error {
	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now().UTC()
	}
	_, err := r.db.ExecContext(ctx, `INSERT INTO alert_state_actions
		(namespace_name, dedup_key, action, actor_user_id, actor_name, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		item.Namespace,
		item.DedupKey,
		item.Action,
		nullableActorID(item.ActorUserID),
		item.ActorName,
		item.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("record alert state action: %w", err)
	}
	return nil
}

func (r *AlertStateRepository) findByDedupKey(ctx context.Context, namespaceName string, dedupKey string) (alertstate.State, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, namespace_name, dedup_key, status, acknowledged, acknowledged_by_user_id, acknowledged_by_name, acknowledged_at, last_event_at, created_at, updated_at
		FROM current_alert_states
		WHERE namespace_name = ? AND dedup_key = ?
		LIMIT 1`, namespaceName, dedupKey)
	return scanAlertState(row)
}

type alertStateScanner interface {
	Scan(dest ...any) error
}

func scanAlertState(scanner alertStateScanner) (alertstate.State, error) {
	var item alertstate.State
	var acknowledgedByUserID sql.NullInt64
	var acknowledgedAt sql.NullTime
	if err := scanner.Scan(
		&item.ID,
		&item.Namespace,
		&item.DedupKey,
		&item.Status,
		&item.Acknowledged,
		&acknowledgedByUserID,
		&item.AcknowledgedByName,
		&acknowledgedAt,
		&item.LastEventAt,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return alertstate.State{}, err
	}
	if acknowledgedByUserID.Valid {
		item.AcknowledgedByUserID = acknowledgedByUserID.Int64
	}
	if acknowledgedAt.Valid {
		item.AcknowledgedAt = &acknowledgedAt.Time
	}
	return item, nil
}

func nullableActorID(id int64) any {
	if id <= 0 {
		return nil
	}
	return id
}

func uniqueNonEmptyStrings(values []string) []string {
	seen := map[string]struct{}{}
	items := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		items = append(items, value)
	}
	return items
}
