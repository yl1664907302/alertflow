package namespace

import (
	"testing"

	"github.com/yl1664907302/alertflow/backend/internal/domain/keys"
	"github.com/yl1664907302/alertflow/backend/internal/domain/normalization"
)

func TestNamespaceValidateRejectsRouteUnsafeName(t *testing.T) {
	item := Namespace{Name: "payment/prod", Provider: "custom"}

	err := item.Validate()

	if err == nil {
		t.Fatal("Validate() error = nil, want route-safe name error")
	}
}

func TestNamespaceValidateRejectsRouteUnsafeProvider(t *testing.T) {
	item := Namespace{Name: "payment-prod", Provider: "alert manager"}

	err := item.Validate()

	if err == nil {
		t.Fatal("Validate() error = nil, want route-safe provider error")
	}
}

func TestNamespaceWithDefaultsFillsDisplayNameAndProvider(t *testing.T) {
	item := Namespace{Name: "payment-prod"}.WithDefaults()

	if item.DisplayName != "payment-prod" {
		t.Fatalf("DisplayName = %q", item.DisplayName)
	}
	if item.Provider != "generic" {
		t.Fatalf("Provider = %q", item.Provider)
	}
}

func TestNamespaceWithDefaultsRepairsRuleKeyTemplateForRuleFields(t *testing.T) {
	item := Namespace{
		Name: "test01",
		KeyTemplates: keys.Templates{
			Dedup: "{{ namespace }}|{{ alert_name }}|{{ labels.instance }}",
			Group: "{{ namespace }}|{{ alert_name }}|{{ severity }}",
			Storm: "{{ namespace }}|{{ alert_name }}",
		},
		EventBuildRules: []normalization.EventBuildRule{{
			ID:      "rule-1",
			Name:    "规则 1",
			Enabled: true,
			Rules: map[string]normalization.FieldRule{
				"namespace":   {Type: normalization.FieldRuleSystem, Value: "namespace"},
				"provider":    {Type: normalization.FieldRuleConst, Value: "generic"},
				"alert_name":  {Type: normalization.FieldRulePath, Path: "$.labels.alertname"},
				"status":      {Type: normalization.FieldRulePath, Path: "$.status"},
				"severity":    {Type: normalization.FieldRulePath, Path: "$.labels.severity"},
				"fingerprint": {Type: normalization.FieldRulePath, Path: "$.fingerprint"},
			},
		}},
	}.WithDefaults()

	if got := item.EventBuildRules[0].KeyTemplates.Dedup; got != "{{ namespace }}|{{ fingerprint }}" {
		t.Fatalf("Dedup template = %q", got)
	}
}

func TestNamespaceWithDefaultsPreservesValidRuleKeyTemplate(t *testing.T) {
	item := Namespace{
		Name: "test01",
		EventBuildRules: []normalization.EventBuildRule{{
			ID:      "rule-1",
			Name:    "规则 1",
			Enabled: true,
			KeyTemplates: keys.Templates{
				Dedup: "{{ namespace }}|{{ alert_name }}|{{ severity }}",
			},
			Rules: map[string]normalization.FieldRule{
				"namespace":  {Type: normalization.FieldRuleSystem, Value: "namespace"},
				"provider":   {Type: normalization.FieldRuleConst, Value: "generic"},
				"alert_name": {Type: normalization.FieldRulePath, Path: "$.labels.alertname"},
				"status":     {Type: normalization.FieldRulePath, Path: "$.status"},
				"severity":   {Type: normalization.FieldRulePath, Path: "$.labels.severity"},
			},
		}},
	}.WithDefaults()

	if got := item.EventBuildRules[0].KeyTemplates.Dedup; got != "{{ namespace }}|{{ alert_name }}|{{ severity }}" {
		t.Fatalf("Dedup template = %q", got)
	}
}
