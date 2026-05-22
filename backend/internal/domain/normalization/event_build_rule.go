package normalization

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/yl1664907302/alertflow/backend/internal/domain/keys"
)

const (
	FieldRulePath   = "path"
	FieldRuleConst  = "const"
	FieldRuleSystem = "system"

	RuleStatusValid   = "valid"
	RuleStatusInvalid = "invalid"

	TransformTimeAuto = "time_auto"
)

var requiredBuildRuleFields = []string{"namespace", "provider", "alert_name", "status", "severity"}

type FieldRule struct {
	Type      string `json:"type"`
	Path      string `json:"path,omitempty"`
	Value     string `json:"value,omitempty"`
	Transform string `json:"transform,omitempty"`
}

type EventBuildRule struct {
	ID                string               `json:"id"`
	Name              string               `json:"name"`
	Enabled           bool                 `json:"enabled"`
	Status            string               `json:"status"`
	ArrayPath         string               `json:"array_path"`
	Rules             map[string]FieldRule `json:"rules"`
	KeyTemplates      keys.Templates       `json:"key_templates,omitempty"`
	FieldSnapshotHash string               `json:"field_snapshot_hash,omitempty"`
	LastCheckedAt     string               `json:"last_checked_at,omitempty"`
}

type FieldSnapshotEntry struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
}

func NewLegacyEventBuildRule(provider string, arrayPath string, mapping map[string]string) EventBuildRule {
	rules := map[string]FieldRule{
		"namespace": {Type: FieldRuleSystem, Value: "namespace"},
		"provider":  {Type: FieldRuleConst, Value: provider},
	}
	for target, path := range mapping {
		if strings.TrimSpace(path) == "" {
			continue
		}
		rules[target] = FieldRule{Type: FieldRulePath, Path: path}
	}
	return EventBuildRule{
		ID:        "default",
		Name:      "默认生成规则",
		Enabled:   len(mapping) > 0,
		Status:    statusForRules(rules),
		ArrayPath: arrayPath,
		Rules:     rules,
	}
}

func NormalizeEventBuildRules(provider string, arrayPath string, mapping map[string]string, rules []EventBuildRule) []EventBuildRule {
	if len(rules) == 0 {
		return []EventBuildRule{NewLegacyEventBuildRule(provider, arrayPath, mapping)}
	}
	normalized := make([]EventBuildRule, 0, len(rules))
	for index, rule := range rules {
		if rule.ID == "" {
			rule.ID = fmt.Sprintf("rule-%d", index+1)
		}
		if rule.Name == "" {
			rule.Name = "标准事件生成规则"
		}
		if rule.Rules == nil {
			rule.Rules = map[string]FieldRule{}
		}
		if _, exists := rule.Rules["namespace"]; !exists {
			rule.Rules["namespace"] = FieldRule{Type: FieldRuleSystem, Value: "namespace"}
		}
		if _, exists := rule.Rules["provider"]; !exists && provider != "" {
			rule.Rules["provider"] = FieldRule{Type: FieldRuleConst, Value: provider}
		}
		if rule.Status != RuleStatusValid && rule.Status != RuleStatusInvalid {
			rule.Status = statusForRules(rule.Rules)
		}
		normalized = append(normalized, rule)
	}
	return normalized
}

func ActiveEventBuildRule(rules []EventBuildRule) (EventBuildRule, bool) {
	for _, rule := range rules {
		if rule.Enabled {
			return rule, true
		}
	}
	return EventBuildRule{}, false
}

func MappingFromBuildRule(rule EventBuildRule) map[string]string {
	mapping := map[string]string{}
	for target, fieldRule := range rule.Rules {
		if fieldRule.Type == FieldRulePath && fieldRule.Path != "" {
			mapping[target] = fieldRule.Path
		}
	}
	return mapping
}

func ValidateEventBuildRules(rules []EventBuildRule) error {
	enabledCount := 0
	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}
		enabledCount++
		if rule.Status == RuleStatusInvalid {
			return fmt.Errorf("invalid event build rule cannot be enabled: %s", rule.ID)
		}
		if err := validateRequiredBuildFields(rule.Rules); err != nil {
			return fmt.Errorf("event build rule %s: %w", rule.ID, err)
		}
	}
	if enabledCount > 1 {
		return fmt.Errorf("已有启用规则无法启用")
	}
	return nil
}

func BuildFieldSnapshot(raw map[string]any, arrayPath string) []FieldSnapshotEntry {
	value := any(raw)
	if arrayPath != "" {
		if next, ok := extractValue(raw, arrayPath); ok {
			value = next
		}
	}
	if items, ok := value.([]any); ok && len(items) > 0 {
		value = items[0]
	}
	if item, ok := value.(map[string]any); ok {
		raw = item
	}

	var entries []FieldSnapshotEntry
	var walk func(any, string, int)
	walk = func(value any, path string, depth int) {
		if depth > 8 || path == "$" {
			return
		}
		entries = append(entries, FieldSnapshotEntry{Path: path, Kind: valueKind(value)})
		switch typed := value.(type) {
		case []any:
			if len(typed) > 0 {
				walk(typed[0], path+"[0]", depth+1)
			}
		case map[string]any:
			keys := make([]string, 0, len(typed))
			for key := range typed {
				if isSimpleJSONPathKey(key) {
					keys = append(keys, key)
				}
			}
			sort.Strings(keys)
			for _, key := range keys {
				walk(typed[key], path+"."+key, depth+1)
			}
		}
	}
	keys := make([]string, 0, len(raw))
	for key := range raw {
		if isSimpleJSONPathKey(key) {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		walk(raw[key], "$."+key, 1)
	}
	return entries
}

func HashFieldSnapshot(entries []FieldSnapshotEntry) string {
	payload, err := json.Marshal(entries)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(payload)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func RefreshEventBuildRuleStatuses(rules []EventBuildRule, raw map[string]any, now time.Time) []EventBuildRule {
	next := make([]EventBuildRule, 0, len(rules))
	for _, rule := range rules {
		snapshotHash := HashFieldSnapshot(BuildFieldSnapshot(raw, rule.ArrayPath))
		rule.LastCheckedAt = now.UTC().Format(time.RFC3339)
		if rule.FieldSnapshotHash == "" {
			rule.FieldSnapshotHash = snapshotHash
			if rule.Status != RuleStatusValid && rule.Status != RuleStatusInvalid {
				rule.Status = statusForRules(rule.Rules)
			}
		} else if snapshotHash != "" && snapshotHash != rule.FieldSnapshotHash {
			rule.Status = RuleStatusInvalid
			rule.Enabled = false
		}
		next = append(next, rule)
	}
	return next
}

func validateRequiredBuildFields(rules map[string]FieldRule) error {
	for _, field := range requiredBuildRuleFields {
		rule, exists := rules[field]
		if !exists || !rule.IsConfigured() {
			return fmt.Errorf("required field %s must use path, const, or system source", field)
		}
	}
	return nil
}

func (r FieldRule) IsConfigured() bool {
	switch r.Type {
	case FieldRulePath:
		return strings.TrimSpace(r.Path) != ""
	case FieldRuleConst:
		return strings.TrimSpace(r.Value) != ""
	case FieldRuleSystem:
		return true
	default:
		return false
	}
}

func statusForRules(rules map[string]FieldRule) string {
	if err := validateRequiredBuildFields(rules); err != nil {
		return RuleStatusInvalid
	}
	return RuleStatusValid
}

func resolveFieldRule(raw map[string]any, cfg Config, target string, rule FieldRule) (string, bool, error) {
	switch rule.Type {
	case FieldRuleConst:
		return rule.Value, rule.Value != "", nil
	case FieldRuleSystem:
		source := strings.TrimSpace(rule.Value)
		if source == "" {
			source = target
		}
		switch source {
		case "namespace":
			return cfg.Namespace, cfg.Namespace != "", nil
		case "provider":
			return cfg.Provider, cfg.Provider != "", nil
		default:
			return "", false, nil
		}
	case FieldRulePath:
		value, ok := extractValue(raw, rule.Path)
		if !ok {
			return "", false, nil
		}
		if rule.Transform == TransformTimeAuto {
			normalized, ok := normalizeTimeAuto(value)
			return normalized, ok, nil
		}
		return stringifyValue(value)
	default:
		return "", false, fmt.Errorf("unsupported field rule type %q for %s", rule.Type, target)
	}
}

func stringifyValue(value any) (string, bool, error) {
	switch v := value.(type) {
	case string:
		return v, true, nil
	case float64:
		if v == float64(int64(v)) {
			return strconv.FormatInt(int64(v), 10), true, nil
		}
		return strconv.FormatFloat(v, 'f', -1, 64), true, nil
	case bool:
		return strconv.FormatBool(v), true, nil
	case nil:
		return "", false, nil
	default:
		return "", false, nil
	}
}

func normalizeTimeAuto(value any) (string, bool) {
	switch v := value.(type) {
	case string:
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			return parsed.UTC().Format(time.RFC3339), true
		}
		if seconds, err := strconv.ParseInt(v, 10, 64); err == nil {
			return unixTimeString(seconds), true
		}
	case float64:
		return unixTimeString(int64(v)), true
	case int64:
		return unixTimeString(v), true
	case int:
		return unixTimeString(int64(v)), true
	}
	return "", false
}

func unixTimeString(value int64) string {
	if value > 9999999999 {
		return time.UnixMilli(value).UTC().Format(time.RFC3339)
	}
	return time.Unix(value, 0).UTC().Format(time.RFC3339)
}

func isSimpleJSONPathKey(key string) bool {
	if key == "" {
		return false
	}
	for index, r := range key {
		if index == 0 {
			if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || r == '_' {
				continue
			}
			return false
		}
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			continue
		}
		return false
	}
	return true
}

func valueKind(value any) string {
	switch value.(type) {
	case []any:
		return "array"
	case map[string]any:
		return "object"
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64, int, int64:
		return "number"
	default:
		return "string"
	}
}
