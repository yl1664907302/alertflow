package alerting_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/yl1664907302/alertflow/backend/internal/application/alerting"
	"github.com/yl1664907302/alertflow/backend/internal/domain/alert"
	"github.com/yl1664907302/alertflow/backend/internal/domain/alertstate"
	"github.com/yl1664907302/alertflow/backend/internal/domain/eventlog"
	"github.com/yl1664907302/alertflow/backend/internal/domain/keys"
	"github.com/yl1664907302/alertflow/backend/internal/domain/message"
	"github.com/yl1664907302/alertflow/backend/internal/domain/namespace"
	"github.com/yl1664907302/alertflow/backend/internal/domain/normalization"
	"github.com/yl1664907302/alertflow/backend/internal/infrastructure/memory"
)

func TestServiceIngestsWebhookThroughNamespaceRules(t *testing.T) {
	service := alerting.NewService(memory.NewNamespaceRepository())
	ctx := context.Background()

	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "payment-prod",
		Description: "支付生产告警接入空间",
		Provider:    "custom",
		Mapping: map[string]string{
			"alert_name":      "$.alarm.name",
			"status":          "$.alarm.state",
			"severity":        "$.alarm.level",
			"labels.service":  "$.service.name",
			"labels.instance": "$.host.ip",
		},
		ValueMaps: normalization.ValueMaps{
			Status:   map[string]string{"ALARM": "firing"},
			Severity: map[string]string{"P0": "critical"},
		},
		KeyTemplates: keys.Templates{
			Dedup: "{{ namespace }}|{{ alert_name }}|{{ labels.service }}|{{ labels.instance }}",
			Group: "{{ namespace }}|{{ labels.service }}|{{ alert_name }}|{{ severity }}",
			Storm: "{{ namespace }}|{{ labels.service }}",
		},
	})
	if err != nil {
		t.Fatalf("CreateNamespace() error = %v", err)
	}
	if _, err := service.UpdateNamespaceEnabled(ctx, "payment-prod", true); err != nil {
		t.Fatalf("UpdateNamespaceEnabled() error = %v", err)
	}

	payload := json.RawMessage(`{
		"alarm": {"name": "HighCPU", "state": "ALARM", "level": "P0"},
		"service": {"name": "payment"},
		"host": {"ip": "10.0.1.2"}
	}`)
	result, err := service.IngestWebhook(ctx, "payment-prod", "custom", payload)
	if err != nil {
		t.Fatalf("IngestWebhook() error = %v", err)
	}

	if result.Event.Status != "firing" {
		t.Fatalf("status = %q, want firing", result.Event.Status)
	}
	if result.Keys.DedupRaw != "payment-prod|HighCPU|payment|10.0.1.2" {
		t.Fatalf("dedup raw = %q", result.Keys.DedupRaw)
	}
}

func TestServiceCreatesNamespaceWithOnlyDisplayNameAndKey(t *testing.T) {
	service := alerting.NewService(memory.NewNamespaceRepository())
	ctx := context.Background()

	created, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "payment-prod",
		DisplayName: "支付生产",
		Description: "支付生产告警接入空间",
	})
	if err != nil {
		t.Fatalf("CreateNamespace() error = %v", err)
	}

	if created.Provider != "generic" {
		t.Fatalf("Provider = %q, want generic", created.Provider)
	}
	if created.DisplayName != "支付生产" {
		t.Fatalf("DisplayName = %q", created.DisplayName)
	}
	if created.Enabled {
		t.Fatal("new namespace should be disabled by default")
	}
}

func TestServiceRejectsStartingNamespaceWithoutEnabledEventRule(t *testing.T) {
	service := alerting.NewService(memory.NewNamespaceRepository())
	ctx := context.Background()

	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "ops",
		Description: "测试空间",
	})
	if err != nil {
		t.Fatalf("CreateNamespace() error = %v", err)
	}

	_, err = service.UpdateNamespaceEnabled(ctx, "ops", true)
	if err == nil {
		t.Fatal("UpdateNamespaceEnabled() should reject starting without enabled event rule")
	}
	if !strings.Contains(err.Error(), "没有启用规则无法启动") {
		t.Fatalf("UpdateNamespaceEnabled() error = %v, want missing enabled rule rejection", err)
	}
}

func TestServiceDisablesNamespaceWhenSavingRulesWithoutEnabledRule(t *testing.T) {
	service := alerting.NewService(memory.NewNamespaceRepository())
	ctx := context.Background()

	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "ops",
		Description: "测试空间",
		Mapping: map[string]string{
			"alert_name": "$.alert_name",
			"status":     "$.status",
			"severity":   "$.severity",
		},
	})
	if err != nil {
		t.Fatalf("CreateNamespace() error = %v", err)
	}
	_, err = service.UpdateNamespaceEnabled(ctx, "ops", true)
	if err != nil {
		t.Fatalf("UpdateNamespaceEnabled() error = %v", err)
	}

	updated, err := service.UpdateNamespaceEventBuildRules(ctx, "ops", "", []normalization.EventBuildRule{
		{
			ID:      "rule-1",
			Name:    "事件规则 1",
			Enabled: false,
			Status:  normalization.RuleStatusValid,
			Rules: map[string]normalization.FieldRule{
				"namespace":  {Type: normalization.FieldRuleSystem, Value: "namespace"},
				"provider":   {Type: normalization.FieldRuleConst, Value: "generic"},
				"alert_name": {Type: normalization.FieldRulePath, Path: "$.alert_name"},
				"status":     {Type: normalization.FieldRulePath, Path: "$.status"},
				"severity":   {Type: normalization.FieldRulePath, Path: "$.severity"},
			},
		},
	})
	if err != nil {
		t.Fatalf("UpdateNamespaceEventBuildRules() error = %v", err)
	}
	if updated.Enabled {
		t.Fatal("namespace should be disabled when no event rule remains enabled")
	}
}

func TestServiceRejectsEnabledInvalidEventBuildRule(t *testing.T) {
	service := alerting.NewService(memory.NewNamespaceRepository())
	ctx := context.Background()

	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "n9e-prod",
		Description: "夜莺生产告警接入空间",
		Provider:    "nightingale",
		EventBuildRules: []normalization.EventBuildRule{
			{
				ID:      "nightingale-v8",
				Name:    "夜莺 v8 默认模板",
				Enabled: true,
				Status:  normalization.RuleStatusInvalid,
				Rules: map[string]normalization.FieldRule{
					"provider":   {Type: normalization.FieldRuleConst, Value: "nightingale"},
					"alert_name": {Type: normalization.FieldRulePath, Path: "$.rule_name"},
					"status":     {Type: normalization.FieldRuleConst, Value: "firing"},
					"severity":   {Type: normalization.FieldRuleConst, Value: "warning"},
				},
			},
		},
	})
	if err == nil {
		t.Fatal("CreateNamespace() should reject enabled invalid event build rule")
	}
	if !strings.Contains(err.Error(), "invalid event build rule cannot be enabled") {
		t.Fatalf("CreateNamespace() error = %v, want invalid event build rule rejection", err)
	}
}

func TestServiceRejectsMultipleEnabledEventBuildRules(t *testing.T) {
	service := alerting.NewService(memory.NewNamespaceRepository())
	ctx := context.Background()

	validRules := map[string]normalization.FieldRule{
		"namespace":  {Type: normalization.FieldRuleSystem, Value: "namespace"},
		"provider":   {Type: normalization.FieldRuleConst, Value: "nightingale"},
		"alert_name": {Type: normalization.FieldRulePath, Path: "$.rule_name"},
		"status":     {Type: normalization.FieldRuleConst, Value: "firing"},
		"severity":   {Type: normalization.FieldRuleConst, Value: "warning"},
	}
	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "n9e-prod",
		Description: "夜莺生产告警接入空间",
		Provider:    "nightingale",
		EventBuildRules: []normalization.EventBuildRule{
			{
				ID:      "nightingale-v8",
				Name:    "夜莺 v8 默认模板",
				Enabled: true,
				Status:  normalization.RuleStatusValid,
				Rules:   validRules,
			},
			{
				ID:      "nightingale-v9",
				Name:    "夜莺 v9 默认模板",
				Enabled: true,
				Status:  normalization.RuleStatusValid,
				Rules:   validRules,
			},
		},
	})
	if err == nil {
		t.Fatal("CreateNamespace() should reject multiple enabled event build rules")
	}
	if !strings.Contains(err.Error(), "已有启用规则无法启用") {
		t.Fatalf("CreateNamespace() error = %v, want enabled conflict rejection", err)
	}
}

func TestServiceRecordsMatchedRuleAndFailureDiagnosticsOnMessages(t *testing.T) {
	messageRepo := memory.NewMessageRepository()
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithMessageRepository(messageRepo),
	)
	ctx := context.Background()

	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "n9e-prod",
		Description: "夜莺生产告警接入空间",
		Provider:    "nightingale",
		EventBuildRules: []normalization.EventBuildRule{
			{
				ID:      "event-rule-2",
				Name:    "事件规则 2",
				Enabled: true,
				Status:  normalization.RuleStatusValid,
				Rules: map[string]normalization.FieldRule{
					"namespace":  {Type: normalization.FieldRuleSystem, Value: "namespace"},
					"provider":   {Type: normalization.FieldRuleConst, Value: "nightingale"},
					"alert_name": {Type: normalization.FieldRulePath, Path: "$.rule_name"},
					"status":     {Type: normalization.FieldRuleConst, Value: "firing"},
					"severity":   {Type: normalization.FieldRulePath, Path: "$.severity"},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("CreateNamespace() error = %v", err)
	}
	if _, err := service.UpdateNamespaceEnabled(ctx, "n9e-prod", true); err != nil {
		t.Fatalf("UpdateNamespaceEnabled() error = %v", err)
	}

	_, err = service.IngestWebhook(ctx, "n9e-prod", "nightingale", json.RawMessage(`{
		"rule_name": "HighCPU",
		"severity": "warning"
	}`))
	if err != nil {
		t.Fatalf("IngestWebhook() success payload error = %v", err)
	}

	messages, err := messageRepo.ListRecent(ctx, "n9e-prod", 5)
	if err != nil {
		t.Fatalf("ListRecent() error = %v", err)
	}
	if len(messages) != 1 {
		t.Fatalf("messages = %d, want 1", len(messages))
	}
	if messages[0].EventBuildRuleID != "event-rule-2" || messages[0].EventBuildRuleName != "事件规则 2" {
		t.Fatalf("message rule = %q/%q, want event-rule-2/事件规则 2", messages[0].EventBuildRuleID, messages[0].EventBuildRuleName)
	}

	_, err = service.IngestWebhook(ctx, "n9e-prod", "nightingale", json.RawMessage(`{"rule_name":"HighCPU"}`))
	if err == nil {
		t.Fatal("IngestWebhook() should fail when severity path is missing")
	}

	messages, err = messageRepo.ListRecent(ctx, "n9e-prod", 5)
	if err != nil {
		t.Fatalf("ListRecent() after failure error = %v", err)
	}
	if len(messages) != 2 {
		t.Fatalf("messages = %d, want 2", len(messages))
	}
	failed := messages[0]
	if failed.ParseStatus != message.ParseFailed {
		t.Fatalf("latest parse status = %q, want failed", failed.ParseStatus)
	}
	if failed.EventBuildRuleID != "event-rule-2" || failed.EventBuildRuleName != "事件规则 2" {
		t.Fatalf("failed message rule = %q/%q, want event-rule-2/事件规则 2", failed.EventBuildRuleID, failed.EventBuildRuleName)
	}
	for _, want := range []string{"事件规则 2", "event-rule-2", "severity", "$.severity"} {
		if !strings.Contains(failed.ErrorMessage, want) {
			t.Fatalf("failed error = %q, want to contain %q", failed.ErrorMessage, want)
		}
	}
}

func TestServiceMarksFirstDuplicateAndResolvedEvents(t *testing.T) {
	messageRepo := memory.NewMessageRepository()
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithMessageRepository(messageRepo),
	)
	ctx := context.Background()

	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "ops",
		Description: "测试空间",
		Provider:    "generic",
		Mapping: map[string]string{
			"alert_name":      "$.labels.alertname",
			"status":          "$.status",
			"severity":        "$.labels.severity",
			"labels.instance": "$.labels.instance",
		},
	})
	if err != nil {
		t.Fatalf("CreateNamespace() error = %v", err)
	}
	if _, err := service.UpdateNamespaceEnabled(ctx, "ops", true); err != nil {
		t.Fatalf("UpdateNamespaceEnabled() error = %v", err)
	}

	firingPayload := json.RawMessage(`{
		"labels": {"alertname": "NodeExporterDown", "instance": "10.0.1.2:9100", "severity": "critical"},
		"status": "firing"
	}`)
	first, err := service.IngestWebhook(ctx, "ops", "generic", firingPayload)
	if err != nil {
		t.Fatalf("first IngestWebhook() error = %v", err)
	}
	if first.DedupStatus != message.DedupFirst || first.DuplicateCount != 1 {
		t.Fatalf("first mark = %q/%d, want first/1", first.DedupStatus, first.DuplicateCount)
	}

	duplicate, err := service.IngestWebhook(ctx, "ops", "generic", firingPayload)
	if err != nil {
		t.Fatalf("duplicate IngestWebhook() error = %v", err)
	}
	if duplicate.DedupStatus != message.DedupDuplicate || duplicate.DuplicateCount != 2 {
		t.Fatalf("duplicate mark = %q/%d, want duplicate/2", duplicate.DedupStatus, duplicate.DuplicateCount)
	}

	resolvedPayload := json.RawMessage(`{
		"labels": {"alertname": "NodeExporterDown", "instance": "10.0.1.2:9100", "severity": "critical"},
		"status": "resolved"
	}`)
	resolved, err := service.IngestWebhook(ctx, "ops", "generic", resolvedPayload)
	if err != nil {
		t.Fatalf("resolved IngestWebhook() error = %v", err)
	}
	if resolved.DedupStatus != message.DedupResolved || resolved.DuplicateCount != 1 {
		t.Fatalf("resolved mark = %q/%d, want resolved/1", resolved.DedupStatus, resolved.DuplicateCount)
	}

	messages, err := service.ListNamespaceMessages(ctx, "ops", 5)
	if err != nil {
		t.Fatalf("ListNamespaceMessages() error = %v", err)
	}
	if len(messages) != 3 {
		t.Fatalf("messages = %d, want 3", len(messages))
	}
	if messages[0].DedupStatus != message.DedupResolved {
		t.Fatalf("latest message mark = %q, want resolved", messages[0].DedupStatus)
	}
	if messages[1].DedupStatus != message.DedupDuplicate || messages[1].DuplicateCount != 2 {
		t.Fatalf("second message mark = %q/%d, want duplicate/2", messages[1].DedupStatus, messages[1].DuplicateCount)
	}
	if messages[2].DedupStatus != message.DedupFirst || messages[2].DuplicateCount != 1 {
		t.Fatalf("first saved message mark = %q/%d, want first/1", messages[2].DedupStatus, messages[2].DuplicateCount)
	}
	if messages[0].DedupKey == "" || messages[0].GroupKey == "" || messages[0].StormKey == "" {
		t.Fatalf("message keys should be stored, got dedup=%q group=%q storm=%q", messages[0].DedupKey, messages[0].GroupKey, messages[0].StormKey)
	}
}

func TestServiceUsesNamespaceDedupPolicyAndTemplate(t *testing.T) {
	messageRepo := memory.NewMessageRepository()
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithMessageRepository(messageRepo),
	)
	ctx := context.Background()

	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "ops",
		Description: "测试空间",
		Provider:    "generic",
		Mapping: map[string]string{
			"alert_name":      "$.labels.alertname",
			"status":          "$.status",
			"severity":        "$.labels.severity",
			"labels.instance": "$.labels.instance",
			"labels.service":  "$.labels.service",
		},
	})
	if err != nil {
		t.Fatalf("CreateNamespace() error = %v", err)
	}
	if _, err := service.UpdateNamespaceEnabled(ctx, "ops", true); err != nil {
		t.Fatalf("UpdateNamespaceEnabled() error = %v", err)
	}

	updated, err := service.UpdateNamespaceDedupPolicy(ctx, "ops", namespace.DedupPolicy{
		Enabled:         true,
		WindowSeconds:   600,
		ResetOnResolved: true,
	}, "", "{{ namespace }}|{{ alert_name }}|{{ labels.service }}")
	if err != nil {
		t.Fatalf("UpdateNamespaceDedupPolicy() error = %v", err)
	}
	if updated.KeyTemplates.Dedup != "{{ namespace }}|{{ alert_name }}|{{ labels.service }}" {
		t.Fatalf("dedup template = %q", updated.KeyTemplates.Dedup)
	}
	if updated.DedupPolicy.WindowSeconds != 600 {
		t.Fatalf("window seconds = %d, want 600", updated.DedupPolicy.WindowSeconds)
	}

	firstPayload := json.RawMessage(`{
		"labels": {"alertname": "NodeExporterDown", "instance": "10.0.1.1:9100", "service": "node", "severity": "critical"},
		"status": "firing"
	}`)
	first, err := service.IngestWebhook(ctx, "ops", "generic", firstPayload)
	if err != nil {
		t.Fatalf("first IngestWebhook() error = %v", err)
	}
	if first.DedupStatus != message.DedupFirst {
		t.Fatalf("first dedup status = %q", first.DedupStatus)
	}

	sameServiceDifferentInstance := json.RawMessage(`{
		"labels": {"alertname": "NodeExporterDown", "instance": "10.0.1.2:9100", "service": "node", "severity": "critical"},
		"status": "firing"
	}`)
	duplicate, err := service.IngestWebhook(ctx, "ops", "generic", sameServiceDifferentInstance)
	if err != nil {
		t.Fatalf("duplicate IngestWebhook() error = %v", err)
	}
	if duplicate.DedupStatus != message.DedupDuplicate || duplicate.DuplicateCount != 2 {
		t.Fatalf("duplicate mark = %q/%d, want duplicate/2", duplicate.DedupStatus, duplicate.DuplicateCount)
	}
}

func TestServiceUsesActiveRuleKeyTemplates(t *testing.T) {
	messageRepo := memory.NewMessageRepository()
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithMessageRepository(messageRepo),
	)
	ctx := context.Background()

	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "ops",
		Description: "测试空间",
		Provider:    "generic",
		EventBuildRules: []normalization.EventBuildRule{
			{
				ID:      "rule-fingerprint",
				Name:    "指纹规则",
				Enabled: true,
				Status:  normalization.RuleStatusValid,
				Rules: map[string]normalization.FieldRule{
					"namespace":       {Type: normalization.FieldRuleSystem, Value: "namespace"},
					"provider":        {Type: normalization.FieldRuleConst, Value: "generic"},
					"alert_name":      {Type: normalization.FieldRulePath, Path: "$.labels.alertname"},
					"status":          {Type: normalization.FieldRulePath, Path: "$.status"},
					"severity":        {Type: normalization.FieldRulePath, Path: "$.labels.severity"},
					"fingerprint":     {Type: normalization.FieldRulePath, Path: "$.fingerprint"},
					"labels.instance": {Type: normalization.FieldRulePath, Path: "$.labels.instance"},
				},
				KeyTemplates: keys.Templates{
					Dedup: "{{ namespace }}|{{ fingerprint }}",
					Group: "{{ namespace }}|{{ alert_name }}|{{ severity }}",
					Storm: "{{ namespace }}|{{ alert_name }}",
				},
			},
		},
		KeyTemplates: keys.Templates{
			Dedup: "{{ namespace }}|{{ alert_name }}|{{ labels.instance }}",
			Group: "{{ namespace }}|{{ alert_name }}|{{ severity }}",
			Storm: "{{ namespace }}|{{ alert_name }}",
		},
	})
	if err != nil {
		t.Fatalf("CreateNamespace() error = %v", err)
	}
	if _, err := service.UpdateNamespaceEnabled(ctx, "ops", true); err != nil {
		t.Fatalf("UpdateNamespaceEnabled() error = %v", err)
	}

	firstPayload := json.RawMessage(`{
		"labels": {"alertname": "NodeExporterDown", "instance": "10.0.1.1:9100", "severity": "critical"},
		"fingerprint": "fp-node-down",
		"status": "firing"
	}`)
	first, err := service.IngestWebhook(ctx, "ops", "generic", firstPayload)
	if err != nil {
		t.Fatalf("first IngestWebhook() error = %v", err)
	}
	if first.Keys.DedupRaw != "ops|fp-node-down" {
		t.Fatalf("first dedup raw = %q, want rule-level fingerprint key", first.Keys.DedupRaw)
	}

	secondPayload := json.RawMessage(`{
		"labels": {"alertname": "NodeExporterDown", "instance": "10.0.1.2:9100", "severity": "critical"},
		"fingerprint": "fp-node-down",
		"status": "firing"
	}`)
	duplicate, err := service.IngestWebhook(ctx, "ops", "generic", secondPayload)
	if err != nil {
		t.Fatalf("duplicate IngestWebhook() error = %v", err)
	}
	if duplicate.DedupStatus != message.DedupDuplicate || duplicate.DuplicateCount != 2 {
		t.Fatalf("duplicate mark = %q/%d, want duplicate/2 from rule-level fingerprint key", duplicate.DedupStatus, duplicate.DuplicateCount)
	}
}

func TestServiceUsesConfiguredDedupWindow(t *testing.T) {
	messageRepo := memory.NewMessageRepository()
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithMessageRepository(messageRepo),
	)
	ctx := context.Background()

	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "ops",
		Description: "测试空间",
		Provider:    "generic",
		Mapping: map[string]string{
			"alert_name":      "$.labels.alertname",
			"status":          "$.status",
			"severity":        "$.labels.severity",
			"labels.instance": "$.labels.instance",
		},
	})
	if err != nil {
		t.Fatalf("CreateNamespace() error = %v", err)
	}
	if _, err := service.UpdateNamespaceEnabled(ctx, "ops", true); err != nil {
		t.Fatalf("UpdateNamespaceEnabled() error = %v", err)
	}
	_, err = service.UpdateNamespaceDedupPolicy(ctx, "ops", namespace.DedupPolicy{
		Enabled:         true,
		WindowSeconds:   1,
		ResetOnResolved: true,
	}, "", "{{ namespace }}|{{ alert_name }}|{{ labels.instance }}")
	if err != nil {
		t.Fatalf("UpdateNamespaceDedupPolicy() error = %v", err)
	}

	_, err = messageRepo.Save(ctx, message.Message{
		Namespace:      "ops",
		Provider:       "generic",
		ParseStatus:    message.ParseSuccess,
		DedupKey:       "ops|NodeExporterDown|10.0.1.1:9100",
		DedupStatus:    message.DedupFirst,
		DuplicateCount: 1,
		Event: &alert.Event{
			AlertName: "NodeExporterDown",
			Status:    "firing",
		},
		Raw:        map[string]any{},
		ReceivedAt: time.Now().UTC().Add(-2 * time.Second),
	})
	if err != nil {
		t.Fatalf("Save existing message error = %v", err)
	}

	payload := json.RawMessage(`{
		"labels": {"alertname": "NodeExporterDown", "instance": "10.0.1.1:9100", "severity": "critical"},
		"status": "firing"
	}`)
	result, err := service.IngestWebhook(ctx, "ops", "generic", payload)
	if err != nil {
		t.Fatalf("IngestWebhook() error = %v", err)
	}
	if result.DedupStatus != message.DedupFirst || result.DuplicateCount != 1 {
		t.Fatalf("dedup mark = %q/%d, want first/1 outside configured window", result.DedupStatus, result.DuplicateCount)
	}
}

func TestServiceRespectsDedupWindowForSameStartedAlertLifecycle(t *testing.T) {
	messageRepo := memory.NewMessageRepository()
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithMessageRepository(messageRepo),
	)
	ctx := context.Background()

	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "ops",
		Description: "测试空间",
		Provider:    "generic",
		Mapping: map[string]string{
			"alert_name":      "$.labels.alertname",
			"status":          "$.status",
			"severity":        "$.labels.severity",
			"labels.instance": "$.labels.instance",
			"starts_at":       "$.startsAt",
		},
	})
	if err != nil {
		t.Fatalf("CreateNamespace() error = %v", err)
	}
	if _, err := service.UpdateNamespaceEnabled(ctx, "ops", true); err != nil {
		t.Fatalf("UpdateNamespaceEnabled() error = %v", err)
	}
	_, err = service.UpdateNamespaceDedupPolicy(ctx, "ops", namespace.DedupPolicy{
		Enabled:         true,
		WindowSeconds:   1,
		ResetOnResolved: true,
	}, "", "{{ namespace }}|{{ alert_name }}|{{ labels.instance }}")
	if err != nil {
		t.Fatalf("UpdateNamespaceDedupPolicy() error = %v", err)
	}

	startsAt := time.Date(2026, 5, 20, 10, 28, 0, 0, time.FixedZone("CST", 8*60*60))
	_, err = messageRepo.Save(ctx, message.Message{
		Namespace:      "ops",
		Provider:       "generic",
		ParseStatus:    message.ParseSuccess,
		DedupKey:       "ops|NodeExporterDown|10.0.1.1:9100",
		DedupStatus:    message.DedupDuplicate,
		DuplicateCount: 2,
		Event: &alert.Event{
			AlertName: "NodeExporterDown",
			Status:    "firing",
			StartsAt:  &startsAt,
		},
		Raw:        map[string]any{},
		ReceivedAt: time.Now().UTC().Add(-2 * time.Second),
	})
	if err != nil {
		t.Fatalf("Save existing message error = %v", err)
	}

	payload := json.RawMessage(`{
		"labels": {"alertname": "NodeExporterDown", "instance": "10.0.1.1:9100", "severity": "critical"},
		"status": "firing",
		"startsAt": "2026-05-20T10:28:00+08:00"
	}`)
	result, err := service.IngestWebhook(ctx, "ops", "generic", payload)
	if err != nil {
		t.Fatalf("IngestWebhook() error = %v", err)
	}
	if result.DedupStatus != message.DedupFirst || result.DuplicateCount != 1 {
		t.Fatalf("dedup mark = %q/%d, want first/1 outside configured window even with same starts_at lifecycle", result.DedupStatus, result.DuplicateCount)
	}
}

func TestServiceBackfillsLegacyRuleTraceOnListedMessages(t *testing.T) {
	messageRepo := memory.NewMessageRepository()
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithMessageRepository(messageRepo),
	)
	ctx := context.Background()

	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "ops",
		Description: "测试空间",
		Provider:    "generic",
		ArrayPath:   "$.alerts",
		Mapping: map[string]string{
			"alert_name": "$.labels.alertname",
			"status":     "$.status",
			"severity":   "$.labels.severity",
		},
		EventBuildRules: []normalization.EventBuildRule{
			{
				ID:        "default",
				Name:      "默认生成规则",
				Enabled:   false,
				Status:    normalization.RuleStatusValid,
				ArrayPath: "$.alerts",
				Rules: map[string]normalization.FieldRule{
					"namespace":  {Type: normalization.FieldRuleSystem, Value: "namespace"},
					"provider":   {Type: normalization.FieldRuleConst, Value: "generic"},
					"alert_name": {Type: normalization.FieldRulePath, Path: "$.labels.alertname"},
					"status":     {Type: normalization.FieldRulePath, Path: "$.status"},
					"severity":   {Type: normalization.FieldRulePath, Path: "$.labels.severity"},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("CreateNamespace() error = %v", err)
	}
	_, err = messageRepo.Save(ctx, message.Message{
		Namespace:   "ops",
		Provider:    "generic",
		ParseStatus: message.ParseSuccess,
		Event:       &alert.Event{AlertName: "HighCPU"},
		Raw:         map[string]any{},
		ReceivedAt:  time.Date(2026, 5, 21, 10, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	messages, err := service.ListNamespaceMessages(ctx, "ops", 5)
	if err != nil {
		t.Fatalf("ListNamespaceMessages() error = %v", err)
	}
	if len(messages) != 1 {
		t.Fatalf("messages = %d, want 1", len(messages))
	}
	if messages[0].EventBuildRuleID != "default" || messages[0].EventBuildRuleName != "默认生成规则" {
		t.Fatalf("message rule = %q/%q, want default/默认生成规则", messages[0].EventBuildRuleID, messages[0].EventBuildRuleName)
	}
}

func TestServiceRefreshesEventBuildRuleStatusFromLatestMessageShape(t *testing.T) {
	messageRepo := memory.NewMessageRepository()
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithMessageRepository(messageRepo),
	)
	ctx := context.Background()

	initialShape := map[string]any{
		"rule_name":          "HighCPU",
		"first_trigger_time": float64(1779271950),
	}
	initialHash := normalization.HashFieldSnapshot(normalization.BuildFieldSnapshot(initialShape, ""))
	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "n9e-prod",
		Description: "夜莺生产告警接入空间",
		Provider:    "nightingale",
		EventBuildRules: []normalization.EventBuildRule{
			{
				ID:                "nightingale-v8",
				Name:              "夜莺 v8 默认模板",
				Enabled:           true,
				Status:            normalization.RuleStatusValid,
				FieldSnapshotHash: initialHash,
				Rules: map[string]normalization.FieldRule{
					"provider":   {Type: normalization.FieldRuleConst, Value: "nightingale"},
					"alert_name": {Type: normalization.FieldRulePath, Path: "$.rule_name"},
					"status":     {Type: normalization.FieldRuleConst, Value: "firing"},
					"severity":   {Type: normalization.FieldRuleConst, Value: "warning"},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("CreateNamespace() error = %v", err)
	}
	_, err = messageRepo.Save(ctx, message.Message{
		Namespace:   "n9e-prod",
		Provider:    "nightingale",
		ParseStatus: message.ParseSuccess,
		Raw: map[string]any{
			"rule_title":         "HighCPU",
			"first_trigger_time": float64(1779271950),
		},
		ReceivedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("Save latest message error = %v", err)
	}

	updated, err := service.RefreshNamespaceEventBuildRules(ctx, "n9e-prod")
	if err != nil {
		t.Fatalf("RefreshNamespaceEventBuildRules() error = %v", err)
	}
	if len(updated.EventBuildRules) != 1 {
		t.Fatalf("rules = %d, want 1", len(updated.EventBuildRules))
	}
	rule := updated.EventBuildRules[0]
	if rule.Status != normalization.RuleStatusInvalid {
		t.Fatalf("rule status = %q, want invalid", rule.Status)
	}
	if rule.Enabled {
		t.Fatal("invalid rule should be disabled after field snapshot drift")
	}
}

func TestServiceWritesIngestedMessageToSink(t *testing.T) {
	sink := &recordingMessageSink{}
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithMessageRepository(memory.NewMessageRepository()),
		alerting.WithMessageSink(sink),
	)
	ctx := context.Background()

	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "payment-prod",
		Description: "支付生产告警接入空间",
		Mapping: map[string]string{
			"alert_name":      "$.alarm.name",
			"status":          "$.alarm.state",
			"severity":        "$.alarm.level",
			"labels.instance": "$.host.ip",
		},
	})
	if err != nil {
		t.Fatalf("CreateNamespace() error = %v", err)
	}
	if _, err := service.UpdateNamespaceEnabled(ctx, "payment-prod", true); err != nil {
		t.Fatalf("UpdateNamespaceEnabled() error = %v", err)
	}

	payload := json.RawMessage(`{
		"alarm": {"name": "HighCPU", "state": "firing", "level": "critical"},
		"host": {"ip": "10.0.1.2"}
	}`)
	_, err = service.IngestWebhook(ctx, "payment-prod", "", payload)
	if err != nil {
		t.Fatalf("IngestWebhook() error = %v", err)
	}

	if len(sink.messages) != 1 {
		t.Fatalf("sink messages = %d, want 1", len(sink.messages))
	}
	values := sink.messages[0].StandardValues()
	if values["alert_name"] != "HighCPU" || values["labels.instance"] != "10.0.1.2" {
		t.Fatalf("sink standard values = %+v", values)
	}
	if sink.messages[0].EventBuildRuleID != "default" || sink.messages[0].EventBuildRuleName != "默认生成规则" {
		t.Fatalf("sink message rule = %q/%q, want default/默认生成规则", sink.messages[0].EventBuildRuleID, sink.messages[0].EventBuildRuleName)
	}
}

func TestServiceBackfillsLegacyRuleTraceOnAlertEvents(t *testing.T) {
	reader := &recordingEventReader{
		events: []eventlog.Event{
			{
				ID:          "loki-1",
				Namespace:   "payment-prod",
				Provider:    "generic",
				ParseStatus: message.ParseSuccess,
				AlertName:   "HighCPU",
				Status:      "firing",
				Severity:    "critical",
			},
		},
	}
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithEventReader(reader),
	)
	ctx := context.Background()

	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "payment-prod",
		Description: "支付生产告警接入空间",
		Mapping: map[string]string{
			"alert_name": "$.alarm.name",
			"status":     "$.alarm.state",
			"severity":   "$.alarm.level",
		},
	})
	if err != nil {
		t.Fatalf("CreateNamespace() error = %v", err)
	}

	events, err := service.ListAlertEvents(ctx, eventlog.Query{Namespace: "payment-prod", Limit: 10})
	if err != nil {
		t.Fatalf("ListAlertEvents() error = %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	if events[0].EventBuildRuleID != "default" || events[0].EventBuildRuleName != "默认生成规则" {
		t.Fatalf("event rule = %q/%q, want default/默认生成规则", events[0].EventBuildRuleID, events[0].EventBuildRuleName)
	}
}

func TestServiceAcknowledgesAlertEventsByDedupKey(t *testing.T) {
	dedupKey := "payment-prod|HighCPU|10.0.1.2"
	reader := &recordingEventReader{
		events: []eventlog.Event{
			{
				ID:          "loki-1",
				Namespace:   "payment-prod",
				Provider:    "generic",
				ParseStatus: message.ParseSuccess,
				DedupKey:    dedupKey,
				AlertName:   "HighCPU",
				Status:      "firing",
				Severity:    "critical",
			},
		},
	}
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithEventReader(reader),
		alerting.WithAlertStateRepository(memory.NewAlertStateRepository()),
	)
	ctx := context.Background()

	acknowledged, err := service.AcknowledgeAlert(ctx, "payment-prod", dedupKey, alerting.AlertActor{
		UserID:      7,
		Username:    "lisi",
		DisplayName: "李四",
	})
	if err != nil {
		t.Fatalf("AcknowledgeAlert() error = %v", err)
	}
	if !acknowledged.Acknowledged || acknowledged.AcknowledgedByName != "李四" || acknowledged.AcknowledgedByUserID != 7 {
		t.Fatalf("acknowledged state = %+v", acknowledged)
	}
	if acknowledged.AcknowledgedAt == nil {
		t.Fatal("AcknowledgedAt should be set")
	}

	events, err := service.ListAlertEvents(ctx, eventlog.Query{Namespace: "payment-prod", Limit: 10})
	if err != nil {
		t.Fatalf("ListAlertEvents() error = %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	if !events[0].Acknowledged || events[0].AcknowledgedByName != "李四" || events[0].AcknowledgedByUserID != 7 {
		t.Fatalf("event ack state = %+v", events[0])
	}
	if events[0].AcknowledgedAt == nil {
		t.Fatal("event AcknowledgedAt should be set")
	}

	unacknowledged, err := service.UnacknowledgeAlert(ctx, "payment-prod", dedupKey, alerting.AlertActor{
		UserID:      7,
		Username:    "lisi",
		DisplayName: "李四",
	})
	if err != nil {
		t.Fatalf("UnacknowledgeAlert() error = %v", err)
	}
	if unacknowledged.Acknowledged || unacknowledged.AcknowledgedByUserID != 0 || unacknowledged.AcknowledgedAt != nil {
		t.Fatalf("unacknowledged state = %+v", unacknowledged)
	}
}

func TestServiceListsCurrentAlertsWithLatestEventFields(t *testing.T) {
	messageRepo := memory.NewMessageRepository()
	alertStateRepo := memory.NewAlertStateRepository()
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithMessageRepository(messageRepo),
		alerting.WithAlertStateRepository(alertStateRepo),
	)
	ctx := context.Background()
	receivedAt := time.Date(2026, 5, 22, 11, 0, 0, 0, time.UTC)
	dedupKey := "ops|NodeExporterDown|10.0.1.2:9100"

	_, err := messageRepo.Save(ctx, message.Message{
		Namespace:          "ops",
		Provider:           "generic",
		ParseStatus:        message.ParseSuccess,
		EventBuildRuleID:   "default",
		EventBuildRuleName: "默认生成规则",
		DedupKey:           dedupKey,
		GroupKey:           "ops|NodeExporterDown|critical",
		StormKey:           "ops|NodeExporterDown",
		DedupStatus:        message.DedupDuplicate,
		DuplicateCount:     4,
		Event: &alert.Event{
			Namespace: "ops",
			Provider:  "generic",
			AlertName: "NodeExporterDown",
			Status:    "firing",
			Severity:  "critical",
			Summary:   "Node Exporter is down",
			Labels: map[string]string{
				"instance": "10.0.1.2:9100",
			},
		},
		Raw:        map[string]any{},
		ReceivedAt: receivedAt,
	})
	if err != nil {
		t.Fatalf("Save message error = %v", err)
	}
	_, err = alertStateRepo.UpsertEvent(ctx, alertstate.State{
		Namespace:   "ops",
		DedupKey:    dedupKey,
		Status:      alertstate.StatusActive,
		LastEventAt: receivedAt,
	})
	if err != nil {
		t.Fatalf("UpsertEvent() error = %v", err)
	}
	_, err = service.AcknowledgeAlert(ctx, "ops", dedupKey, alerting.AlertActor{
		UserID:      7,
		Username:    "lisi",
		DisplayName: "李四",
	})
	if err != nil {
		t.Fatalf("AcknowledgeAlert() error = %v", err)
	}

	items, err := service.ListCurrentAlerts(ctx, alerting.CurrentAlertQuery{Namespace: "ops", Limit: 20})
	if err != nil {
		t.Fatalf("ListCurrentAlerts() error = %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("current alerts = %d, want 1", len(items))
	}
	item := items[0]
	if item.AlertName != "NodeExporterDown" || item.Severity != "critical" || item.Instance != "10.0.1.2:9100" {
		t.Fatalf("current alert event fields = %+v", item)
	}
	if item.DuplicateCount != 4 || item.EventBuildRuleName != "默认生成规则" {
		t.Fatalf("current alert trace = %+v", item)
	}
	if !item.Acknowledged || item.AcknowledgedByName != "李四" {
		t.Fatalf("current alert ack = %+v", item)
	}
}

func TestServiceSummarizesCurrentAlertsFromAllNamespaceMessages(t *testing.T) {
	messageRepo := memory.NewMessageRepository()
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithMessageRepository(messageRepo),
	)
	ctx := context.Background()
	now := time.Date(2026, 5, 22, 12, 0, 0, 0, time.UTC)
	messages := []message.Message{
		{Namespace: "ops", ParseStatus: message.ParseSuccess, Event: &alert.Event{Status: "firing"}, ReceivedAt: now},
		{Namespace: "ops", ParseStatus: message.ParseSuccess, Event: &alert.Event{Status: "resolved"}, ReceivedAt: now.Add(-time.Minute)},
		{Namespace: "ops", ParseStatus: message.ParseFailed, ReceivedAt: now.Add(-2 * time.Minute)},
		{Namespace: "ops", ParseStatus: message.ParseFailed, ReceivedAt: now.Add(-3 * time.Minute)},
		{Namespace: "ops", ParseStatus: message.ParseSuccess, Event: &alert.Event{Status: "firing"}, ReceivedAt: now.Add(-4 * time.Minute)},
		{Namespace: "ops", ParseStatus: message.ParseSuccess, Event: &alert.Event{Status: "firing"}, ReceivedAt: now.Add(-5 * time.Minute)},
		{Namespace: "db", ParseStatus: message.ParseSuccess, Event: &alert.Event{Status: "firing"}, ReceivedAt: now.Add(-6 * time.Minute)},
	}
	for _, item := range messages {
		if _, err := messageRepo.Save(ctx, item); err != nil {
			t.Fatalf("Save() error = %v", err)
		}
	}

	summary, err := service.CurrentAlertSummary(ctx, "")
	if err != nil {
		t.Fatalf("CurrentAlertSummary() error = %v", err)
	}
	if summary.Total != 7 || summary.Success != 5 || summary.Failed != 2 || summary.Firing != 4 || summary.Resolved != 1 {
		t.Fatalf("summary = %+v", summary)
	}
	if len(summary.Namespaces) != 2 {
		t.Fatalf("namespaces = %d, want 2", len(summary.Namespaces))
	}
	if summary.Namespaces[0].Namespace != "ops" || summary.Namespaces[0].Total != 6 || summary.Namespaces[0].Failed != 2 || summary.Namespaces[0].Firing != 3 {
		t.Fatalf("ops summary = %+v", summary.Namespaces[0])
	}

	opsSummary, err := service.CurrentAlertSummary(ctx, "ops")
	if err != nil {
		t.Fatalf("CurrentAlertSummary(ops) error = %v", err)
	}
	if opsSummary.Total != 6 || opsSummary.Success != 4 || opsSummary.Failed != 2 || opsSummary.Firing != 3 || opsSummary.Resolved != 1 || len(opsSummary.Namespaces) != 1 {
		t.Fatalf("ops filtered summary = %+v", opsSummary)
	}
	if opsSummary.Namespaces[0].Namespace != "ops" {
		t.Fatalf("ops filtered namespaces = %+v", opsSummary.Namespaces)
	}
}

func TestServiceSplitsAlertmanagerBatchIntoMessages(t *testing.T) {
	messageRepo := memory.NewMessageRepository()
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithMessageRepository(messageRepo),
	)
	ctx := context.Background()

	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "vm-ops",
		Description: "虚拟机监控告警接入空间",
		Provider:    "alertmanager",
		ArrayPath:   "$.alerts",
		Mapping: map[string]string{
			"alert_name":      "$.labels.alertname",
			"status":          "$.status",
			"severity":        "$.labels.severity",
			"fingerprint":     "$.fingerprint",
			"labels.instance": "$.labels.instance",
			"summary":         "$.annotations.summary",
		},
	})
	if err != nil {
		t.Fatalf("CreateNamespace() error = %v", err)
	}
	if _, err := service.UpdateNamespaceEnabled(ctx, "vm-ops", true); err != nil {
		t.Fatalf("UpdateNamespaceEnabled() error = %v", err)
	}

	payload := json.RawMessage(`{
		"alerts": [
			{
				"annotations": {"summary": "first alert"},
				"fingerprint": "fp-1",
				"labels": {"alertname": "NodeExporterDown", "instance": "10.0.1.1:9100", "severity": "critical"},
				"status": "firing"
			},
			{
				"annotations": {"summary": "second alert"},
				"fingerprint": "fp-2",
				"labels": {"alertname": "NodeExporterDown", "instance": "10.0.1.2:9100", "severity": "critical"},
				"status": "firing"
			}
		]
	}`)

	result, err := service.IngestWebhook(ctx, "vm-ops", "alertmanager", payload)
	if err != nil {
		t.Fatalf("IngestWebhook() error = %v", err)
	}
	if result.Count != 2 {
		t.Fatalf("result count = %d, want 2", result.Count)
	}
	if len(result.Events) != 2 || len(result.KeysList) != 2 {
		t.Fatalf("result events/keys = %d/%d, want 2/2", len(result.Events), len(result.KeysList))
	}

	messages, err := messageRepo.ListRecent(ctx, "vm-ops", 5)
	if err != nil {
		t.Fatalf("ListRecent() error = %v", err)
	}
	if len(messages) != 2 {
		t.Fatalf("messages = %d, want 2", len(messages))
	}
	values := []map[string]string{messages[0].StandardValues(), messages[1].StandardValues()}
	if values[0]["fingerprint"] != "fp-2" || values[1]["fingerprint"] != "fp-1" {
		t.Fatalf("messages not split per alert or not ordered newest first: %+v", values)
	}
	rawAlerts, ok := messages[0].Raw["alerts"].([]any)
	if !ok || len(rawAlerts) != 2 {
		t.Fatalf("message raw alerts = %#v, want original full alerts array", messages[0].Raw["alerts"])
	}
}

func TestServiceListsNamespaceMessagesByTriggeredAt(t *testing.T) {
	messageRepo := memory.NewMessageRepository()
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithMessageRepository(messageRepo),
	)
	ctx := context.Background()

	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "ops",
		Description: "测试空间",
	})
	if err != nil {
		t.Fatalf("CreateNamespace() error = %v", err)
	}

	olderTrigger := time.Date(2026, 5, 19, 8, 0, 0, 0, time.UTC)
	newerTrigger := time.Date(2026, 5, 19, 9, 0, 0, 0, time.UTC)
	laterReceive := time.Date(2026, 5, 19, 10, 0, 0, 0, time.UTC)
	earlierReceive := time.Date(2026, 5, 19, 7, 0, 0, 0, time.UTC)

	_, err = messageRepo.Save(ctx, message.Message{
		Namespace:   "ops",
		Provider:    "generic",
		ParseStatus: message.ParseSuccess,
		Event:       &alert.Event{AlertName: "OlderTrigger", StartsAt: &olderTrigger},
		Raw:         map[string]any{},
		ReceivedAt:  laterReceive,
		TriggeredAt: olderTrigger,
	})
	if err != nil {
		t.Fatalf("Save older trigger message error = %v", err)
	}
	_, err = messageRepo.Save(ctx, message.Message{
		Namespace:   "ops",
		Provider:    "generic",
		ParseStatus: message.ParseSuccess,
		Event:       &alert.Event{AlertName: "NewerTrigger", StartsAt: &newerTrigger},
		Raw:         map[string]any{},
		ReceivedAt:  earlierReceive,
		TriggeredAt: newerTrigger,
	})
	if err != nil {
		t.Fatalf("Save newer trigger message error = %v", err)
	}

	messages, err := service.ListNamespaceMessages(ctx, "ops", 5, message.TimeFieldTriggered)
	if err != nil {
		t.Fatalf("ListNamespaceMessages() error = %v", err)
	}
	if len(messages) != 2 {
		t.Fatalf("messages = %d, want 2", len(messages))
	}
	if messages[0].Event == nil || messages[0].Event.AlertName != "NewerTrigger" {
		t.Fatalf("first message = %+v, want NewerTrigger by triggered_at", messages[0].Event)
	}
}

func TestServiceListsNamespaceMessagesByEndedAt(t *testing.T) {
	messageRepo := memory.NewMessageRepository()
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithMessageRepository(messageRepo),
	)
	ctx := context.Background()

	_, err := service.CreateNamespace(ctx, namespace.Namespace{
		Name:        "ops",
		Description: "测试空间",
	})
	if err != nil {
		t.Fatalf("CreateNamespace() error = %v", err)
	}

	olderEnd := time.Date(2026, 5, 19, 8, 30, 0, 0, time.UTC)
	newerEnd := time.Date(2026, 5, 19, 9, 30, 0, 0, time.UTC)
	laterReceive := time.Date(2026, 5, 19, 10, 0, 0, 0, time.UTC)
	earlierReceive := time.Date(2026, 5, 19, 7, 0, 0, 0, time.UTC)

	_, err = messageRepo.Save(ctx, message.Message{
		Namespace:   "ops",
		Provider:    "generic",
		ParseStatus: message.ParseSuccess,
		Event:       &alert.Event{AlertName: "OlderEnd", EndsAt: &olderEnd},
		Raw:         map[string]any{},
		ReceivedAt:  laterReceive,
		EndedAt:     olderEnd,
	})
	if err != nil {
		t.Fatalf("Save older ended message error = %v", err)
	}
	_, err = messageRepo.Save(ctx, message.Message{
		Namespace:   "ops",
		Provider:    "generic",
		ParseStatus: message.ParseSuccess,
		Event:       &alert.Event{AlertName: "NewerEnd", EndsAt: &newerEnd},
		Raw:         map[string]any{},
		ReceivedAt:  earlierReceive,
		EndedAt:     newerEnd,
	})
	if err != nil {
		t.Fatalf("Save newer ended message error = %v", err)
	}

	messages, err := service.ListNamespaceMessages(ctx, "ops", 5, message.TimeFieldEnded)
	if err != nil {
		t.Fatalf("ListNamespaceMessages() error = %v", err)
	}
	if len(messages) != 2 {
		t.Fatalf("messages = %d, want 2", len(messages))
	}
	if messages[0].Event == nil || messages[0].Event.AlertName != "NewerEnd" {
		t.Fatalf("first message = %+v, want NewerEnd by ended_at", messages[0].Event)
	}
}

type recordingMessageSink struct {
	messages []message.Message
}

func (s *recordingMessageSink) WriteMessage(_ context.Context, item message.Message) error {
	s.messages = append(s.messages, item)
	return nil
}

type recordingEventReader struct {
	events []eventlog.Event
	query  eventlog.Query
}

func (r *recordingEventReader) QueryEvents(_ context.Context, query eventlog.Query) ([]eventlog.Event, error) {
	r.query = query
	return r.events, nil
}

func (r *recordingEventReader) QuerySuggestions(_ context.Context, query eventlog.SuggestionQuery) ([]string, error) {
	return []string{}, nil
}
