package alerting

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/yl1664907302/alertflow/backend/internal/domain/alert"
	"github.com/yl1664907302/alertflow/backend/internal/domain/alertstate"
	"github.com/yl1664907302/alertflow/backend/internal/domain/eventlog"
	"github.com/yl1664907302/alertflow/backend/internal/domain/keys"
	"github.com/yl1664907302/alertflow/backend/internal/domain/message"
	"github.com/yl1664907302/alertflow/backend/internal/domain/namespace"
	"github.com/yl1664907302/alertflow/backend/internal/domain/normalization"
	"github.com/yl1664907302/alertflow/backend/internal/domain/standardfield"
)

var (
	ErrNamespaceNotFound       = errors.New("namespace not found")
	ErrNamespaceDisabled       = errors.New("namespace disabled")
	ErrNoEnabledEventBuildRule = errors.New("没有启用规则无法启动")
)

type ProviderMismatchError struct {
	Got  string
	Want string
}

func (e ProviderMismatchError) Error() string {
	return fmt.Sprintf("provider mismatch: got %q, want %q", e.Got, e.Want)
}

type NamespaceRepository interface {
	Save(context.Context, namespace.Namespace) error
	FindByName(context.Context, string) (namespace.Namespace, bool, error)
	List(context.Context) ([]namespace.Namespace, error)
	DeleteByName(context.Context, string) (bool, error)
}

type MessageRepository interface {
	Save(context.Context, message.Message) (message.Message, error)
	ListRecent(context.Context, string, int, ...string) ([]message.Message, error)
	ListRecentByDedupKey(context.Context, string, string, time.Time, int) ([]message.Message, error)
	StatsSince(context.Context, string, time.Time) (message.Stats, error)
	ListNamespaceSummary(context.Context, string) ([]message.NamespaceSummary, error)
}

type MessageSink interface {
	WriteMessage(context.Context, message.Message) error
}

type EventReader interface {
	QueryEvents(context.Context, eventlog.Query) ([]eventlog.Event, error)
	QuerySuggestions(context.Context, eventlog.SuggestionQuery) ([]string, error)
}

type AlertStateRepository interface {
	UpsertEvent(context.Context, alertstate.State) (alertstate.State, error)
	Acknowledge(context.Context, string, string, alertstate.Actor, time.Time) (alertstate.State, error)
	Unacknowledge(context.Context, string, string, alertstate.Actor, time.Time) (alertstate.State, error)
	ListByDedupKeys(context.Context, string, []string) (map[string]alertstate.State, error)
	ListCurrent(context.Context, alertstate.Query) ([]alertstate.State, error)
	ListNamespaceSummary(context.Context) ([]alertstate.NamespaceSummary, error)
	RecordAction(context.Context, alertstate.Action) error
}

type StandardFieldRepository interface {
	List(context.Context) ([]standardfield.Field, error)
	Create(context.Context, standardfield.Field) error
	Update(context.Context, string, standardfield.Field) error
	Delete(context.Context, string) error
}

type Service struct {
	namespaces     NamespaceRepository
	messages       MessageRepository
	messageSink    MessageSink
	eventReader    EventReader
	alertStates    AlertStateRepository
	standardFields StandardFieldRepository
}

type AlertActor = alertstate.Actor
type AlertState = alertstate.State

type CurrentAlertQuery struct {
	Namespace    string
	Status       string
	Acknowledged *bool
	Limit        int
}

type CurrentAlert struct {
	Namespace            string            `json:"namespace"`
	DedupKey             string            `json:"dedup_key"`
	Status               string            `json:"status"`
	Acknowledged         bool              `json:"acknowledged"`
	AcknowledgedByUserID int64             `json:"acknowledged_by_user_id,omitempty"`
	AcknowledgedByName   string            `json:"acknowledged_by_name,omitempty"`
	AcknowledgedAt       *time.Time        `json:"acknowledged_at,omitempty"`
	LastEventAt          time.Time         `json:"last_event_at"`
	Provider             string            `json:"provider"`
	ParseStatus          string            `json:"parse_status"`
	EventBuildRuleID     string            `json:"event_build_rule_id,omitempty"`
	EventBuildRuleName   string            `json:"event_build_rule_name,omitempty"`
	GroupKey             string            `json:"group_key,omitempty"`
	StormKey             string            `json:"storm_key,omitempty"`
	DedupStatus          string            `json:"dedup_status,omitempty"`
	DuplicateCount       int               `json:"duplicate_count,omitempty"`
	AlertName            string            `json:"alert_name"`
	AlertStatus          string            `json:"alert_status"`
	Severity             string            `json:"severity"`
	Instance             string            `json:"instance,omitempty"`
	Summary              string            `json:"summary,omitempty"`
	Fields               map[string]string `json:"fields"`
}

type CurrentAlertSummary struct {
	Total      int
	Success    int
	Failed     int
	Firing     int
	Resolved   int
	Namespaces []message.NamespaceSummary
}

type IngestResult struct {
	Event           alert.Event   `json:"event"`
	Keys            keys.Result   `json:"keys"`
	DedupStatus     string        `json:"dedup_status,omitempty"`
	DuplicateCount  int           `json:"duplicate_count,omitempty"`
	Events          []alert.Event `json:"events,omitempty"`
	KeysList        []keys.Result `json:"keys_list,omitempty"`
	DedupStatuses   []string      `json:"dedup_statuses,omitempty"`
	DuplicateCounts []int         `json:"duplicate_counts,omitempty"`
	Count           int           `json:"count"`
}

type Option func(*Service)

func WithMessageRepository(messages MessageRepository) Option {
	return func(s *Service) {
		s.messages = messages
	}
}

func WithMessageSink(sink MessageSink) Option {
	return func(s *Service) {
		s.messageSink = sink
	}
}

func WithEventReader(reader EventReader) Option {
	return func(s *Service) {
		s.eventReader = reader
	}
}

func WithAlertStateRepository(repository AlertStateRepository) Option {
	return func(s *Service) {
		s.alertStates = repository
	}
}

func WithStandardFieldRepository(fields StandardFieldRepository) Option {
	return func(s *Service) {
		s.standardFields = fields
	}
}

func NewService(namespaces NamespaceRepository, options ...Option) *Service {
	service := &Service{namespaces: namespaces}
	for _, option := range options {
		option(service)
	}
	return service
}

func (s *Service) CreateNamespace(ctx context.Context, item namespace.Namespace) (namespace.Namespace, error) {
	item = item.WithDefaults()
	item.Enabled = false
	if err := item.Validate(); err != nil {
		return namespace.Namespace{}, err
	}
	if err := s.namespaces.Save(ctx, item); err != nil {
		return namespace.Namespace{}, err
	}
	return item, nil
}

func (s *Service) ListNamespaces(ctx context.Context) ([]namespace.Namespace, error) {
	items, err := s.namespaces.List(ctx)
	if err != nil {
		return nil, err
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Name < items[j].Name
	})
	return items, nil
}

func (s *Service) UpdateNamespaceMapping(ctx context.Context, namespaceName string, arrayPath string, mapping map[string]string) (namespace.Namespace, error) {
	item, exists, err := s.namespaces.FindByName(ctx, namespaceName)
	if err != nil {
		return namespace.Namespace{}, err
	}
	if !exists {
		return namespace.Namespace{}, fmt.Errorf("%w: %q", ErrNamespaceNotFound, namespaceName)
	}
	item.ArrayPath = arrayPath
	item.Mapping = mapping
	item.EventBuildRules = []normalization.EventBuildRule{
		normalization.NewLegacyEventBuildRule(item.Provider, arrayPath, mapping),
	}
	item = item.WithDefaults()
	item = disableNamespaceWithoutEnabledRule(item)
	if err := item.Validate(); err != nil {
		return namespace.Namespace{}, err
	}
	if err := s.namespaces.Save(ctx, item); err != nil {
		return namespace.Namespace{}, err
	}
	return item, nil
}

func (s *Service) UpdateNamespaceEventBuildRules(ctx context.Context, namespaceName string, arrayPath string, rules []normalization.EventBuildRule) (namespace.Namespace, error) {
	item, exists, err := s.namespaces.FindByName(ctx, namespaceName)
	if err != nil {
		return namespace.Namespace{}, err
	}
	if !exists {
		return namespace.Namespace{}, fmt.Errorf("%w: %q", ErrNamespaceNotFound, namespaceName)
	}
	item.ArrayPath = arrayPath
	item.EventBuildRules = rules
	item = item.WithDefaults()
	item = disableNamespaceWithoutEnabledRule(item)
	if err := item.Validate(); err != nil {
		return namespace.Namespace{}, err
	}
	if err := s.namespaces.Save(ctx, item); err != nil {
		return namespace.Namespace{}, err
	}
	return item, nil
}

func (s *Service) RefreshNamespaceEventBuildRules(ctx context.Context, namespaceName string) (namespace.Namespace, error) {
	item, exists, err := s.namespaces.FindByName(ctx, namespaceName)
	if err != nil {
		return namespace.Namespace{}, err
	}
	if !exists {
		return namespace.Namespace{}, fmt.Errorf("%w: %q", ErrNamespaceNotFound, namespaceName)
	}
	if s.messages == nil {
		return item, nil
	}
	messages, err := s.messages.ListRecent(ctx, namespaceName, 1)
	if err != nil {
		return namespace.Namespace{}, err
	}
	if len(messages) == 0 {
		return item, nil
	}
	item.EventBuildRules = normalization.RefreshEventBuildRuleStatuses(item.EventBuildRules, messages[0].Raw, time.Now().UTC())
	item = item.WithDefaults()
	item = disableNamespaceWithoutEnabledRule(item)
	if err := item.Validate(); err != nil {
		return namespace.Namespace{}, err
	}
	if err := s.namespaces.Save(ctx, item); err != nil {
		return namespace.Namespace{}, err
	}
	return item, nil
}

func (s *Service) UpdateNamespaceMetadata(ctx context.Context, namespaceName string, displayName string, description string) (namespace.Namespace, error) {
	item, exists, err := s.namespaces.FindByName(ctx, namespaceName)
	if err != nil {
		return namespace.Namespace{}, err
	}
	if !exists {
		return namespace.Namespace{}, fmt.Errorf("%w: %q", ErrNamespaceNotFound, namespaceName)
	}
	item.DisplayName = displayName
	item.Description = description
	item = item.WithDefaults()
	if err := item.Validate(); err != nil {
		return namespace.Namespace{}, err
	}
	if err := s.namespaces.Save(ctx, item); err != nil {
		return namespace.Namespace{}, err
	}
	return item, nil
}

func (s *Service) UpdateNamespaceEnabled(ctx context.Context, namespaceName string, enabled bool) (namespace.Namespace, error) {
	item, exists, err := s.namespaces.FindByName(ctx, namespaceName)
	if err != nil {
		return namespace.Namespace{}, err
	}
	if !exists {
		return namespace.Namespace{}, fmt.Errorf("%w: %q", ErrNamespaceNotFound, namespaceName)
	}
	item = item.WithDefaults()
	if enabled && !hasEnabledEventBuildRule(item) {
		return namespace.Namespace{}, ErrNoEnabledEventBuildRule
	}
	item.Enabled = enabled
	if err := item.Validate(); err != nil {
		return namespace.Namespace{}, err
	}
	if err := s.namespaces.Save(ctx, item); err != nil {
		return namespace.Namespace{}, err
	}
	return item, nil
}

func (s *Service) UpdateNamespaceDedupPolicy(ctx context.Context, namespaceName string, policy namespace.DedupPolicy, ruleID string, dedupKeyTemplate string) (namespace.Namespace, error) {
	item, exists, err := s.namespaces.FindByName(ctx, namespaceName)
	if err != nil {
		return namespace.Namespace{}, err
	}
	if !exists {
		return namespace.Namespace{}, fmt.Errorf("%w: %q", ErrNamespaceNotFound, namespaceName)
	}
	dedupKeyTemplate = strings.TrimSpace(dedupKeyTemplate)
	if dedupKeyTemplate == "" {
		return namespace.Namespace{}, fmt.Errorf("dedup key template is required")
	}
	item.DedupPolicy = policy.WithDefaults()
	item = item.WithDefaults()
	if ruleID == "" {
		item.KeyTemplates.Dedup = dedupKeyTemplate
		for index := range item.EventBuildRules {
			item.EventBuildRules[index].KeyTemplates.Dedup = dedupKeyTemplate
		}
		item = item.WithDefaults()
	} else {
		updated := false
		for index := range item.EventBuildRules {
			if item.EventBuildRules[index].ID != ruleID {
				continue
			}
			item.EventBuildRules[index].KeyTemplates.Dedup = dedupKeyTemplate
			updated = true
			break
		}
		if !updated {
			return namespace.Namespace{}, fmt.Errorf("event build rule not found: %s", ruleID)
		}
		item = item.WithDefaults()
	}
	if err := item.Validate(); err != nil {
		return namespace.Namespace{}, err
	}
	if err := s.namespaces.Save(ctx, item); err != nil {
		return namespace.Namespace{}, err
	}
	return item, nil
}

func (s *Service) DeleteNamespace(ctx context.Context, namespaceName string) error {
	deleted, err := s.namespaces.DeleteByName(ctx, namespaceName)
	if err != nil {
		return err
	}
	if !deleted {
		return fmt.Errorf("%w: %q", ErrNamespaceNotFound, namespaceName)
	}
	return nil
}

func (s *Service) ListStandardFields(ctx context.Context) ([]standardfield.Field, error) {
	if s.standardFields == nil {
		return standardfield.Builtins(), nil
	}
	fields, err := s.standardFields.List(ctx)
	if err != nil {
		return nil, err
	}
	if len(fields) == 0 {
		return standardfield.Builtins(), nil
	}
	return fields, nil
}

func (s *Service) CreateStandardField(ctx context.Context, field standardfield.Field) error {
	if s.standardFields == nil {
		return fmt.Errorf("standard fields require database")
	}
	if field.Key == "" {
		return fmt.Errorf("field key is required")
	}
	if field.DisplayName == "" {
		return fmt.Errorf("display name is required")
	}
	if field.DataType == "" {
		return fmt.Errorf("data type is required")
	}
	field.Builtin = false
	field.System = false
	return s.standardFields.Create(ctx, field)
}

func (s *Service) UpdateStandardField(ctx context.Context, fieldKey string, field standardfield.Field) error {
	if s.standardFields == nil {
		return fmt.Errorf("standard fields require database")
	}
	if field.DisplayName == "" {
		return fmt.Errorf("display name is required")
	}
	if field.DataType == "" {
		return fmt.Errorf("data type is required")
	}
	return s.standardFields.Update(ctx, fieldKey, field)
}

func (s *Service) DeleteStandardField(ctx context.Context, fieldKey string) error {
	if s.standardFields == nil {
		return fmt.Errorf("standard fields require database")
	}
	return s.standardFields.Delete(ctx, fieldKey)
}

func (s *Service) ListNamespaceMessages(ctx context.Context, namespaceName string, limit int, timeFields ...string) ([]message.Message, error) {
	if limit <= 0 || limit > 50 {
		limit = 5
	}
	item, exists, err := s.namespaces.FindByName(ctx, namespaceName)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("%w: %q", ErrNamespaceNotFound, namespaceName)
	}
	if s.messages == nil {
		return []message.Message{}, nil
	}
	timeField := message.TimeFieldReceived
	if len(timeFields) > 0 {
		timeField = message.NormalizeTimeField(timeFields[0])
	}
	messages, err := s.messages.ListRecent(ctx, namespaceName, limit, timeField)
	if err != nil {
		return nil, err
	}
	return backfillMessageRuleTrace(messages, item.NormalizationConfig().BuildRule), nil
}

func (s *Service) NamespaceMessageStatsSince(ctx context.Context, namespaceName string, since time.Time) (message.Stats, error) {
	if s.messages == nil {
		return message.Stats{}, nil
	}
	return s.messages.StatsSince(ctx, namespaceName, since)
}

func backfillMessageRuleTrace(messages []message.Message, rule normalization.EventBuildRule) []message.Message {
	if rule.ID == "" && rule.Name == "" {
		return messages
	}
	next := make([]message.Message, len(messages))
	copy(next, messages)
	for index := range next {
		if next[index].EventBuildRuleID == "" {
			next[index].EventBuildRuleID = rule.ID
		}
		if next[index].EventBuildRuleName == "" {
			next[index].EventBuildRuleName = rule.Name
		}
	}
	return next
}

func (s *Service) ListAlertEvents(ctx context.Context, query eventlog.Query) ([]eventlog.Event, error) {
	query = normalizeEventQuery(query, time.Now().UTC())
	if s.eventReader == nil {
		return []eventlog.Event{}, nil
	}
	events, err := s.eventReader.QueryEvents(ctx, query)
	if err != nil {
		return nil, err
	}
	events = s.backfillAlertEventRuleTrace(ctx, query, events)
	events, err = s.enrichAlertEventStates(ctx, query, events)
	if err != nil {
		return nil, err
	}
	return events, nil
}

func (s *Service) backfillAlertEventRuleTrace(ctx context.Context, query eventlog.Query, events []eventlog.Event) []eventlog.Event {
	next := make([]eventlog.Event, len(events))
	copy(next, events)
	rulesByNamespace := map[string]normalization.EventBuildRule{}
	for index := range next {
		if next[index].EventBuildRuleID != "" && next[index].EventBuildRuleName != "" {
			continue
		}
		namespaceName := next[index].Namespace
		if namespaceName == "" {
			namespaceName = query.Namespace
		}
		if namespaceName == "" {
			continue
		}
		rule, exists := rulesByNamespace[namespaceName]
		if !exists {
			item, found, err := s.namespaces.FindByName(ctx, namespaceName)
			if err != nil || !found {
				continue
			}
			rule = item.NormalizationConfig().BuildRule
			rulesByNamespace[namespaceName] = rule
		}
		if next[index].EventBuildRuleID == "" {
			next[index].EventBuildRuleID = rule.ID
		}
		if next[index].EventBuildRuleName == "" {
			next[index].EventBuildRuleName = rule.Name
		}
	}
	return next
}

func (s *Service) ListAlertEventSuggestions(ctx context.Context, query eventlog.SuggestionQuery) ([]string, error) {
	query = normalizeSuggestionQuery(query, time.Now().UTC())
	if s.eventReader == nil {
		return []string{}, nil
	}
	return s.eventReader.QuerySuggestions(ctx, query)
}

func (s *Service) ListCurrentAlerts(ctx context.Context, query CurrentAlertQuery) ([]CurrentAlert, error) {
	query = normalizeCurrentAlertQuery(query)
	if s.alertStates == nil {
		return []CurrentAlert{}, nil
	}
	states, err := s.alertStates.ListCurrent(ctx, alertstate.Query{
		Namespace:    query.Namespace,
		Status:       query.Status,
		Acknowledged: query.Acknowledged,
		Limit:        query.Limit,
	})
	if err != nil {
		return nil, err
	}
	items := make([]CurrentAlert, 0, len(states))
	messageSince := time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, state := range states {
		item := currentAlertFromState(state)
		if s.messages != nil {
			messages, err := s.messages.ListRecentByDedupKey(ctx, state.Namespace, state.DedupKey, messageSince, 1)
			if err != nil {
				return nil, err
			}
			if len(messages) > 0 {
				item = mergeCurrentAlertMessage(item, messages[0])
			}
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Service) CurrentAlertSummary(ctx context.Context, namespaceName string) (CurrentAlertSummary, error) {
	if s.messages == nil {
		return CurrentAlertSummary{}, nil
	}
	items, err := s.messages.ListNamespaceSummary(ctx, strings.TrimSpace(namespaceName))
	if err != nil {
		return CurrentAlertSummary{}, err
	}
	summary := CurrentAlertSummary{
		Namespaces: items,
	}
	for _, item := range items {
		summary.Total += item.Total
		summary.Success += item.Success
		summary.Failed += item.Failed
		summary.Firing += item.Firing
		summary.Resolved += item.Resolved
	}
	return summary, nil
}

func (s *Service) AcknowledgeAlert(ctx context.Context, namespaceName string, dedupKey string, actor AlertActor) (AlertState, error) {
	if s.alertStates == nil {
		return AlertState{}, fmt.Errorf("alert state repository disabled")
	}
	namespaceName = strings.TrimSpace(namespaceName)
	dedupKey = strings.TrimSpace(dedupKey)
	if namespaceName == "" {
		return AlertState{}, fmt.Errorf("namespace is required")
	}
	if dedupKey == "" {
		return AlertState{}, fmt.Errorf("dedup key is required")
	}
	now := time.Now().UTC()
	item, err := s.alertStates.Acknowledge(ctx, namespaceName, dedupKey, actor, now)
	if err != nil {
		return AlertState{}, err
	}
	if err := s.alertStates.RecordAction(ctx, alertstate.Action{
		Namespace:   namespaceName,
		DedupKey:    dedupKey,
		Action:      alertstate.ActionAcknowledge,
		ActorUserID: actor.UserID,
		ActorName:   alertstate.ActorName(actor),
		CreatedAt:   now,
	}); err != nil {
		return AlertState{}, err
	}
	return item, nil
}

func (s *Service) UnacknowledgeAlert(ctx context.Context, namespaceName string, dedupKey string, actor AlertActor) (AlertState, error) {
	if s.alertStates == nil {
		return AlertState{}, fmt.Errorf("alert state repository disabled")
	}
	namespaceName = strings.TrimSpace(namespaceName)
	dedupKey = strings.TrimSpace(dedupKey)
	if namespaceName == "" {
		return AlertState{}, fmt.Errorf("namespace is required")
	}
	if dedupKey == "" {
		return AlertState{}, fmt.Errorf("dedup key is required")
	}
	now := time.Now().UTC()
	item, err := s.alertStates.Unacknowledge(ctx, namespaceName, dedupKey, actor, now)
	if err != nil {
		return AlertState{}, err
	}
	if err := s.alertStates.RecordAction(ctx, alertstate.Action{
		Namespace:   namespaceName,
		DedupKey:    dedupKey,
		Action:      alertstate.ActionUnacknowledge,
		ActorUserID: actor.UserID,
		ActorName:   alertstate.ActorName(actor),
		CreatedAt:   now,
	}); err != nil {
		return AlertState{}, err
	}
	return item, nil
}

func (s *Service) enrichAlertEventStates(ctx context.Context, query eventlog.Query, events []eventlog.Event) ([]eventlog.Event, error) {
	if s.alertStates == nil || len(events) == 0 {
		return events, nil
	}
	keysByNamespace := map[string][]string{}
	seenByNamespace := map[string]map[string]struct{}{}
	for _, item := range events {
		dedupKey := strings.TrimSpace(item.DedupKey)
		if dedupKey == "" {
			continue
		}
		namespaceName := strings.TrimSpace(item.Namespace)
		if namespaceName == "" {
			namespaceName = query.Namespace
		}
		if namespaceName == "" {
			continue
		}
		if seenByNamespace[namespaceName] == nil {
			seenByNamespace[namespaceName] = map[string]struct{}{}
		}
		if _, exists := seenByNamespace[namespaceName][dedupKey]; exists {
			continue
		}
		seenByNamespace[namespaceName][dedupKey] = struct{}{}
		keysByNamespace[namespaceName] = append(keysByNamespace[namespaceName], dedupKey)
	}
	if len(keysByNamespace) == 0 {
		return events, nil
	}
	statesByNamespace := map[string]map[string]alertstate.State{}
	for namespaceName, dedupKeys := range keysByNamespace {
		items, err := s.alertStates.ListByDedupKeys(ctx, namespaceName, dedupKeys)
		if err != nil {
			return nil, err
		}
		statesByNamespace[namespaceName] = items
	}
	next := make([]eventlog.Event, len(events))
	copy(next, events)
	for index := range next {
		namespaceName := strings.TrimSpace(next[index].Namespace)
		if namespaceName == "" {
			namespaceName = query.Namespace
		}
		state, exists := statesByNamespace[namespaceName][next[index].DedupKey]
		if !exists {
			continue
		}
		next[index].Acknowledged = state.Acknowledged
		next[index].AcknowledgedByUserID = state.AcknowledgedByUserID
		next[index].AcknowledgedByName = state.AcknowledgedByName
		next[index].AcknowledgedAt = state.AcknowledgedAt
	}
	return next, nil
}

func normalizeCurrentAlertQuery(query CurrentAlertQuery) CurrentAlertQuery {
	query.Namespace = strings.TrimSpace(query.Namespace)
	query.Status = strings.TrimSpace(query.Status)
	if query.Limit <= 0 {
		query.Limit = 100
	}
	if query.Limit > 500 {
		query.Limit = 500
	}
	return query
}

func currentAlertFromState(state alertstate.State) CurrentAlert {
	return CurrentAlert{
		Namespace:            state.Namespace,
		DedupKey:             state.DedupKey,
		Status:               state.Status,
		Acknowledged:         state.Acknowledged,
		AcknowledgedByUserID: state.AcknowledgedByUserID,
		AcknowledgedByName:   state.AcknowledgedByName,
		AcknowledgedAt:       state.AcknowledgedAt,
		LastEventAt:          state.LastEventAt,
		Fields:               map[string]string{},
	}
}

func mergeCurrentAlertMessage(item CurrentAlert, msg message.Message) CurrentAlert {
	item.Provider = msg.Provider
	item.ParseStatus = msg.ParseStatus
	item.EventBuildRuleID = msg.EventBuildRuleID
	item.EventBuildRuleName = msg.EventBuildRuleName
	item.GroupKey = msg.GroupKey
	item.StormKey = msg.StormKey
	item.DedupStatus = msg.DedupStatus
	item.DuplicateCount = msg.DuplicateCount
	if !msg.ReceivedAt.IsZero() {
		item.LastEventAt = msg.ReceivedAt
	}
	item.Fields = msg.StandardValues()
	if msg.Event != nil {
		item.AlertName = msg.Event.AlertName
		item.AlertStatus = msg.Event.Status
		item.Severity = msg.Event.Severity
		item.Summary = msg.Event.Summary
		item.Instance = firstNonEmptyString(
			msg.Event.Labels["instance"],
			msg.Event.Custom["instance"],
			item.Fields["labels.instance"],
			item.Fields["instance"],
		)
	}
	return item
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func normalizeEventQuery(query eventlog.Query, now time.Time) eventlog.Query {
	if query.Limit <= 0 {
		query.Limit = 100
	}
	if query.Limit > 500 {
		query.Limit = 500
	}
	if query.End.IsZero() {
		query.End = now
	}
	if query.Start.IsZero() {
		query.Start = query.End.Add(-24 * time.Hour)
	}
	if query.Start.After(query.End) {
		query.Start, query.End = query.End, query.Start
	}
	return query
}

func normalizeSuggestionQuery(query eventlog.SuggestionQuery, now time.Time) eventlog.SuggestionQuery {
	if query.Kind == "" {
		query.Kind = "label"
	}
	if query.Limit <= 0 {
		query.Limit = 20
	}
	if query.Limit > 50 {
		query.Limit = 50
	}
	if query.End.IsZero() {
		query.End = now
	}
	if query.Start.IsZero() {
		query.Start = query.End.Add(-24 * time.Hour)
	}
	if query.Start.After(query.End) {
		query.Start, query.End = query.End, query.Start
	}
	return query
}

func (s *Service) IngestWebhook(ctx context.Context, namespaceName string, provider string, payload []byte) (IngestResult, error) {
	item, exists, err := s.namespaces.FindByName(ctx, namespaceName)
	if err != nil {
		return IngestResult{}, err
	}
	if !exists {
		return IngestResult{}, fmt.Errorf("%w: %q", ErrNamespaceNotFound, namespaceName)
	}
	if !item.Enabled {
		return IngestResult{}, fmt.Errorf("%w: %q", ErrNamespaceDisabled, namespaceName)
	}
	item = item.WithDefaults()
	if !hasEnabledEventBuildRule(item) {
		return IngestResult{}, ErrNoEnabledEventBuildRule
	}
	if provider != "" && item.Provider != provider {
		return IngestResult{}, ProviderMismatchError{Got: provider, Want: item.Provider}
	}

	raw := decodeRawPayload(payload)
	normalizationConfig := item.NormalizationConfig()
	activeRule := normalizationConfig.BuildRule
	events, err := normalization.MapPayloadEvents(payload, normalizationConfig)
	if err != nil {
		failedMessage := message.NewFailed(item.Name, item.Provider, err, raw).WithEventBuildRule(activeRule.ID, activeRule.Name)
		if saveErr := s.saveMessage(ctx, failedMessage); saveErr != nil {
			return IngestResult{}, fmt.Errorf("%w; save message: %v", err, saveErr)
		}
		return IngestResult{}, err
	}
	generatedKeys := make([]keys.Result, 0, len(events))
	dedupStatuses := make([]string, 0, len(events))
	duplicateCounts := make([]int, 0, len(events))
	keyTemplates := activeRule.KeyTemplates
	if keyTemplates.Dedup == "" || keyTemplates.Group == "" || keyTemplates.Storm == "" {
		keyTemplates = item.KeyTemplates
	}
	for _, event := range events {
		eventKeys, err := keys.Generate(event, keyTemplates)
		if err != nil {
			failedMessage := message.NewFailed(item.Name, item.Provider, err, raw).WithEventBuildRule(activeRule.ID, activeRule.Name)
			if saveErr := s.saveMessage(ctx, failedMessage); saveErr != nil {
				return IngestResult{}, fmt.Errorf("%w; save message: %v", err, saveErr)
			}
			return IngestResult{}, err
		}
		dedupStatus, duplicateCount, err := s.markEventDedup(ctx, item.Name, eventKeys.DedupRaw, event, item.DedupPolicy)
		if err != nil {
			return IngestResult{}, err
		}
		successMessage := message.NewSuccess(item.Name, item.Provider, event, raw).
			WithEventBuildRule(activeRule.ID, activeRule.Name).
			WithEventKeys(eventKeys.DedupRaw, eventKeys.GroupRaw, eventKeys.StormRaw).
			WithDedupMark(dedupStatus, duplicateCount)
		if err := s.saveMessage(ctx, successMessage); err != nil {
			return IngestResult{}, err
		}
		if err := s.upsertAlertStateFromMessage(ctx, successMessage); err != nil {
			return IngestResult{}, err
		}
		generatedKeys = append(generatedKeys, eventKeys)
		dedupStatuses = append(dedupStatuses, dedupStatus)
		duplicateCounts = append(duplicateCounts, duplicateCount)
	}
	result := IngestResult{
		Events:          events,
		KeysList:        generatedKeys,
		DedupStatuses:   dedupStatuses,
		DuplicateCounts: duplicateCounts,
		Count:           len(events),
	}
	if len(events) > 0 {
		result.Event = events[0]
		result.Keys = generatedKeys[0]
		result.DedupStatus = dedupStatuses[0]
		result.DuplicateCount = duplicateCounts[0]
	}
	return result, nil
}

func (s *Service) upsertAlertStateFromMessage(ctx context.Context, item message.Message) error {
	if s.alertStates == nil || item.Event == nil || strings.TrimSpace(item.DedupKey) == "" {
		return nil
	}
	_, err := s.alertStates.UpsertEvent(ctx, alertstate.State{
		Namespace:   item.Namespace,
		DedupKey:    item.DedupKey,
		Status:      alertstate.NormalizeStatus(item.Event.Status),
		LastEventAt: item.ReceivedAt,
	})
	return err
}

func (s *Service) markEventDedup(ctx context.Context, namespaceName string, dedupKey string, event alert.Event, policy namespace.DedupPolicy) (string, int, error) {
	policy = policy.WithDefaults()
	if isResolvedStatus(event.Status) {
		return message.DedupResolved, 1, nil
	}
	if !policy.Enabled {
		return message.DedupFirst, 1, nil
	}
	if s.messages == nil {
		return message.DedupFirst, 1, nil
	}
	now := time.Now().UTC()
	windowSince := now.Add(-time.Duration(policy.WindowSeconds) * time.Second)
	history, err := s.messages.ListRecentByDedupKey(ctx, namespaceName, dedupKey, windowSince, 100)
	if err != nil {
		return "", 0, err
	}
	repeated := 0
	for _, item := range history {
		if item.ParseStatus != message.ParseSuccess {
			continue
		}
		if policy.ResetOnResolved && (item.DedupStatus == message.DedupResolved || (item.Event != nil && isResolvedStatus(item.Event.Status))) {
			break
		}
		if item.ReceivedAt.Before(windowSince) {
			continue
		}
		repeated++
	}
	if repeated == 0 {
		return message.DedupFirst, 1, nil
	}
	return message.DedupDuplicate, repeated + 1, nil
}

func isResolvedStatus(status string) bool {
	return strings.EqualFold(strings.TrimSpace(status), "resolved")
}

func (s *Service) saveMessage(ctx context.Context, item message.Message) error {
	if s.messages != nil {
		saved, err := s.messages.Save(ctx, item)
		if err != nil {
			return err
		}
		item = saved
	}
	if s.messageSink != nil {
		return s.messageSink.WriteMessage(ctx, item)
	}
	return nil
}

func hasEnabledEventBuildRule(item namespace.Namespace) bool {
	_, ok := normalization.ActiveEventBuildRule(item.EventBuildRules)
	return ok
}

func disableNamespaceWithoutEnabledRule(item namespace.Namespace) namespace.Namespace {
	if !hasEnabledEventBuildRule(item) {
		item.Enabled = false
	}
	return item
}

func decodeRawPayload(payload []byte) map[string]any {
	var raw map[string]any
	if err := json.Unmarshal(payload, &raw); err != nil {
		return map[string]any{
			"_raw":          string(payload),
			"_decode_error": err.Error(),
		}
	}
	return raw
}
