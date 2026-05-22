package loki

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/yl1664907302/alertflow/backend/internal/config"
	"github.com/yl1664907302/alertflow/backend/internal/domain/eventlog"
	"github.com/yl1664907302/alertflow/backend/internal/domain/message"
)

type Client struct {
	cfg        config.LokiConfig
	httpClient *http.Client
}

type Option func(*Client)

func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) {
		if client != nil {
			c.httpClient = client
		}
	}
}

func NewClient(cfg config.LokiConfig, options ...Option) *Client {
	client := &Client{
		cfg:        cfg,
		httpClient: http.DefaultClient,
	}
	for _, option := range options {
		option(client)
	}
	return client
}

func (c *Client) WriteMessage(ctx context.Context, item message.Message) error {
	if !c.cfg.Enabled {
		return nil
	}
	line, err := json.Marshal(logLine(item))
	if err != nil {
		return fmt.Errorf("encode loki log line: %w", err)
	}
	body, err := json.Marshal(pushRequest{
		Streams: []pushStream{
			{
				Stream: streamLabels(item),
				Values: [][2]string{
					{messageTimestamp(item), string(line)},
				},
			},
		},
	})
	if err != nil {
		return fmt.Errorf("encode loki push request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.PushURL(), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create loki push request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("push loki message: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("push loki message: status %d: %s", resp.StatusCode, string(responseBody))
	}
	return nil
}

func (c *Client) QueryEvents(ctx context.Context, query eventlog.Query) ([]eventlog.Event, error) {
	if !c.cfg.Enabled {
		return []eventlog.Event{}, nil
	}
	if err := validateCustomQuerySyntax(query.Query); err != nil {
		return nil, err
	}
	requestURL, err := url.Parse(c.cfg.QueryRangeURL())
	if err != nil {
		return nil, fmt.Errorf("parse loki query url: %w", err)
	}
	limit := query.Limit
	if limit <= 0 {
		limit = 100
	}
	params := requestURL.Query()
	params.Set("query", buildLogQL(query))
	params.Set("direction", "backward")
	params.Set("limit", strconv.Itoa(limit))
	if !query.Start.IsZero() {
		params.Set("start", strconv.FormatInt(query.Start.UnixNano(), 10))
	}
	if !query.End.IsZero() {
		params.Set("end", strconv.FormatInt(query.End.UnixNano(), 10))
	}
	requestURL.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create loki query request: %w", err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("query loki events: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		if resp.StatusCode == http.StatusBadRequest {
			return nil, newQuerySyntaxError(lokiErrorMessage(responseBody))
		}
		return nil, fmt.Errorf("query loki events: status %d: %s", resp.StatusCode, string(responseBody))
	}

	var response queryRangeResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("decode loki query response: %w", err)
	}
	if response.Status != "success" {
		return nil, fmt.Errorf("query loki events: status %q", response.Status)
	}

	events := []eventlog.Event{}
	for _, result := range response.Data.Result {
		for _, value := range result.Values {
			event, err := parseQueryValue(result.Stream, value)
			if err != nil {
				return nil, err
			}
			events = append(events, event)
		}
	}
	sort.SliceStable(events, func(i, j int) bool {
		return events[i].Timestamp.After(events[j].Timestamp)
	})
	return events, nil
}

func (c *Client) QuerySuggestions(ctx context.Context, query eventlog.SuggestionQuery) ([]string, error) {
	if !c.cfg.Enabled {
		return []string{}, nil
	}

	requestURL, err := url.Parse(suggestionURL(c.cfg, query))
	if err != nil {
		return nil, fmt.Errorf("parse loki suggestions url: %w", err)
	}
	params := requestURL.Query()
	if !query.Start.IsZero() {
		params.Set("start", strconv.FormatInt(query.Start.UnixNano(), 10))
	}
	if !query.End.IsZero() {
		params.Set("end", strconv.FormatInt(query.End.UnixNano(), 10))
	}
	requestURL.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create loki suggestions request: %w", err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("query loki suggestions: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("query loki suggestions: status %d: %s", resp.StatusCode, string(responseBody))
	}

	var response labelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("decode loki suggestions response: %w", err)
	}
	if response.Status != "success" {
		return nil, fmt.Errorf("query loki suggestions: status %q", response.Status)
	}
	hideInternalLabels := query.Kind == "label" && strings.TrimSpace(query.Prefix) == ""
	return filterSuggestions(response.Data, query.Prefix, query.Limit, hideInternalLabels), nil
}

func suggestionURL(cfg config.LokiConfig, query eventlog.SuggestionQuery) string {
	if query.Kind == "label_value" {
		return cfg.LabelValuesURL(query.Label)
	}
	return cfg.LabelsURL()
}

type pushRequest struct {
	Streams []pushStream `json:"streams"`
}

type pushStream struct {
	Stream map[string]string `json:"stream"`
	Values [][2]string       `json:"values"`
}

type queryRangeResponse struct {
	Status string `json:"status"`
	Data   struct {
		Result []queryRangeResult `json:"result"`
	} `json:"data"`
}

type queryRangeResult struct {
	Stream map[string]string `json:"stream"`
	Values [][2]string       `json:"values"`
}

type labelsResponse struct {
	Status string   `json:"status"`
	Data   []string `json:"data"`
}

func streamLabels(item message.Message) map[string]string {
	labels := map[string]string{
		"app":          "alertflow",
		"namespace":    valueOrUnknown(item.Namespace),
		"provider":     valueOrUnknown(item.Provider),
		"parse_status": valueOrUnknown(item.ParseStatus),
	}
	if item.Event != nil {
		if item.Event.Severity != "" {
			labels["severity"] = item.Event.Severity
		}
		if item.Event.Status != "" {
			labels["status"] = item.Event.Status
		}
	}
	if item.DedupStatus != "" {
		labels["dedup_status"] = item.DedupStatus
	}
	return labels
}

func logLine(item message.Message) map[string]any {
	line := map[string]any{
		"id":                    item.ID,
		"namespace":             item.Namespace,
		"provider":              item.Provider,
		"parse_status":          item.ParseStatus,
		"error_message":         item.ErrorMessage,
		"event_build_rule_id":   item.EventBuildRuleID,
		"event_build_rule_name": item.EventBuildRuleName,
		"dedup_key":             item.DedupKey,
		"group_key":             item.GroupKey,
		"storm_key":             item.StormKey,
		"dedup_status":          item.DedupStatus,
		"duplicate_count":       item.DuplicateCount,
		"received_at":           item.ReceivedAt.Format(time.RFC3339Nano),
		"raw_stored":            shouldStoreRaw(item),
		"fields":                item.StandardValues(),
	}
	if shouldStoreRaw(item) {
		line["raw"] = item.Raw
	}
	return line
}

func shouldStoreRaw(item message.Message) bool {
	return item.ParseStatus == message.ParseFailed
}

func messageTimestamp(item message.Message) string {
	receivedAt := item.ReceivedAt
	if receivedAt.IsZero() {
		receivedAt = time.Now().UTC()
	}
	return strconv.FormatInt(receivedAt.UnixNano(), 10)
}

func valueOrUnknown(value string) string {
	if value == "" {
		return "unknown"
	}
	return value
}

func buildLogQL(query eventlog.Query) string {
	if customQuery := strings.TrimSpace(query.Query); customQuery != "" {
		return customQuery
	}
	labels := []string{`app="alertflow"`}
	addLabel := func(key string, value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		labels = append(labels, fmt.Sprintf(`%s="%s"`, key, escapeLabelValue(value)))
	}
	addLabel("namespace", query.Namespace)
	addLabel("status", query.Status)
	addLabel("severity", query.Severity)
	addLabel("parse_status", query.ParseStatus)
	return "{" + strings.Join(labels, ",") + "}"
}

func filterSuggestions(items []string, prefix string, limit int, hideInternalLabels bool) []string {
	prefix = strings.TrimSpace(prefix)
	if limit <= 0 {
		limit = 20
	}
	seen := map[string]struct{}{}
	filtered := []string{}
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if hideInternalLabels && strings.HasPrefix(item, "__") {
			continue
		}
		if isHiddenSuggestionLabel(item) {
			continue
		}
		if prefix != "" && !strings.HasPrefix(item, prefix) {
			continue
		}
		if _, exists := seen[item]; exists {
			continue
		}
		seen[item] = struct{}{}
		filtered = append(filtered, item)
	}
	sort.Strings(filtered)
	if len(filtered) > limit {
		filtered = filtered[:limit]
	}
	return filtered
}

func isHiddenSuggestionLabel(label string) bool {
	return label == "service_name"
}

func validateCustomQuerySyntax(query string) error {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil
	}

	stack := []rune{}
	inString := false
	escaped := false
	for _, char := range query {
		if inString {
			if escaped {
				escaped = false
				continue
			}
			switch char {
			case '\\':
				escaped = true
			case '"':
				inString = false
			}
			continue
		}

		switch char {
		case '"':
			inString = true
		case '{', '[', '(':
			stack = append(stack, char)
		case '}':
			if !popMatching(&stack, '{') {
				return newQuerySyntaxError("多余的 }")
			}
		case ']':
			if !popMatching(&stack, '[') {
				return newQuerySyntaxError("多余的 ]")
			}
		case ')':
			if !popMatching(&stack, '(') {
				return newQuerySyntaxError("多余的 )")
			}
		}
	}
	if inString {
		return newQuerySyntaxError("字符串缺少结束引号")
	}
	if len(stack) > 0 {
		return newQuerySyntaxError(fmt.Sprintf("%s 缺少对应闭合符", string(stack[len(stack)-1])))
	}
	return nil
}

func popMatching(stack *[]rune, want rune) bool {
	if len(*stack) == 0 {
		return false
	}
	last := (*stack)[len(*stack)-1]
	if last != want {
		return false
	}
	*stack = (*stack)[:len(*stack)-1]
	return true
}

func newQuerySyntaxError(message string) eventlog.QuerySyntaxError {
	message = strings.TrimSpace(message)
	if message == "" {
		return eventlog.QuerySyntaxError{}
	}
	if strings.HasPrefix(message, "LokiSQL 语法错误") {
		return eventlog.QuerySyntaxError{Message: message}
	}
	return eventlog.QuerySyntaxError{Message: "LokiSQL 语法错误：" + message}
}

func lokiErrorMessage(body []byte) string {
	var payload struct {
		Error   string `json:"error"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &payload); err == nil {
		if strings.TrimSpace(payload.Error) != "" {
			return payload.Error
		}
		if strings.TrimSpace(payload.Message) != "" {
			return payload.Message
		}
	}
	return string(body)
}

func escapeLabelValue(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	value = strings.ReplaceAll(value, "\n", `\n`)
	return value
}

func parseQueryValue(stream map[string]string, value [2]string) (eventlog.Event, error) {
	timestamp, err := strconv.ParseInt(value[0], 10, 64)
	if err != nil {
		return eventlog.Event{}, fmt.Errorf("decode loki event timestamp: %w", err)
	}
	line := map[string]any{}
	if err := json.Unmarshal([]byte(value[1]), &line); err != nil {
		return eventlog.Event{}, fmt.Errorf("decode loki event line: %w", err)
	}

	fields := stringMapFromAny(line["fields"])
	if len(fields) == 0 {
		fields = stringMapFromAny(line["standard_values"])
	}
	eventValues := mapFromAny(line["event"])
	eventLabels := stringMapFromAny(eventValues["labels"])
	raw := mapFromAny(line["raw"])
	rawStored := boolValue(line["raw_stored"], len(raw) > 0)

	event := eventlog.Event{
		Timestamp:          time.Unix(0, timestamp).UTC(),
		ID:                 stringValue(line["id"]),
		ReceivedAt:         stringValue(line["received_at"]),
		Namespace:          firstNonEmpty(stringValue(line["namespace"]), stream["namespace"]),
		Provider:           firstNonEmpty(stringValue(line["provider"]), stream["provider"]),
		ParseStatus:        firstNonEmpty(stringValue(line["parse_status"]), stream["parse_status"]),
		ErrorMessage:       stringValue(line["error_message"]),
		EventBuildRuleID:   stringValue(line["event_build_rule_id"]),
		EventBuildRuleName: stringValue(line["event_build_rule_name"]),
		DedupKey:           stringValue(line["dedup_key"]),
		GroupKey:           stringValue(line["group_key"]),
		StormKey:           stringValue(line["storm_key"]),
		DedupStatus:        firstNonEmpty(stringValue(line["dedup_status"]), stream["dedup_status"]),
		DuplicateCount:     intValue(line["duplicate_count"]),
		AlertName:          firstNonEmpty(fields["alert_name"], stringValue(eventValues["alert_name"])),
		Status:             firstNonEmpty(fields["status"], stringValue(eventValues["status"]), stream["status"]),
		Severity:           firstNonEmpty(fields["severity"], stringValue(eventValues["severity"]), stream["severity"]),
		Instance:           firstNonEmpty(fields["labels.instance"], eventLabels["instance"]),
		Summary:            firstNonEmpty(fields["summary"], stringValue(eventValues["summary"])),
		Fields:             fields,
		RawStored:          rawStored,
		Raw:                raw,
		Labels:             copyStringMap(stream),
	}
	return event, nil
}

func boolValue(value any, fallback bool) bool {
	result, ok := value.(bool)
	if !ok {
		return fallback
	}
	return result
}

func mapFromAny(value any) map[string]any {
	result := map[string]any{}
	source, ok := value.(map[string]any)
	if !ok {
		return result
	}
	for key, item := range source {
		result[key] = item
	}
	return result
}

func stringMapFromAny(value any) map[string]string {
	result := map[string]string{}
	source, ok := value.(map[string]any)
	if !ok {
		return result
	}
	for key, item := range source {
		if str := stringValue(item); str != "" {
			result[key] = str
		}
	}
	return result
}

func copyStringMap(source map[string]string) map[string]string {
	result := map[string]string{}
	for key, value := range source {
		result[key] = value
	}
	return result
}

func stringValue(value any) string {
	switch item := value.(type) {
	case string:
		return item
	case json.Number:
		return item.String()
	case float64:
		if item == float64(int64(item)) {
			return strconv.FormatInt(int64(item), 10)
		}
		return strconv.FormatFloat(item, 'f', -1, 64)
	case int64:
		return strconv.FormatInt(item, 10)
	case int:
		return strconv.Itoa(item)
	default:
		return ""
	}
}

func intValue(value any) int {
	switch item := value.(type) {
	case int:
		return item
	case int64:
		return int(item)
	case float64:
		return int(item)
	case json.Number:
		value, err := strconv.Atoi(item.String())
		if err != nil {
			return 0
		}
		return value
	default:
		return 0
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
