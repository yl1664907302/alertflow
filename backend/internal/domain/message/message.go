package message

import (
	"fmt"
	"strings"
	"time"

	"github.com/yl1664907302/alertflow/backend/internal/domain/alert"
)

const (
	ParseSuccess = "success"
	ParseFailed  = "failed"

	DedupFirst     = "first"
	DedupDuplicate = "duplicate"
	DedupResolved  = "resolved"

	TimeFieldReceived  = "received_at"
	TimeFieldTriggered = "triggered_at"
	TimeFieldEnded     = "ended_at"
)

type Message struct {
	ID                 int64          `json:"id"`
	Namespace          string         `json:"namespace"`
	Provider           string         `json:"provider"`
	ParseStatus        string         `json:"parse_status"`
	ErrorMessage       string         `json:"error_message,omitempty"`
	EventBuildRuleID   string         `json:"event_build_rule_id,omitempty"`
	EventBuildRuleName string         `json:"event_build_rule_name,omitempty"`
	DedupKey           string         `json:"dedup_key,omitempty"`
	GroupKey           string         `json:"group_key,omitempty"`
	StormKey           string         `json:"storm_key,omitempty"`
	DedupStatus        string         `json:"dedup_status,omitempty"`
	DuplicateCount     int            `json:"duplicate_count,omitempty"`
	Event              *alert.Event   `json:"event,omitempty"`
	Raw                map[string]any `json:"raw"`
	ReceivedAt         time.Time      `json:"received_at"`
	TriggeredAt        time.Time      `json:"triggered_at,omitempty"`
	EndedAt            time.Time      `json:"ended_at,omitempty"`
}

type Stats struct {
	Received int
	Failed   int
}

type NamespaceSummary struct {
	Namespace      string
	Total          int
	Success        int
	Failed         int
	Firing         int
	Resolved       int
	LastReceivedAt time.Time
}

func NewSuccess(namespaceName string, provider string, event alert.Event, raw map[string]any) Message {
	triggeredAt := time.Time{}
	if event.StartsAt != nil {
		triggeredAt = *event.StartsAt
	}
	endedAt := time.Time{}
	if event.EndsAt != nil {
		endedAt = *event.EndsAt
	}
	return Message{
		Namespace:   namespaceName,
		Provider:    provider,
		ParseStatus: ParseSuccess,
		Event:       &event,
		Raw:         raw,
		ReceivedAt:  time.Now().UTC(),
		TriggeredAt: triggeredAt,
		EndedAt:     endedAt,
	}
}

func NewFailed(namespaceName string, provider string, err error, raw map[string]any) Message {
	return Message{
		Namespace:    namespaceName,
		Provider:     provider,
		ParseStatus:  ParseFailed,
		ErrorMessage: errorString(err),
		Raw:          raw,
		ReceivedAt:   time.Now().UTC(),
	}
}

func (m Message) WithEventBuildRule(id string, name string) Message {
	m.EventBuildRuleID = id
	m.EventBuildRuleName = name
	return m
}

func (m Message) WithEventKeys(dedupKey string, groupKey string, stormKey string) Message {
	m.DedupKey = dedupKey
	m.GroupKey = groupKey
	m.StormKey = stormKey
	return m
}

func (m Message) WithDedupMark(status string, duplicateCount int) Message {
	m.DedupStatus = status
	m.DuplicateCount = duplicateCount
	return m
}

func NormalizeTimeField(value string) string {
	if value == TimeFieldTriggered {
		return TimeFieldTriggered
	}
	if value == TimeFieldEnded {
		return TimeFieldEnded
	}
	return TimeFieldReceived
}

func (m Message) TimeForField(field string) time.Time {
	switch NormalizeTimeField(field) {
	case TimeFieldTriggered:
		if !m.TriggeredAt.IsZero() {
			return m.TriggeredAt
		}
		if m.Event != nil && m.Event.StartsAt != nil {
			return *m.Event.StartsAt
		}
	case TimeFieldEnded:
		if !m.EndedAt.IsZero() {
			return m.EndedAt
		}
		if m.Event != nil && m.Event.EndsAt != nil {
			return *m.Event.EndsAt
		}
	}
	return m.ReceivedAt
}

func (m Message) StandardValues() map[string]string {
	values := map[string]string{}
	if m.Event == nil {
		return values
	}
	event := *m.Event
	set(values, "alert_name", event.AlertName)
	set(values, "status", event.Status)
	set(values, "severity", event.Severity)
	set(values, "source", event.Source)
	set(values, "event_kind", event.EventKind)
	set(values, "summary", event.Summary)
	set(values, "description", event.Description)
	set(values, "fingerprint", event.Fingerprint)
	set(values, "generator_url", event.GeneratorURL)
	if event.StartsAt != nil {
		set(values, "starts_at", event.StartsAt.Format(time.RFC3339))
	}
	if event.EndsAt != nil {
		set(values, "ends_at", event.EndsAt.Format(time.RFC3339))
	}
	for key, value := range event.Labels {
		set(values, "labels."+key, value)
	}
	for key, value := range event.Annotations {
		set(values, "annotations."+key, value)
	}
	for key, value := range event.SourceMetadata {
		set(values, "source."+key, value)
	}
	for key, value := range event.Custom {
		set(values, "custom."+key, value)
	}
	return values
}

func set(values map[string]string, key string, value string) {
	if value != "" {
		values[key] = value
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(err))
}
