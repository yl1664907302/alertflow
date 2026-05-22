package alert

import "time"

type Event struct {
	Namespace      string            `json:"namespace"`
	Provider       string            `json:"provider"`
	Source         string            `json:"source,omitempty"`
	EventKind      string            `json:"event_kind,omitempty"`
	AlertName      string            `json:"alert_name"`
	Status         string            `json:"status"`
	Severity       string            `json:"severity"`
	StartsAt       *time.Time        `json:"starts_at,omitempty"`
	EndsAt         *time.Time        `json:"ends_at,omitempty"`
	Fingerprint    string            `json:"fingerprint,omitempty"`
	GeneratorURL   string            `json:"generator_url,omitempty"`
	Summary        string            `json:"summary,omitempty"`
	Description    string            `json:"description,omitempty"`
	Labels         map[string]string `json:"labels"`
	Annotations    map[string]string `json:"annotations"`
	SourceMetadata map[string]string `json:"source_metadata,omitempty"`
	Custom         map[string]string `json:"custom,omitempty"`
	Raw            map[string]any    `json:"raw"`
}
