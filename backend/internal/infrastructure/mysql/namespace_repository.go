package mysql

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/yl1664907302/alertflow/backend/internal/domain/namespace"
)

type NamespaceRepository struct {
	db *sql.DB
}

func NewNamespaceRepository(db *sql.DB) *NamespaceRepository {
	return &NamespaceRepository{db: db}
}

func (r *NamespaceRepository) Save(ctx context.Context, item namespace.Namespace) error {
	mappingJSON, err := json.Marshal(item.Mapping)
	if err != nil {
		return fmt.Errorf("marshal namespace mapping: %w", err)
	}
	eventBuildRulesJSON, err := json.Marshal(item.EventBuildRules)
	if err != nil {
		return fmt.Errorf("marshal namespace event build rules: %w", err)
	}
	valueMapsJSON, err := json.Marshal(item.ValueMaps)
	if err != nil {
		return fmt.Errorf("marshal namespace value maps: %w", err)
	}
	keyTemplatesJSON, err := json.Marshal(item.KeyTemplates)
	if err != nil {
		return fmt.Errorf("marshal namespace key templates: %w", err)
	}
	dedupPolicyJSON, err := json.Marshal(item.DedupPolicy.WithDefaults())
	if err != nil {
		return fmt.Errorf("marshal namespace dedup policy: %w", err)
	}

	_, err = r.db.ExecContext(ctx, `INSERT INTO namespaces
		(name, display_name, description, provider, array_path, mapping_json, event_build_rules_json, value_maps_json, key_templates_json, dedup_policy_json, enabled)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			display_name = VALUES(display_name),
			description = VALUES(description),
			provider = VALUES(provider),
			array_path = VALUES(array_path),
			mapping_json = VALUES(mapping_json),
			event_build_rules_json = VALUES(event_build_rules_json),
			value_maps_json = VALUES(value_maps_json),
			key_templates_json = VALUES(key_templates_json),
			dedup_policy_json = VALUES(dedup_policy_json),
			enabled = VALUES(enabled)`,
		item.Name,
		item.DisplayName,
		item.Description,
		item.Provider,
		item.ArrayPath,
		mappingJSON,
		eventBuildRulesJSON,
		valueMapsJSON,
		keyTemplatesJSON,
		dedupPolicyJSON,
		item.Enabled,
	)
	if err != nil {
		return fmt.Errorf("save namespace %q: %w", item.Name, err)
	}
	return nil
}

func (r *NamespaceRepository) FindByName(ctx context.Context, name string) (namespace.Namespace, bool, error) {
	row := r.db.QueryRowContext(ctx, `SELECT name, display_name, description, provider, enabled, array_path, mapping_json, event_build_rules_json, value_maps_json, key_templates_json, dedup_policy_json FROM namespaces WHERE name = ? LIMIT 1`, name)
	item, err := scanNamespace(row)
	if errors.Is(err, sql.ErrNoRows) {
		return namespace.Namespace{}, false, nil
	}
	if err != nil {
		return namespace.Namespace{}, false, fmt.Errorf("find namespace %q: %w", name, err)
	}
	return item, true, nil
}

func (r *NamespaceRepository) DeleteByName(ctx context.Context, name string) (bool, error) {
	result, err := r.db.ExecContext(ctx, `DELETE FROM namespaces WHERE name = ?`, name)
	if err != nil {
		return false, fmt.Errorf("delete namespace %q: %w", name, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("delete namespace %q rows affected: %w", name, err)
	}
	return affected > 0, nil
}

func (r *NamespaceRepository) List(ctx context.Context) ([]namespace.Namespace, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT name, display_name, description, provider, enabled, array_path, mapping_json, event_build_rules_json, value_maps_json, key_templates_json, dedup_policy_json FROM namespaces ORDER BY name ASC`)
	if err != nil {
		return nil, fmt.Errorf("list namespaces: %w", err)
	}
	defer rows.Close()

	var items []namespace.Namespace
	for rows.Next() {
		item, err := scanNamespace(rows)
		if err != nil {
			return nil, fmt.Errorf("scan namespace: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate namespaces: %w", err)
	}
	return items, nil
}

type namespaceScanner interface {
	Scan(dest ...any) error
}

func scanNamespace(scanner namespaceScanner) (namespace.Namespace, error) {
	var item namespace.Namespace
	var mappingJSON []byte
	var eventBuildRulesJSON []byte
	var valueMapsJSON []byte
	var keyTemplatesJSON []byte
	var dedupPolicyJSON []byte

	if err := scanner.Scan(&item.Name, &item.DisplayName, &item.Description, &item.Provider, &item.Enabled, &item.ArrayPath, &mappingJSON, &eventBuildRulesJSON, &valueMapsJSON, &keyTemplatesJSON, &dedupPolicyJSON); err != nil {
		return namespace.Namespace{}, err
	}
	if err := json.Unmarshal(mappingJSON, &item.Mapping); err != nil {
		return namespace.Namespace{}, fmt.Errorf("unmarshal mapping json: %w", err)
	}
	if len(eventBuildRulesJSON) > 0 {
		if err := json.Unmarshal(eventBuildRulesJSON, &item.EventBuildRules); err != nil {
			return namespace.Namespace{}, fmt.Errorf("unmarshal event build rules json: %w", err)
		}
	}
	if err := json.Unmarshal(valueMapsJSON, &item.ValueMaps); err != nil {
		return namespace.Namespace{}, fmt.Errorf("unmarshal value maps json: %w", err)
	}
	if err := json.Unmarshal(keyTemplatesJSON, &item.KeyTemplates); err != nil {
		return namespace.Namespace{}, fmt.Errorf("unmarshal key templates json: %w", err)
	}
	if len(dedupPolicyJSON) > 0 {
		if err := json.Unmarshal(dedupPolicyJSON, &item.DedupPolicy); err != nil {
			return namespace.Namespace{}, fmt.Errorf("unmarshal dedup policy json: %w", err)
		}
	}
	if item.Mapping == nil {
		item.Mapping = map[string]string{}
	}
	if item.ValueMaps.Status == nil {
		item.ValueMaps.Status = map[string]string{}
	}
	if item.ValueMaps.Severity == nil {
		item.ValueMaps.Severity = map[string]string{}
	}
	return item.WithDefaults(), nil
}
