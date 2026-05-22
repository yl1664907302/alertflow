package loki

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yl1664907302/alertflow/backend/internal/config"
	"github.com/yl1664907302/alertflow/backend/internal/domain/alert"
	"github.com/yl1664907302/alertflow/backend/internal/domain/eventlog"
	"github.com/yl1664907302/alertflow/backend/internal/domain/message"
)

func TestClientWritesMessageToPushAPI(t *testing.T) {
	var received pushRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/custom/push" {
			t.Fatalf("path = %s, want /custom/push", r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("content-type = %q, want application/json", r.Header.Get("Content-Type"))
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := NewClient(config.LokiConfig{
		Enabled:  true,
		BaseURL:  server.URL,
		PushPath: "/custom/push",
	}, WithHTTPClient(server.Client()))

	err := client.WriteMessage(context.Background(), message.Message{
		ID:             12,
		Namespace:      "payment-prod",
		Provider:       "generic",
		ParseStatus:    message.ParseSuccess,
		DedupKey:       "payment-prod|ApiHighErrorRate|checkout-api-1",
		GroupKey:       "payment-prod|ApiHighErrorRate|critical",
		StormKey:       "payment-prod|ApiHighErrorRate",
		DedupStatus:    message.DedupDuplicate,
		DuplicateCount: 3,
		Event: &alert.Event{
			AlertName: "ApiHighErrorRate",
			Status:    "firing",
			Severity:  "critical",
			Labels: map[string]string{
				"instance": "checkout-api-1",
			},
		},
		Raw:        map[string]any{"alertname": "ApiHighErrorRate"},
		ReceivedAt: time.Unix(1710000000, 123).UTC(),
	})
	if err != nil {
		t.Fatalf("WriteMessage() error = %v", err)
	}

	if len(received.Streams) != 1 {
		t.Fatalf("streams = %d, want 1", len(received.Streams))
	}
	stream := received.Streams[0]
	if stream.Stream["app"] != "alertflow" || stream.Stream["namespace"] != "payment-prod" || stream.Stream["parse_status"] != "success" {
		t.Fatalf("labels = %+v", stream.Stream)
	}
	if _, exists := stream.Stream["service_name"]; exists {
		t.Fatalf("service_name should not be injected when the event has no service_name field: %+v", stream.Stream)
	}
	if stream.Stream["dedup_status"] != "duplicate" {
		t.Fatalf("dedup_status label = %q, want duplicate", stream.Stream["dedup_status"])
	}
	if got := stream.Values[0][0]; got != "1710000000000000123" {
		t.Fatalf("timestamp = %q, want 1710000000000000123", got)
	}

	var line map[string]any
	if err := json.Unmarshal([]byte(stream.Values[0][1]), &line); err != nil {
		t.Fatalf("decode log line: %v", err)
	}
	values, ok := line["fields"].(map[string]any)
	if !ok {
		t.Fatalf("fields missing from line: %+v", line)
	}
	if _, exists := line["standard_values"]; exists {
		t.Fatalf("standard_values should not be written to new Loki lines: %+v", line)
	}
	if _, exists := line["event"]; exists {
		t.Fatalf("event should not be written to new Loki lines: %+v", line)
	}
	if _, exists := line["raw"]; exists {
		t.Fatalf("successful events should not store raw payloads: %+v", line)
	}
	if line["raw_stored"] != false {
		t.Fatalf("raw_stored = %v, want false", line["raw_stored"])
	}
	if line["dedup_key"] != "payment-prod|ApiHighErrorRate|checkout-api-1" || line["group_key"] != "payment-prod|ApiHighErrorRate|critical" || line["storm_key"] != "payment-prod|ApiHighErrorRate" {
		t.Fatalf("event keys = %+v", line)
	}
	if line["dedup_status"] != "duplicate" || line["duplicate_count"] != float64(3) {
		t.Fatalf("event mark = %v/%v, want duplicate/3", line["dedup_status"], line["duplicate_count"])
	}
	if _, exists := values["namespace"]; exists {
		t.Fatalf("fields should not duplicate namespace: %+v", values)
	}
	if _, exists := values["provider"]; exists {
		t.Fatalf("fields should not duplicate provider: %+v", values)
	}
	if values["alert_name"] != "ApiHighErrorRate" || values["labels.instance"] != "checkout-api-1" {
		t.Fatalf("fields = %+v", values)
	}
}

func TestClientWritesFailedMessageWithRawPayload(t *testing.T) {
	var received pushRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := NewClient(config.LokiConfig{
		Enabled:  true,
		BaseURL:  server.URL,
		PushPath: "/loki/api/v1/push",
	}, WithHTTPClient(server.Client()))

	err := client.WriteMessage(context.Background(), message.Message{
		ID:           13,
		Namespace:    "payment-prod",
		Provider:     "generic",
		ParseStatus:  message.ParseFailed,
		ErrorMessage: "missing field $.alerts",
		Raw:          map[string]any{"receiver": "alertflow", "alerts": []any{}},
		ReceivedAt:   time.Unix(1710000001, 0).UTC(),
	})
	if err != nil {
		t.Fatalf("WriteMessage() error = %v", err)
	}

	var line map[string]any
	if err := json.Unmarshal([]byte(received.Streams[0].Values[0][1]), &line); err != nil {
		t.Fatalf("decode log line: %v", err)
	}
	if line["raw_stored"] != true {
		t.Fatalf("raw_stored = %v, want true", line["raw_stored"])
	}
	if line["parse_status"] != "failed" || line["error_message"] != "missing field $.alerts" {
		t.Fatalf("failed line metadata = %+v", line)
	}
	if fields, ok := line["fields"].(map[string]any); !ok || len(fields) != 0 {
		t.Fatalf("failed events should store empty fields, got %+v", line["fields"])
	}
	if _, exists := line["standard_values"]; exists {
		t.Fatalf("standard_values should not be written to failed Loki lines: %+v", line)
	}
	if _, exists := line["event"]; exists {
		t.Fatalf("event should not be written to failed Loki lines: %+v", line)
	}
	raw, ok := line["raw"].(map[string]any)
	if !ok {
		t.Fatalf("failed events should store raw payload, got %+v", line)
	}
	if raw["receiver"] != "alertflow" {
		t.Fatalf("raw = %+v", raw)
	}
}

func TestClientSkipsWriteWhenDisabled(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := NewClient(config.LokiConfig{
		Enabled: false,
		BaseURL: server.URL,
	}, WithHTTPClient(server.Client()))

	if err := client.WriteMessage(context.Background(), message.Message{}); err != nil {
		t.Fatalf("WriteMessage() error = %v", err)
	}
	if called {
		t.Fatalf("server was called for disabled loki client")
	}
}

func TestClientQueriesAlertEventsFromRangeAPI(t *testing.T) {
	queryStart := time.Unix(1710000000, 0).UTC()
	queryEnd := queryStart.Add(time.Hour)
	var rawQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/custom/query_range" {
			t.Fatalf("path = %s, want /custom/query_range", r.URL.Path)
		}
		rawQuery = r.URL.Query().Get("query")
		if !strings.Contains(rawQuery, `app="alertflow"`) || !strings.Contains(rawQuery, `namespace="payment-prod"`) {
			t.Fatalf("query = %q", rawQuery)
		}
		if r.URL.Query().Get("direction") != "backward" {
			t.Fatalf("direction = %q, want backward", r.URL.Query().Get("direction"))
		}
		if r.URL.Query().Get("limit") != "25" {
			t.Fatalf("limit = %q, want 25", r.URL.Query().Get("limit"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"status": "success",
			"data": {
				"resultType": "streams",
				"result": [
					{
						"stream": {
							"app": "alertflow",
							"namespace": "payment-prod",
							"provider": "generic",
							"parse_status": "success",
							"status": "firing",
							"severity": "critical"
						},
						"values": [
							[
								"1710000000123456789",
								"{\"id\":42,\"namespace\":\"payment-prod\",\"provider\":\"generic\",\"parse_status\":\"success\",\"dedup_key\":\"payment-prod|HighCPU|10.0.1.2:9100\",\"group_key\":\"payment-prod|HighCPU|critical\",\"storm_key\":\"payment-prod|HighCPU\",\"dedup_status\":\"first\",\"duplicate_count\":1,\"received_at\":\"2024-03-09T16:00:00Z\",\"raw_stored\":false,\"fields\":{\"alert_name\":\"HighCPU\",\"status\":\"firing\",\"severity\":\"critical\",\"labels.instance\":\"10.0.1.2:9100\",\"summary\":\"CPU high\"}}"
							]
						]
					}
				]
			}
		}`))
	}))
	defer server.Close()

	client := NewClient(config.LokiConfig{
		Enabled:        true,
		BaseURL:        server.URL,
		QueryRangePath: "/custom/query_range",
	}, WithHTTPClient(server.Client()))

	events, err := client.QueryEvents(context.Background(), eventlog.Query{
		Namespace: "payment-prod",
		Start:     queryStart,
		End:       queryEnd,
		Limit:     25,
	})
	if err != nil {
		t.Fatalf("QueryEvents() error = %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	event := events[0]
	if event.Timestamp.UnixNano() != 1710000000123456789 {
		t.Fatalf("timestamp = %d", event.Timestamp.UnixNano())
	}
	if event.Namespace != "payment-prod" || event.Provider != "generic" || event.ParseStatus != "success" {
		t.Fatalf("event identity = %+v", event)
	}
	if event.AlertName != "HighCPU" || event.Status != "firing" || event.Severity != "critical" || event.Instance != "10.0.1.2:9100" {
		t.Fatalf("event fields = %+v", event)
	}
	if event.RawStored {
		t.Fatalf("raw stored = true, want false")
	}
	if event.DedupKey != "payment-prod|HighCPU|10.0.1.2:9100" || event.GroupKey != "payment-prod|HighCPU|critical" || event.StormKey != "payment-prod|HighCPU" {
		t.Fatalf("event keys = %+v", event)
	}
	if event.DedupStatus != message.DedupFirst || event.DuplicateCount != 1 {
		t.Fatalf("event mark = %q/%d, want first/1", event.DedupStatus, event.DuplicateCount)
	}
	if event.Fields["alert_name"] != "HighCPU" || event.Fields["labels.instance"] != "10.0.1.2:9100" {
		t.Fatalf("fields = %+v", event.Fields)
	}
	if len(event.Raw) != 0 {
		t.Fatalf("successful events should not return raw payload, got %+v", event.Raw)
	}
}

func TestClientUsesCustomQueryForAlertEvents(t *testing.T) {
	var rawQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawQuery = r.URL.Query().Get("query")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":{"result":[]}}`))
	}))
	defer server.Close()

	client := NewClient(config.LokiConfig{
		Enabled:        true,
		BaseURL:        server.URL,
		QueryRangePath: "/loki/api/v1/query_range",
	}, WithHTTPClient(server.Client()))

	_, err := client.QueryEvents(context.Background(), eventlog.Query{
		Query:     `{app="alertflow"} | json | fields_alert_name="HighCPU"`,
		Namespace: "payment-prod",
		Limit:     10,
	})
	if err != nil {
		t.Fatalf("QueryEvents() error = %v", err)
	}
	want := `{app="alertflow"} | json | fields_alert_name="HighCPU"`
	if rawQuery != want {
		t.Fatalf("query = %q, want %q", rawQuery, want)
	}
	if strings.Contains(rawQuery, `namespace="payment-prod"`) {
		t.Fatalf("custom query should not be mixed with generated namespace filter: %q", rawQuery)
	}
}

func TestClientRejectsInvalidCustomQueryBeforeCallingLoki(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(config.LokiConfig{
		Enabled:        true,
		BaseURL:        server.URL,
		QueryRangePath: "/loki/api/v1/query_range",
	}, WithHTTPClient(server.Client()))

	_, err := client.QueryEvents(context.Background(), eventlog.Query{
		Query: `{app="alertflow"`,
	})
	if err == nil {
		t.Fatal("QueryEvents() should reject invalid custom query")
	}
	var syntaxErr eventlog.QuerySyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("error = %T %v, want QuerySyntaxError", err, err)
	}
	if called {
		t.Fatalf("invalid custom query should not call loki")
	}
}

func TestClientMapsLokiBadRequestToQuerySyntaxError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"status":"error","error":"parse error at line 1, col 18"}`))
	}))
	defer server.Close()

	client := NewClient(config.LokiConfig{
		Enabled:        true,
		BaseURL:        server.URL,
		QueryRangePath: "/loki/api/v1/query_range",
	}, WithHTTPClient(server.Client()))

	_, err := client.QueryEvents(context.Background(), eventlog.Query{
		Query: `{app="alertflow"} | bad`,
	})
	if err == nil {
		t.Fatal("QueryEvents() should return loki syntax error")
	}
	var syntaxErr eventlog.QuerySyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("error = %T %v, want QuerySyntaxError", err, err)
	}
	if !strings.Contains(syntaxErr.Error(), "parse error") {
		t.Fatalf("syntax error = %q, want loki parse message", syntaxErr.Error())
	}
}

func TestClientQueriesLabelSuggestionsFromLoki(t *testing.T) {
	queryStart := time.Unix(1710000000, 0).UTC()
	queryEnd := queryStart.Add(time.Hour)
	var requestedPath string
	var requestedStart string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPath = r.URL.Path
		requestedStart = r.URL.Query().Get("start")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":["namespace","severity","status"]}`))
	}))
	defer server.Close()

	client := NewClient(config.LokiConfig{
		Enabled: true,
		BaseURL: server.URL,
	}, WithHTTPClient(server.Client()))

	items, err := client.QuerySuggestions(context.Background(), eventlog.SuggestionQuery{
		Kind:   "label",
		Prefix: "se",
		Start:  queryStart,
		End:    queryEnd,
		Limit:  10,
	})
	if err != nil {
		t.Fatalf("QuerySuggestions() error = %v", err)
	}
	if requestedPath != "/loki/api/v1/labels" {
		t.Fatalf("path = %q, want labels endpoint", requestedPath)
	}
	if requestedStart != "1710000000000000000" {
		t.Fatalf("start = %q, want unix nano", requestedStart)
	}
	if got, want := strings.Join(items, ","), "severity"; got != want {
		t.Fatalf("suggestions = %q, want %q", got, want)
	}
}

func TestClientHidesInternalLabelsForEmptySuggestionPrefix(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":["__stream_shard__","app","namespace"]}`))
	}))
	defer server.Close()

	client := NewClient(config.LokiConfig{
		Enabled: true,
		BaseURL: server.URL,
	}, WithHTTPClient(server.Client()))

	items, err := client.QuerySuggestions(context.Background(), eventlog.SuggestionQuery{
		Kind:  "label",
		Limit: 10,
	})
	if err != nil {
		t.Fatalf("QuerySuggestions() error = %v", err)
	}
	if got, want := strings.Join(items, ","), "app,namespace"; got != want {
		t.Fatalf("suggestions = %q, want %q", got, want)
	}
}

func TestClientHidesDeprecatedSyntheticServiceNameSuggestion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":["app","service_name","severity"]}`))
	}))
	defer server.Close()

	client := NewClient(config.LokiConfig{
		Enabled: true,
		BaseURL: server.URL,
	}, WithHTTPClient(server.Client()))

	items, err := client.QuerySuggestions(context.Background(), eventlog.SuggestionQuery{
		Kind:   "label",
		Prefix: "se",
		Limit:  10,
	})
	if err != nil {
		t.Fatalf("QuerySuggestions() error = %v", err)
	}
	if got, want := strings.Join(items, ","), "severity"; got != want {
		t.Fatalf("suggestions = %q, want %q", got, want)
	}
}

func TestClientQueriesLabelValueSuggestionsFromLoki(t *testing.T) {
	var requestedPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":["prod","test01","test02"]}`))
	}))
	defer server.Close()

	client := NewClient(config.LokiConfig{
		Enabled: true,
		BaseURL: server.URL,
	}, WithHTTPClient(server.Client()))

	items, err := client.QuerySuggestions(context.Background(), eventlog.SuggestionQuery{
		Kind:   "label_value",
		Label:  "namespace",
		Prefix: "test",
		Limit:  1,
	})
	if err != nil {
		t.Fatalf("QuerySuggestions() error = %v", err)
	}
	if requestedPath != "/loki/api/v1/label/namespace/values" {
		t.Fatalf("path = %q, want label values endpoint", requestedPath)
	}
	if got, want := strings.Join(items, ","), "test01"; got != want {
		t.Fatalf("suggestions = %q, want %q", got, want)
	}
}
