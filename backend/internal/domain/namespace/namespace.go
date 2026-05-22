package namespace

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/yl1664907302/alertflow/backend/internal/domain/keys"
	"github.com/yl1664907302/alertflow/backend/internal/domain/normalization"
)

var routeKeyPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
var keyTemplatePlaceholderPattern = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_.]+)\s*\}\}`)

type Namespace struct {
	Name            string                         `json:"name"`
	DisplayName     string                         `json:"display_name"`
	Description     string                         `json:"description"`
	Provider        string                         `json:"provider"`
	Enabled         bool                           `json:"enabled"`
	ArrayPath       string                         `json:"array_path"`
	Mapping         map[string]string              `json:"mapping"`
	EventBuildRules []normalization.EventBuildRule `json:"event_build_rules"`
	ValueMaps       normalization.ValueMaps        `json:"value_maps"`
	KeyTemplates    keys.Templates                 `json:"key_templates"`
	DedupPolicy     DedupPolicy                    `json:"dedup_policy"`
}

const defaultProvider = "generic"

const (
	defaultDedupWindowSeconds = 600
	minDedupWindowSeconds     = 1
	maxDedupWindowSeconds     = 86400
)

type DedupPolicy struct {
	Enabled         bool `json:"enabled"`
	WindowSeconds   int  `json:"window_seconds"`
	ResetOnResolved bool `json:"reset_on_resolved"`
}

func (n Namespace) WithDefaults() Namespace {
	if n.DisplayName == "" {
		n.DisplayName = n.Name
	}
	if n.Provider == "" {
		n.Provider = defaultProvider
	}
	if n.Mapping == nil {
		n.Mapping = map[string]string{}
	}
	n.EventBuildRules = normalization.NormalizeEventBuildRules(n.Provider, n.ArrayPath, n.Mapping, n.EventBuildRules)
	if active, ok := normalization.ActiveEventBuildRule(n.EventBuildRules); ok {
		n.ArrayPath = active.ArrayPath
		n.Mapping = normalization.MappingFromBuildRule(active)
	}
	if n.KeyTemplates.Dedup == "" {
		n.KeyTemplates.Dedup = "{{ namespace }}|{{ alert_name }}|{{ labels.instance }}"
	}
	if n.KeyTemplates.Group == "" {
		n.KeyTemplates.Group = "{{ namespace }}|{{ alert_name }}|{{ severity }}"
	}
	if n.KeyTemplates.Storm == "" {
		n.KeyTemplates.Storm = "{{ namespace }}|{{ alert_name }}"
	}
	n.EventBuildRules = withRuleKeyTemplateDefaults(n.EventBuildRules, n.KeyTemplates)
	n.DedupPolicy = n.DedupPolicy.WithDefaults()
	return n
}

func withRuleKeyTemplateDefaults(rules []normalization.EventBuildRule, fallback keys.Templates) []normalization.EventBuildRule {
	next := make([]normalization.EventBuildRule, len(rules))
	for index, rule := range rules {
		rule.KeyTemplates = keyTemplatesWithFallback(rule, fallback)
		next[index] = rule
	}
	return next
}

func keyTemplatesWithFallback(rule normalization.EventBuildRule, fallback keys.Templates) keys.Templates {
	templates := rule.KeyTemplates
	recommended := recommendedRuleKeyTemplates(rule)
	if templates.Dedup == "" {
		templates.Dedup = fallback.Dedup
	}
	if templates.Group == "" {
		templates.Group = fallback.Group
	}
	if templates.Storm == "" {
		templates.Storm = fallback.Storm
	}
	if !templateMatchesRuleFields(templates.Dedup, rule) {
		templates.Dedup = recommended.Dedup
	}
	if !templateMatchesRuleFields(templates.Group, rule) {
		templates.Group = recommended.Group
	}
	if !templateMatchesRuleFields(templates.Storm, rule) {
		templates.Storm = recommended.Storm
	}
	return templates
}

func recommendedRuleKeyTemplates(rule normalization.EventBuildRule) keys.Templates {
	return keys.Templates{
		Dedup: templateForFields(recommendedDedupFields(rule)),
		Group: templateForFields(recommendedGroupFields(rule)),
		Storm: templateForFields(recommendedStormFields(rule)),
	}
}

func recommendedDedupFields(rule normalization.EventBuildRule) []string {
	fields := []string{"namespace"}
	if ruleHasField(rule, "fingerprint") {
		return append(fields, "fingerprint")
	}
	if ruleHasField(rule, "alert_name") && ruleHasField(rule, "labels.instance") {
		return append(fields, "alert_name", "labels.instance")
	}
	if ruleHasField(rule, "alert_name") {
		return append(fields, "alert_name")
	}
	if next := firstRuleDataField(rule, fields); next != "" {
		return append(fields, next)
	}
	return fields
}

func recommendedGroupFields(rule normalization.EventBuildRule) []string {
	fields := []string{"namespace"}
	if ruleHasField(rule, "alert_name") {
		fields = append(fields, "alert_name")
	}
	if ruleHasField(rule, "severity") {
		fields = append(fields, "severity")
	}
	if len(fields) == 1 {
		if next := firstRuleDataField(rule, fields); next != "" {
			fields = append(fields, next)
		}
	}
	return fields
}

func recommendedStormFields(rule normalization.EventBuildRule) []string {
	fields := []string{"namespace"}
	if ruleHasField(rule, "alert_name") {
		return append(fields, "alert_name")
	}
	if next := firstRuleDataField(rule, fields); next != "" {
		return append(fields, next)
	}
	return fields
}

func templateForFields(fields []string) string {
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		parts = append(parts, "{{ "+field+" }}")
	}
	return strings.Join(parts, "|")
}

func templateMatchesRuleFields(template string, rule normalization.EventBuildRule) bool {
	if strings.TrimSpace(template) == "" {
		return false
	}
	matches := keyTemplatePlaceholderPattern.FindAllStringSubmatch(template, -1)
	if len(matches) == 0 {
		return strings.TrimSpace(template) != ""
	}
	for _, match := range matches {
		if len(match) != 2 || !ruleHasField(rule, match[1]) {
			return false
		}
	}
	return true
}

func ruleHasField(rule normalization.EventBuildRule, field string) bool {
	fieldRule, exists := rule.Rules[field]
	if !exists {
		return false
	}
	return fieldRule.IsConfigured()
}

func firstRuleDataField(rule normalization.EventBuildRule, excluded []string) string {
	blocked := map[string]struct{}{
		"namespace": {},
		"provider":  {},
	}
	for _, field := range excluded {
		blocked[field] = struct{}{}
	}
	fields := make([]string, 0, len(rule.Rules))
	for field, fieldRule := range rule.Rules {
		if !fieldRule.IsConfigured() {
			continue
		}
		if _, skip := blocked[field]; skip {
			continue
		}
		fields = append(fields, field)
	}
	sort.Strings(fields)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func (p DedupPolicy) WithDefaults() DedupPolicy {
	if p.WindowSeconds == 0 {
		p.Enabled = true
		p.WindowSeconds = defaultDedupWindowSeconds
		p.ResetOnResolved = true
	}
	return p
}

func (p DedupPolicy) Validate() error {
	p = p.WithDefaults()
	if p.WindowSeconds < minDedupWindowSeconds || p.WindowSeconds > maxDedupWindowSeconds {
		return fmt.Errorf("dedup window seconds must be between %d and %d", minDedupWindowSeconds, maxDedupWindowSeconds)
	}
	return nil
}

func (n Namespace) Validate() error {
	if n.Name == "" {
		return fmt.Errorf("namespace key is required")
	}
	if !routeKeyPattern.MatchString(n.Name) {
		return fmt.Errorf("namespace key must be route-safe: use letters, numbers, dots, underscores, or hyphens")
	}
	if n.DisplayName == "" {
		return fmt.Errorf("namespace display name is required")
	}
	if n.Description == "" {
		return fmt.Errorf("namespace description is required")
	}
	if n.Provider == "" {
		return fmt.Errorf("provider is required")
	}
	if !routeKeyPattern.MatchString(n.Provider) {
		return fmt.Errorf("provider must be route-safe: use letters, numbers, dots, underscores, or hyphens")
	}
	if err := normalization.ValidateEventBuildRules(n.EventBuildRules); err != nil {
		return err
	}
	if err := n.DedupPolicy.Validate(); err != nil {
		return err
	}
	return nil
}

func (n Namespace) NormalizationConfig() normalization.Config {
	buildRule, ok := normalization.ActiveEventBuildRule(n.EventBuildRules)
	if !ok && len(n.Mapping) > 0 {
		buildRule = normalization.NewLegacyEventBuildRule(n.Provider, n.ArrayPath, n.Mapping)
	}
	return normalization.Config{
		Namespace: n.Name,
		Provider:  n.Provider,
		ArrayPath: n.ArrayPath,
		Mapping:   n.Mapping,
		BuildRule: buildRule,
		ValueMaps: n.ValueMaps,
	}
}
