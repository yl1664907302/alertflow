package mysql_test

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/yl1664907302/alertflow/backend/internal/domain/keys"
	"github.com/yl1664907302/alertflow/backend/internal/domain/namespace"
	"github.com/yl1664907302/alertflow/backend/internal/domain/normalization"
	mysqlrepo "github.com/yl1664907302/alertflow/backend/internal/infrastructure/mysql"
)

func TestNamespaceRepositorySavesNamespaceAsJSON(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	repo := mysqlrepo.NewNamespaceRepository(db)
	item := namespace.Namespace{
		Name:        "payment-prod",
		DisplayName: "支付生产",
		Description: "支付生产告警接入空间",
		Provider:    "custom",
		Enabled:     true,
		ArrayPath:   "$.alerts",
		Mapping: map[string]string{
			"alert_name": "$.alarm.name",
			"status":     "$.state",
			"severity":   "$.level",
		},
		ValueMaps: normalization.ValueMaps{
			Status:   map[string]string{"ALARM": "firing"},
			Severity: map[string]string{"P0": "critical"},
		},
		KeyTemplates: keys.Templates{
			Dedup: "{{ namespace }}|{{ alert_name }}",
			Group: "{{ namespace }}|{{ alert_name }}|{{ severity }}",
			Storm: "{{ namespace }}",
		},
		DedupPolicy: namespace.DedupPolicy{
			Enabled:         true,
			WindowSeconds:   120,
			ResetOnResolved: true,
		},
	}

	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO namespaces")).
		WithArgs(
			item.Name,
			item.DisplayName,
			item.Description,
			item.Provider,
			item.ArrayPath,
			jsonArg(t, item.Mapping),
			jsonArg(t, item.EventBuildRules),
			jsonArg(t, item.ValueMaps),
			jsonArg(t, item.KeyTemplates),
			jsonArg(t, item.DedupPolicy),
			item.Enabled,
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.Save(context.Background(), item); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestNamespaceRepositoryFindsNamespaceByName(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	repo := mysqlrepo.NewNamespaceRepository(db)
	mappingJSON := `{"alert_name":"$.alarm.name","status":"$.state","severity":"$.level"}`
	valueMapsJSON := `{"status":{"ALARM":"firing"},"severity":{"P0":"critical"}}`
	keyTemplatesJSON := `{"dedup_key":"{{ namespace }}|{{ alert_name }}","group_key":"{{ namespace }}|{{ severity }}","storm_key":"{{ namespace }}"}`
	dedupPolicyJSON := `{"enabled":true,"window_seconds":120,"reset_on_resolved":true}`

	rows := sqlmock.NewRows([]string{"name", "display_name", "description", "provider", "enabled", "array_path", "mapping_json", "event_build_rules_json", "value_maps_json", "key_templates_json", "dedup_policy_json"}).
		AddRow("payment-prod", "支付生产", "支付生产告警接入空间", "custom", true, "$.alerts", mappingJSON, []byte("null"), valueMapsJSON, keyTemplatesJSON, dedupPolicyJSON)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT name, display_name, description, provider, enabled, array_path, mapping_json, event_build_rules_json, value_maps_json, key_templates_json, dedup_policy_json FROM namespaces WHERE name = ? LIMIT 1")).
		WithArgs("payment-prod").
		WillReturnRows(rows)

	item, exists, err := repo.FindByName(context.Background(), "payment-prod")
	if err != nil {
		t.Fatalf("FindByName() error = %v", err)
	}
	if !exists {
		t.Fatal("FindByName() exists = false, want true")
	}
	if item.Name != "payment-prod" || item.Provider != "custom" {
		t.Fatalf("namespace = %+v", item)
	}
	if item.DisplayName != "支付生产" {
		t.Fatalf("display name = %q", item.DisplayName)
	}
	if !item.Enabled {
		t.Fatal("Enabled = false, want true")
	}
	if item.Description != "支付生产告警接入空间" {
		t.Fatalf("description = %q", item.Description)
	}
	if item.ArrayPath != "$.alerts" {
		t.Fatalf("array path = %q", item.ArrayPath)
	}
	if item.Mapping["alert_name"] != "$.alarm.name" {
		t.Fatalf("mapping alert_name = %q", item.Mapping["alert_name"])
	}
	if item.ValueMaps.Status["ALARM"] != "firing" {
		t.Fatalf("status value map = %q", item.ValueMaps.Status["ALARM"])
	}
	if item.KeyTemplates.Dedup == "" {
		t.Fatal("dedup template should be populated")
	}
	if item.DedupPolicy.WindowSeconds != 120 || !item.DedupPolicy.Enabled {
		t.Fatalf("dedup policy = %+v", item.DedupPolicy)
	}
}

type jsonMatcher struct {
	t    *testing.T
	want any
}

func jsonArg(t *testing.T, want any) sqlmock.Argument {
	t.Helper()
	return jsonMatcher{t: t, want: want}
}

func (m jsonMatcher) Match(value driver.Value) bool {
	gotBytes, ok := value.([]byte)
	if !ok {
		gotString, ok := value.(string)
		if !ok {
			m.t.Fatalf("JSON arg type = %T, want []byte or string", value)
		}
		gotBytes = []byte(gotString)
	}
	wantBytes, err := json.Marshal(m.want)
	if err != nil {
		m.t.Fatalf("marshal expected JSON: %v", err)
	}
	var gotValue any
	var wantValue any
	if err := json.Unmarshal(gotBytes, &gotValue); err != nil {
		m.t.Fatalf("unmarshal actual JSON %q: %v", string(gotBytes), err)
	}
	if err := json.Unmarshal(wantBytes, &wantValue); err != nil {
		m.t.Fatalf("unmarshal expected JSON: %v", err)
	}
	return jsonEqual(gotValue, wantValue)
}

func jsonEqual(left any, right any) bool {
	leftBytes, _ := json.Marshal(left)
	rightBytes, _ := json.Marshal(right)
	return string(leftBytes) == string(rightBytes)
}
