package normalization

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/yl1664907302/alertflow/backend/internal/domain/alert"
)

type Config struct {
	Namespace string            `json:"namespace"`
	Provider  string            `json:"provider"`
	ArrayPath string            `json:"array_path"`
	Mapping   map[string]string `json:"mapping"`
	BuildRule EventBuildRule    `json:"build_rule"`
	ValueMaps ValueMaps         `json:"value_maps"`
}

type ValueMaps struct {
	Status   map[string]string `json:"status"`
	Severity map[string]string `json:"severity"`
}

func MapPayload(payload json.RawMessage, cfg Config) (alert.Event, error) {
	var raw map[string]any
	if err := json.Unmarshal(payload, &raw); err != nil {
		return alert.Event{}, fmt.Errorf("decode payload: %w", err)
	}

	event := alert.Event{
		Namespace:      cfg.Namespace,
		Provider:       cfg.Provider,
		Labels:         map[string]string{},
		Annotations:    map[string]string{},
		SourceMetadata: map[string]string{},
		Custom:         map[string]string{},
		Raw:            raw,
	}

	if len(cfg.BuildRule.Rules) > 0 {
		for target, rule := range cfg.BuildRule.Rules {
			value, ok, err := resolveFieldRule(raw, cfg, target, rule)
			if err != nil {
				return alert.Event{}, err
			}
			if !ok {
				continue
			}
			assign(&event, target, value)
		}
	} else {
		for target, path := range cfg.Mapping {
			value, ok := extractString(raw, path)
			if !ok {
				continue
			}
			assign(&event, target, value)
		}
	}

	event.Status = normalize(event.Status, cfg.ValueMaps.Status)
	event.Severity = normalize(event.Severity, cfg.ValueMaps.Severity)

	if err := validateRequired(event); err != nil {
		return alert.Event{}, describeBuildRuleValidationError(err, cfg.BuildRule)
	}

	return event, nil
}

func MapPayloadEvents(payload json.RawMessage, cfg Config) ([]alert.Event, error) {
	if cfg.ArrayPath == "" {
		event, err := MapPayload(payload, cfg)
		if err != nil {
			return nil, err
		}
		return []alert.Event{event}, nil
	}

	var raw map[string]any
	if err := json.Unmarshal(payload, &raw); err != nil {
		return nil, fmt.Errorf("decode payload: %w", err)
	}
	value, ok := extractValue(raw, cfg.ArrayPath)
	if !ok {
		return nil, fmt.Errorf("array path not found: %s", cfg.ArrayPath)
	}
	items, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("array path must point to an array: %s", cfg.ArrayPath)
	}

	events := make([]alert.Event, 0, len(items))
	itemConfig := cfg
	itemConfig.ArrayPath = ""
	for index, item := range items {
		itemObject, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("array path %s item %d must be an object", cfg.ArrayPath, index)
		}
		itemPayload, err := json.Marshal(itemObject)
		if err != nil {
			return nil, fmt.Errorf("marshal array item %d: %w", index, err)
		}
		event, err := MapPayload(itemPayload, itemConfig)
		if err != nil {
			return nil, fmt.Errorf("map array item %d: %w", index, err)
		}
		events = append(events, event)
	}
	return events, nil
}

func extractString(raw map[string]any, path string) (string, bool) {
	cur, ok := extractValue(raw, path)
	if !ok {
		return "", false
	}
	switch v := cur.(type) {
	case string:
		return v, true
	case float64, bool:
		return fmt.Sprint(v), true
	default:
		return "", false
	}
}

func extractValue(raw map[string]any, path string) (any, bool) {
	if !strings.HasPrefix(path, "$.") {
		return nil, false
	}
	parts := strings.Split(strings.TrimPrefix(path, "$."), ".")
	var cur any = raw
	for _, part := range parts {
		next, ok := extractPathSegment(cur, part)
		if !ok {
			return nil, false
		}
		cur = next
	}
	return cur, true
}

func extractPathSegment(cur any, part string) (any, bool) {
	key := part
	arrayIndex := -1
	if strings.HasSuffix(part, "]") {
		open := strings.LastIndex(part, "[")
		if open >= 0 {
			key = part[:open]
			indexText := strings.TrimSuffix(part[open+1:], "]")
			if indexText == "" {
				arrayIndex = 0
			} else {
				index, err := strconv.Atoi(indexText)
				if err != nil || index < 0 {
					return nil, false
				}
				arrayIndex = index
			}
		}
	}
	if key != "" {
		obj, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		next, ok := obj[key]
		if !ok {
			return nil, false
		}
		cur = next
	}
	if arrayIndex >= 0 {
		items, ok := cur.([]any)
		if !ok || arrayIndex >= len(items) {
			return nil, false
		}
		cur = items[arrayIndex]
	}
	return cur, true
}

func assign(event *alert.Event, target string, value string) {
	switch target {
	case "namespace":
		event.Namespace = value
	case "provider":
		event.Provider = value
	case "source":
		event.Source = value
	case "event_kind":
		event.EventKind = value
	case "alert_name":
		event.AlertName = value
	case "status":
		event.Status = value
	case "severity":
		event.Severity = value
	case "starts_at":
		event.StartsAt = parseTime(value)
	case "ends_at":
		event.EndsAt = parseTime(value)
	case "fingerprint":
		event.Fingerprint = value
	case "generator_url":
		event.GeneratorURL = value
	case "summary":
		event.Summary = value
	case "description":
		event.Description = value
	default:
		assignMapField(event, target, value)
	}
}

func assignMapField(event *alert.Event, target string, value string) {
	switch {
	case strings.HasPrefix(target, "labels."):
		event.Labels[strings.TrimPrefix(target, "labels.")] = value
	case strings.HasPrefix(target, "annotations."):
		event.Annotations[strings.TrimPrefix(target, "annotations.")] = value
	case strings.HasPrefix(target, "source."):
		event.SourceMetadata[strings.TrimPrefix(target, "source.")] = value
	case strings.HasPrefix(target, "custom."):
		event.Custom[strings.TrimPrefix(target, "custom.")] = value
	}
}

func normalize(value string, mapping map[string]string) string {
	if mapped, ok := mapping[value]; ok {
		return mapped
	}
	return value
}

func parseTime(value string) *time.Time {
	if value == "" {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil
	}
	if parsed.IsZero() || parsed.Year() == 1 {
		return nil
	}
	return &parsed
}

func validateRequired(event alert.Event) error {
	missing := []string{}
	if event.Namespace == "" {
		missing = append(missing, "namespace")
	}
	if event.Provider == "" {
		missing = append(missing, "provider")
	}
	if event.AlertName == "" {
		missing = append(missing, "alert_name")
	}
	if event.Status == "" {
		missing = append(missing, "status")
	}
	if event.Severity == "" {
		missing = append(missing, "severity")
	}
	if len(missing) > 0 {
		return missingRequiredFieldsError{fields: missing}
	}
	return nil
}

type missingRequiredFieldsError struct {
	fields []string
}

func (e missingRequiredFieldsError) Error() string {
	return fmt.Sprintf("missing required fields: %s", strings.Join(e.fields, ", "))
}

func describeBuildRuleValidationError(err error, rule EventBuildRule) error {
	missing, ok := err.(missingRequiredFieldsError)
	if !ok || len(rule.Rules) == 0 {
		return err
	}
	details := make([]string, 0, len(missing.fields))
	for _, field := range missing.fields {
		fieldRule, exists := rule.Rules[field]
		if !exists {
			details = append(details, field)
			continue
		}
		switch fieldRule.Type {
		case FieldRulePath:
			details = append(details, fmt.Sprintf("%s(%s)", field, fieldRule.Path))
		case FieldRuleConst:
			details = append(details, fmt.Sprintf("%s(const:%s)", field, fieldRule.Value))
		case FieldRuleSystem:
			source := fieldRule.Value
			if source == "" {
				source = field
			}
			details = append(details, fmt.Sprintf("%s(system:%s)", field, source))
		default:
			details = append(details, field)
		}
	}
	ruleName := rule.Name
	if ruleName == "" {
		ruleName = rule.ID
	}
	if ruleName == "" {
		return fmt.Errorf("missing required fields: %s", strings.Join(details, ", "))
	}
	if rule.ID == "" || rule.ID == ruleName {
		return fmt.Errorf("event build rule %q missing required fields: %s", ruleName, strings.Join(details, ", "))
	}
	return fmt.Errorf("event build rule %q (%s) missing required fields: %s", ruleName, rule.ID, strings.Join(details, ", "))
}
