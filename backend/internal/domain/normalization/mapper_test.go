package normalization

import (
	"encoding/json"
	"testing"
	"time"
)

func TestMapPayloadBuildsCanonicalAlertEvent(t *testing.T) {
	payload := json.RawMessage(`{
		"alarm": {
			"name": "HighCPU",
			"state": "ALARM",
			"level": "P0",
			"start_time": "2026-05-18T09:30:00+08:00"
		},
		"message": "CPU usage is too high",
		"service": {"name": "payment"},
		"host": {"ip": "10.0.1.2"},
		"cluster": "prod-k8s",
		"links": {
			"grafana": "https://grafana.example.com/d/cpu",
			"runbook": "https://wiki.example.com/high-cpu"
		}
	}`)

	cfg := Config{
		Namespace: "payment-prod",
		Provider:  "custom",
		Mapping: map[string]string{
			"alert_name":          "$.alarm.name",
			"status":              "$.alarm.state",
			"severity":            "$.alarm.level",
			"starts_at":           "$.alarm.start_time",
			"summary":             "$.message",
			"labels.service":      "$.service.name",
			"labels.instance":     "$.host.ip",
			"labels.cluster":      "$.cluster",
			"annotations.grafana": "$.links.grafana",
			"annotations.runbook": "$.links.runbook",
		},
		ValueMaps: ValueMaps{
			Status: map[string]string{
				"ALARM": "firing",
				"OK":    "resolved",
			},
			Severity: map[string]string{
				"P0": "critical",
				"P1": "warning",
			},
		},
	}

	event, err := MapPayload(payload, cfg)
	if err != nil {
		t.Fatalf("MapPayload returned error: %v", err)
	}

	if event.Namespace != "payment-prod" {
		t.Fatalf("Namespace = %q, want payment-prod", event.Namespace)
	}
	if event.Provider != "custom" {
		t.Fatalf("Provider = %q, want custom", event.Provider)
	}
	if event.AlertName != "HighCPU" {
		t.Fatalf("AlertName = %q, want HighCPU", event.AlertName)
	}
	if event.Status != "firing" {
		t.Fatalf("Status = %q, want firing", event.Status)
	}
	if event.Severity != "critical" {
		t.Fatalf("Severity = %q, want critical", event.Severity)
	}
	if event.StartsAt == nil || event.StartsAt.Format("2006-01-02T15:04:05-07:00") != "2026-05-18T09:30:00+08:00" {
		t.Fatalf("StartsAt = %v, want parsed start time", event.StartsAt)
	}
	if event.Labels["service"] != "payment" {
		t.Fatalf("labels.service = %q, want payment", event.Labels["service"])
	}
	if event.Labels["instance"] != "10.0.1.2" {
		t.Fatalf("labels.instance = %q, want 10.0.1.2", event.Labels["instance"])
	}
	if event.Annotations["grafana"] == "" {
		t.Fatal("annotations.grafana should be populated")
	}
	if len(event.Raw) == 0 {
		t.Fatal("Raw payload should be retained")
	}
}

func TestMapPayloadRejectsMissingRequiredMapping(t *testing.T) {
	payload := json.RawMessage(`{"alarm":{"name":"HighCPU"}}`)
	cfg := Config{
		Namespace: "payment-prod",
		Provider:  "custom",
		Mapping: map[string]string{
			"alert_name": "$.alarm.name",
		},
	}

	_, err := MapPayload(payload, cfg)
	if err == nil {
		t.Fatal("MapPayload should reject missing required canonical fields")
	}
}

func TestMapPayloadUsesEventBuildRuleConstValuesAndTimeAuto(t *testing.T) {
	triggeredAt := int64(1779271950)
	payload := json.RawMessage(`{
		"rule_name": "HighCPU",
		"severity": "warning",
		"first_trigger_time": 1779271950,
		"target_ident": "host-01"
	}`)

	event, err := MapPayload(payload, Config{
		Namespace: "n9e-prod",
		Provider:  "generic",
		BuildRule: EventBuildRule{
			ID:      "nightingale-v8",
			Name:    "夜莺 v8 默认模板",
			Enabled: true,
			Status:  RuleStatusValid,
			Rules: map[string]FieldRule{
				"provider":        {Type: FieldRuleConst, Value: "nightingale"},
				"alert_name":      {Type: FieldRulePath, Path: "$.rule_name"},
				"status":          {Type: FieldRuleConst, Value: "firing"},
				"severity":        {Type: FieldRulePath, Path: "$.severity"},
				"starts_at":       {Type: FieldRulePath, Path: "$.first_trigger_time", Transform: TransformTimeAuto},
				"labels.instance": {Type: FieldRulePath, Path: "$.target_ident"},
			},
		},
	})
	if err != nil {
		t.Fatalf("MapPayload returned error: %v", err)
	}

	if event.Provider != "nightingale" {
		t.Fatalf("Provider = %q, want fixed nightingale", event.Provider)
	}
	if event.AlertName != "HighCPU" || event.Status != "firing" || event.Severity != "warning" {
		t.Fatalf("standard fields = %q/%q/%q", event.AlertName, event.Status, event.Severity)
	}
	wantStart := time.Unix(triggeredAt, 0).UTC()
	if event.StartsAt == nil || !event.StartsAt.Equal(wantStart) {
		t.Fatalf("StartsAt = %v, want %v", event.StartsAt, wantStart)
	}
	if event.Labels["instance"] != "host-01" {
		t.Fatalf("labels.instance = %q, want host-01", event.Labels["instance"])
	}
}

func TestMapPayloadUsesSelectedSystemFieldRuleValue(t *testing.T) {
	payload := json.RawMessage(`{
		"rule_name": "HighCPU",
		"severity": "warning"
	}`)

	event, err := MapPayload(payload, Config{
		Namespace: "n9e-prod",
		Provider:  "nightingale",
		BuildRule: EventBuildRule{
			ID:      "system-context",
			Name:    "系统上下文模板",
			Enabled: true,
			Status:  RuleStatusValid,
			Rules: map[string]FieldRule{
				"namespace":  {Type: FieldRuleSystem, Value: "namespace"},
				"provider":   {Type: FieldRuleSystem, Value: "provider"},
				"alert_name": {Type: FieldRulePath, Path: "$.rule_name"},
				"status":     {Type: FieldRuleConst, Value: "firing"},
				"severity":   {Type: FieldRulePath, Path: "$.severity"},
				"source":     {Type: FieldRuleSystem, Value: "namespace"},
			},
		},
	})
	if err != nil {
		t.Fatalf("MapPayload returned error: %v", err)
	}

	if event.Namespace != "n9e-prod" {
		t.Fatalf("Namespace = %q, want n9e-prod", event.Namespace)
	}
	if event.Provider != "nightingale" {
		t.Fatalf("Provider = %q, want nightingale", event.Provider)
	}
	if event.Source != "n9e-prod" {
		t.Fatalf("Source = %q, want selected namespace system field", event.Source)
	}
}

func TestMapPayloadSupportsAlertmanagerArrayPathsAndMetadata(t *testing.T) {
	payload := json.RawMessage(`{
		"receiver": "alertflow",
		"externalURL": "http://192.168.210.108:9093",
		"groupKey": "{}:{alertname=\"NodeExporterDown\"}",
		"truncatedAlerts": 0,
		"alerts": [
			{
				"annotations": {
					"description": "节点 119.3.159.145:9100 的 node_exporter 已经掉线超过1分钟，请检查服务状态",
					"summary": "Node Exporter is down on 119.3.159.145:9100"
				},
				"endsAt": "0001-01-01T00:00:00Z",
				"fingerprint": "a0a3094749b61237",
				"generatorURL": "http://victoria.example/vmalert/alert",
				"labels": {
					"alertname": "NodeExporterDown",
					"env": "prod",
					"idc": "prod-nantong",
					"instance": "119.3.159.145:9100",
					"job": "node",
					"service_name": "node_exporter",
					"severity": "critical"
				},
				"startsAt": "2026-05-18T18:05:00+08:00",
				"status": "firing"
			}
		]
	}`)

	event, err := MapPayload(payload, Config{
		Namespace: "vm-ops",
		Provider:  "alertmanager",
		Mapping: map[string]string{
			"alert_name":              "$.alerts[0].labels.alertname",
			"status":                  "$.alerts[0].status",
			"severity":                "$.alerts[0].labels.severity",
			"starts_at":               "$.alerts[0].startsAt",
			"ends_at":                 "$.alerts[0].endsAt",
			"fingerprint":             "$.alerts[0].fingerprint",
			"generator_url":           "$.alerts[0].generatorURL",
			"summary":                 "$.alerts[0].annotations.summary",
			"description":             "$.alerts[0].annotations.description",
			"labels.instance":         "$.alerts[0].labels.instance",
			"labels.service_name":     "$.alerts[0].labels.service_name",
			"source.receiver":         "$.receiver",
			"source.external_url":     "$.externalURL",
			"source.group_key":        "$.groupKey",
			"source.truncated_alerts": "$.truncatedAlerts",
		},
	})
	if err != nil {
		t.Fatalf("MapPayload returned error: %v", err)
	}

	if event.AlertName != "NodeExporterDown" {
		t.Fatalf("AlertName = %q, want NodeExporterDown", event.AlertName)
	}
	if event.EndsAt != nil {
		t.Fatalf("EndsAt = %v, want nil for Alertmanager zero time", event.EndsAt)
	}
	if event.Fingerprint != "a0a3094749b61237" {
		t.Fatalf("Fingerprint = %q", event.Fingerprint)
	}
	if event.GeneratorURL == "" {
		t.Fatal("GeneratorURL should be populated")
	}
	if event.Labels["service_name"] != "node_exporter" {
		t.Fatalf("labels.service_name = %q", event.Labels["service_name"])
	}
	if event.SourceMetadata["receiver"] != "alertflow" || event.SourceMetadata["truncated_alerts"] != "0" {
		t.Fatalf("SourceMetadata = %+v", event.SourceMetadata)
	}
}

func TestMapPayloadEventsSplitsConfiguredArrayPath(t *testing.T) {
	payload := json.RawMessage(`{
		"receiver": "alertflow",
		"groupKey": "{}:{alertname=\"NodeExporterDown\"}",
		"alerts": [
			{
				"annotations": {
					"summary": "node exporter down on 10.0.1.1"
				},
				"fingerprint": "fp-1",
				"labels": {
					"alertname": "NodeExporterDown",
					"instance": "10.0.1.1:9100",
					"severity": "critical"
				},
				"status": "firing"
			},
			{
				"annotations": {
					"summary": "node exporter down on 10.0.1.2"
				},
				"fingerprint": "fp-2",
				"labels": {
					"alertname": "NodeExporterDown",
					"instance": "10.0.1.2:9100",
					"severity": "critical"
				},
				"status": "firing"
			}
		]
	}`)

	events, err := MapPayloadEvents(payload, Config{
		Namespace: "vm-ops",
		Provider:  "alertmanager",
		ArrayPath: "$.alerts",
		Mapping: map[string]string{
			"alert_name":      "$.labels.alertname",
			"status":          "$.status",
			"severity":        "$.labels.severity",
			"fingerprint":     "$.fingerprint",
			"summary":         "$.annotations.summary",
			"labels.instance": "$.labels.instance",
		},
	})
	if err != nil {
		t.Fatalf("MapPayloadEvents returned error: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("events = %d, want 2", len(events))
	}
	if events[0].Fingerprint != "fp-1" || events[0].Labels["instance"] != "10.0.1.1:9100" {
		t.Fatalf("first event = %+v", events[0])
	}
	if events[1].Fingerprint != "fp-2" || events[1].Labels["instance"] != "10.0.1.2:9100" {
		t.Fatalf("second event = %+v", events[1])
	}
	if events[0].Summary != "node exporter down on 10.0.1.1" || events[1].Summary != "node exporter down on 10.0.1.2" {
		t.Fatalf("summaries = %q / %q", events[0].Summary, events[1].Summary)
	}
}
