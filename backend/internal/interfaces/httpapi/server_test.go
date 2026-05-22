package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yl1664907302/alertflow/backend/internal/application/alerting"
	"github.com/yl1664907302/alertflow/backend/internal/application/identity"
	"github.com/yl1664907302/alertflow/backend/internal/domain/alert"
	"github.com/yl1664907302/alertflow/backend/internal/domain/alertstate"
	"github.com/yl1664907302/alertflow/backend/internal/domain/eventlog"
	"github.com/yl1664907302/alertflow/backend/internal/domain/message"
	"github.com/yl1664907302/alertflow/backend/internal/infrastructure/memory"
)

func TestServerHealthz(t *testing.T) {
	server := newTestServer()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)

	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestServerCreatesAndListsNamespaces(t *testing.T) {
	server := newTestServer()
	body := bytes.NewBufferString(`{
		"key": "payment-prod",
		"display_name": "支付生产",
		"description": "支付生产告警接入空间"
	}`)

	createRec := httptest.NewRecorder()
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/namespaces", body)
	server.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", createRec.Code, createRec.Body.String())
	}
	var createResponse NamespaceResponse
	if err := json.Unmarshal(createRec.Body.Bytes(), &createResponse); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if createResponse.Key != "payment-prod" {
		t.Fatalf("key = %q", createResponse.Key)
	}
	if createResponse.DisplayName != "支付生产" {
		t.Fatalf("display_name = %q", createResponse.DisplayName)
	}
	if createResponse.Description != "支付生产告警接入空间" {
		t.Fatalf("description = %q", createResponse.Description)
	}
	if createResponse.WebhookRoute != "/api/v1/webhooks/payment-prod" {
		t.Fatalf("webhook_route = %q", createResponse.WebhookRoute)
	}
	if createResponse.Enabled {
		t.Fatal("new namespace should be disabled by default")
	}

	listRec := httptest.NewRecorder()
	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/namespaces", nil)
	server.ServeHTTP(listRec, listReq)

	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d", listRec.Code)
	}
	var response struct {
		Items []NamespaceResponse `json:"items"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(response.Items) != 1 {
		t.Fatalf("namespace count = %d, want 1", len(response.Items))
	}
	if response.Items[0].Name != "payment-prod" {
		t.Fatalf("namespace name = %q", response.Items[0].Name)
	}
	if response.Items[0].WebhookRoute != "/api/v1/webhooks/payment-prod" {
		t.Fatalf("listed webhook_route = %q", response.Items[0].WebhookRoute)
	}
	if response.Items[0].Enabled {
		t.Fatal("listed new namespace should be disabled by default")
	}
}

func TestServerRejectsStartingNamespaceWithoutEnabledEventRule(t *testing.T) {
	server := newTestServer()
	body := bytes.NewBufferString(`{
		"key": "ops",
		"display_name": "测试空间",
		"description": "测试空间"
	}`)
	createRec := httptest.NewRecorder()
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/namespaces", body)
	server.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", createRec.Code, createRec.Body.String())
	}

	enableRec := httptest.NewRecorder()
	enableReq := httptest.NewRequest(http.MethodPut, "/api/v1/namespaces/ops/enabled", bytes.NewBufferString(`{"enabled": true}`))
	server.ServeHTTP(enableRec, enableReq)
	if enableRec.Code != http.StatusConflict {
		t.Fatalf("enable status = %d, body = %s", enableRec.Code, enableRec.Body.String())
	}
	if !strings.Contains(enableRec.Body.String(), "没有启用规则无法启动") {
		t.Fatalf("enable response = %s, want missing enabled rule reason", enableRec.Body.String())
	}
}

func TestServerIngestsWebhookUsingNamespaceMapping(t *testing.T) {
	server := newTestServer()
	createNamespace(t, server)

	payload := bytes.NewBufferString(`{
		"alarm": {"name": "HighCPU", "state": "ALARM", "level": "P0"},
		"service": {"name": "payment"},
		"host": {"ip": "10.0.1.2"}
	}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/payment-prod", payload)

	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var response IngestResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Event.AlertName != "HighCPU" {
		t.Fatalf("alert_name = %q", response.Event.AlertName)
	}
	if response.Event.Status != "firing" {
		t.Fatalf("status = %q", response.Event.Status)
	}
	if response.Keys.DedupRaw != "payment-prod|HighCPU|payment|10.0.1.2" {
		t.Fatalf("dedup raw = %q", response.Keys.DedupRaw)
	}

	messagesRec := httptest.NewRecorder()
	messagesReq := httptest.NewRequest(http.MethodGet, "/api/v1/namespaces/payment-prod/messages?limit=5", nil)
	server.ServeHTTP(messagesRec, messagesReq)
	if messagesRec.Code != http.StatusOK {
		t.Fatalf("messages status = %d, body = %s", messagesRec.Code, messagesRec.Body.String())
	}
	var messagesResponse struct {
		Items []NamespaceMessageResponse `json:"items"`
	}
	if err := json.Unmarshal(messagesRec.Body.Bytes(), &messagesResponse); err != nil {
		t.Fatalf("decode messages response: %v", err)
	}
	if len(messagesResponse.Items) != 1 {
		t.Fatalf("message count = %d, want 1", len(messagesResponse.Items))
	}
	if messagesResponse.Items[0].StandardValues["alert_name"] != "HighCPU" {
		t.Fatalf("standard alert_name = %q", messagesResponse.Items[0].StandardValues["alert_name"])
	}
	if messagesResponse.Items[0].EventBuildRuleID != "default" || messagesResponse.Items[0].EventBuildRuleName != "默认生成规则" {
		t.Fatalf("message rule = %q/%q, want default/默认生成规则", messagesResponse.Items[0].EventBuildRuleID, messagesResponse.Items[0].EventBuildRuleName)
	}
}

func TestServerListsNamespacesWithTodayMessageStats(t *testing.T) {
	server := newTestServer()
	createNamespace(t, server)

	successPayload := bytes.NewBufferString(`{
		"alarm": {"name": "HighCPU", "state": "ALARM", "level": "P0"},
		"service": {"name": "payment"},
		"host": {"ip": "10.0.1.2"}
	}`)
	successRec := httptest.NewRecorder()
	successReq := httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/payment-prod", successPayload)
	server.ServeHTTP(successRec, successReq)
	if successRec.Code != http.StatusAccepted {
		t.Fatalf("success ingest status = %d, body = %s", successRec.Code, successRec.Body.String())
	}

	failedPayload := bytes.NewBufferString(`{
		"alarm": {"name": "MissingSeverity", "state": "ALARM"},
		"service": {"name": "payment"},
		"host": {"ip": "10.0.1.3"}
	}`)
	failedRec := httptest.NewRecorder()
	failedReq := httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/payment-prod", failedPayload)
	server.ServeHTTP(failedRec, failedReq)
	if failedRec.Code == http.StatusAccepted {
		t.Fatalf("failed ingest unexpectedly succeeded, body = %s", failedRec.Body.String())
	}

	listRec := httptest.NewRecorder()
	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/namespaces", nil)
	server.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", listRec.Code, listRec.Body.String())
	}
	var response struct {
		Items []NamespaceResponse `json:"items"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(response.Items) != 1 {
		t.Fatalf("namespace count = %d, want 1", len(response.Items))
	}
	if response.Items[0].ReceivedToday != 2 {
		t.Fatalf("received_today = %d, want 2", response.Items[0].ReceivedToday)
	}
	if response.Items[0].FailedToday != 1 {
		t.Fatalf("failed_today = %d, want 1", response.Items[0].FailedToday)
	}
}

func TestStartOfTodayUsesLocalDayAsUTCInstant(t *testing.T) {
	location := time.FixedZone("Asia/Shanghai", 8*60*60)
	now := time.Date(2026, 5, 21, 14, 30, 0, 0, location)

	got := startOfTodayInLocation(now, location)
	want := time.Date(2026, 5, 20, 16, 0, 0, 0, time.UTC)

	if !got.Equal(want) {
		t.Fatalf("startOfToday = %v, want %v", got, want)
	}
	if got.Location() != time.UTC {
		t.Fatalf("startOfToday location = %v, want UTC", got.Location())
	}
}

func TestServerListsStandardFieldsAndUpdatesMapping(t *testing.T) {
	server := newTestServer()
	createNamespace(t, server)

	fieldsRec := httptest.NewRecorder()
	fieldsReq := httptest.NewRequest(http.MethodGet, "/api/v1/standard-fields", nil)
	server.ServeHTTP(fieldsRec, fieldsReq)
	if fieldsRec.Code != http.StatusOK {
		t.Fatalf("fields status = %d, body = %s", fieldsRec.Code, fieldsRec.Body.String())
	}
	var fieldsResponse struct {
		Items []StandardFieldResponse `json:"items"`
	}
	if err := json.Unmarshal(fieldsRec.Body.Bytes(), &fieldsResponse); err != nil {
		t.Fatalf("decode fields response: %v", err)
	}
	if len(fieldsResponse.Items) == 0 {
		t.Fatal("standard fields should not be empty")
	}

	body := bytes.NewBufferString(`{
		"array_path": "$.alerts",
		"mapping": {
			"alert_name": "$.labels.alertname",
			"status": "$.status",
			"severity": "$.labels.severity"
		}
	}`)
	updateRec := httptest.NewRecorder()
	updateReq := httptest.NewRequest(http.MethodPut, "/api/v1/namespaces/payment-prod/mapping", body)
	server.ServeHTTP(updateRec, updateReq)
	if updateRec.Code != http.StatusOK {
		t.Fatalf("update mapping status = %d, body = %s", updateRec.Code, updateRec.Body.String())
	}
	var updateResponse NamespaceResponse
	if err := json.Unmarshal(updateRec.Body.Bytes(), &updateResponse); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if updateResponse.Mapping["alert_name"] != "$.labels.alertname" {
		t.Fatalf("mapping alert_name = %q", updateResponse.Mapping["alert_name"])
	}
	if updateResponse.ArrayPath != "$.alerts" {
		t.Fatalf("array path = %q, want $.alerts", updateResponse.ArrayPath)
	}
}

func TestServerListsAlertEventsFromEventReader(t *testing.T) {
	reader := &stubEventReader{
		events: []eventlog.Event{
			{
				Timestamp:   time.Date(2024, 3, 9, 16, 0, 0, 123, time.UTC),
				ID:          "42",
				Namespace:   "payment-prod",
				Provider:    "generic",
				ParseStatus: "success",
				AlertName:   "HighCPU",
				Status:      "firing",
				Severity:    "critical",
				Instance:    "10.0.1.2:9100",
				Summary:     "CPU high",
				Fields:      map[string]string{"alert_name": "HighCPU"},
				RawStored:   true,
				Raw:         map[string]any{"rule_name": "HighCPU"},
			},
		},
	}
	server := NewServer(alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithEventReader(reader),
	))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/alert-events?namespace=payment-prod&status=firing&severity=critical&limit=25&query=%7Bapp%3D%22alertflow%22%7D%20%7C%20json", nil)
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if reader.query.Namespace != "payment-prod" || reader.query.Status != "firing" || reader.query.Severity != "critical" {
		t.Fatalf("query = %+v", reader.query)
	}
	if reader.query.Limit != 25 {
		t.Fatalf("limit = %d, want 25", reader.query.Limit)
	}
	if reader.query.Query != `{app="alertflow"} | json` {
		t.Fatalf("custom query = %q", reader.query.Query)
	}
	var response struct {
		Items []AlertEventResponse `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(response.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(response.Items))
	}
	if response.Items[0].AlertName != "HighCPU" || response.Items[0].Namespace != "payment-prod" {
		t.Fatalf("event response = %+v", response.Items[0])
	}
	if response.Items[0].Timestamp != "2024-03-09T16:00:00Z" {
		t.Fatalf("timestamp = %q", response.Items[0].Timestamp)
	}
	if response.Items[0].ReceivedAt != "2024-03-09T16:00:00Z" {
		t.Fatalf("received_at = %q", response.Items[0].ReceivedAt)
	}
	if response.Items[0].Fields["alert_name"] != "HighCPU" {
		t.Fatalf("fields = %+v", response.Items[0].Fields)
	}
	if !response.Items[0].RawStored || response.Items[0].Raw["rule_name"] != "HighCPU" {
		t.Fatalf("raw fields = stored %v raw %+v", response.Items[0].RawStored, response.Items[0].Raw)
	}
}

func TestServerAcknowledgesAlertEventByDedupKey(t *testing.T) {
	dedupKey := "payment-prod|HighCPU|10.0.1.2"
	reader := &stubEventReader{
		events: []eventlog.Event{
			{
				Timestamp:   time.Date(2026, 5, 22, 10, 0, 0, 0, time.UTC),
				ID:          "42",
				Namespace:   "payment-prod",
				Provider:    "generic",
				ParseStatus: message.ParseSuccess,
				DedupKey:    dedupKey,
				AlertName:   "HighCPU",
				Status:      "firing",
				Severity:    "critical",
				Fields:      map[string]string{"alert_name": "HighCPU"},
			},
		},
	}
	identityService := newIdentityServiceForTest(t)
	server := NewServer(
		alerting.NewService(
			memory.NewNamespaceRepository(),
			alerting.WithEventReader(reader),
			alerting.WithAlertStateRepository(memory.NewAlertStateRepository()),
		),
		WithIdentityService(identityService),
	)
	token := loginForTest(t, server)

	ackRec := httptest.NewRecorder()
	ackReq := authedRequest(http.MethodPost, "/api/v1/alert-events/acknowledgement", `{"namespace":"payment-prod","dedup_key":"`+dedupKey+`"}`, token)
	server.ServeHTTP(ackRec, ackReq)
	if ackRec.Code != http.StatusOK {
		t.Fatalf("ack status = %d, body = %s", ackRec.Code, ackRec.Body.String())
	}
	var ackResponse AlertStateResponse
	if err := json.Unmarshal(ackRec.Body.Bytes(), &ackResponse); err != nil {
		t.Fatalf("decode ack response: %v", err)
	}
	if !ackResponse.Acknowledged || ackResponse.AcknowledgedByName != "系统管理员" || ackResponse.AcknowledgedAt == "" {
		t.Fatalf("ack response = %+v", ackResponse)
	}

	listRec := httptest.NewRecorder()
	listReq := authedRequest(http.MethodGet, "/api/v1/alert-events?namespace=payment-prod", "", token)
	server.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", listRec.Code, listRec.Body.String())
	}
	var listResponse struct {
		Items []AlertEventResponse `json:"items"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResponse); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(listResponse.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(listResponse.Items))
	}
	if !listResponse.Items[0].Acknowledged || listResponse.Items[0].AcknowledgedByName != "系统管理员" {
		t.Fatalf("listed ack state = %+v", listResponse.Items[0])
	}

	unackRec := httptest.NewRecorder()
	unackReq := authedRequest(http.MethodDelete, "/api/v1/alert-events/acknowledgement", `{"namespace":"payment-prod","dedup_key":"`+dedupKey+`"}`, token)
	server.ServeHTTP(unackRec, unackReq)
	if unackRec.Code != http.StatusOK {
		t.Fatalf("unack status = %d, body = %s", unackRec.Code, unackRec.Body.String())
	}
	var unackResponse AlertStateResponse
	if err := json.Unmarshal(unackRec.Body.Bytes(), &unackResponse); err != nil {
		t.Fatalf("decode unack response: %v", err)
	}
	if unackResponse.Acknowledged || unackResponse.AcknowledgedByUserID != 0 || unackResponse.AcknowledgedAt != "" {
		t.Fatalf("unack response = %+v", unackResponse)
	}
}

func TestServerListsCurrentAlerts(t *testing.T) {
	messageRepo := memory.NewMessageRepository()
	alertStateRepo := memory.NewAlertStateRepository()
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithMessageRepository(messageRepo),
		alerting.WithAlertStateRepository(alertStateRepo),
	)
	dedupKey := "ops|NodeExporterDown|10.0.1.2:9100"
	receivedAt := time.Date(2026, 5, 22, 11, 0, 0, 0, time.UTC)
	if _, err := messageRepo.Save(context.Background(), message.Message{
		Namespace:          "ops",
		Provider:           "generic",
		ParseStatus:        message.ParseSuccess,
		EventBuildRuleID:   "default",
		EventBuildRuleName: "默认生成规则",
		DedupKey:           dedupKey,
		DedupStatus:        message.DedupDuplicate,
		DuplicateCount:     4,
		Event: &alert.Event{
			AlertName: "NodeExporterDown",
			Status:    "firing",
			Severity:  "critical",
			Summary:   "Node Exporter is down",
			Labels:    map[string]string{"instance": "10.0.1.2:9100"},
		},
		Raw:        map[string]any{},
		ReceivedAt: receivedAt,
	}); err != nil {
		t.Fatalf("Save message error = %v", err)
	}
	if _, err := alertStateRepo.UpsertEvent(context.Background(), alertstate.State{
		Namespace:   "ops",
		DedupKey:    dedupKey,
		Status:      alertstate.StatusActive,
		LastEventAt: receivedAt,
	}); err != nil {
		t.Fatalf("UpsertEvent() error = %v", err)
	}
	server := NewServer(service)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/current-alerts?namespace=ops&status=active&limit=20", nil)
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var response struct {
		Items []CurrentAlertResponse `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(response.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(response.Items))
	}
	item := response.Items[0]
	if item.AlertName != "NodeExporterDown" || item.Namespace != "ops" || item.Instance != "10.0.1.2:9100" {
		t.Fatalf("current alert response = %+v", item)
	}
	if item.DuplicateCount != 4 || item.Status != alertstate.StatusActive {
		t.Fatalf("current alert status = %+v", item)
	}
}

func TestServerReturnsCurrentAlertSummaryFromAllNamespaceMessages(t *testing.T) {
	messageRepo := memory.NewMessageRepository()
	service := alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithMessageRepository(messageRepo),
	)
	now := time.Date(2026, 5, 22, 11, 0, 0, 0, time.UTC)
	for _, item := range []message.Message{
		{Namespace: "ops", ParseStatus: message.ParseSuccess, Event: &alert.Event{Status: "firing"}, ReceivedAt: now},
		{Namespace: "ops", ParseStatus: message.ParseSuccess, Event: &alert.Event{Status: "resolved"}, ReceivedAt: now.Add(-time.Minute)},
		{Namespace: "ops", ParseStatus: message.ParseFailed, ReceivedAt: now.Add(-2 * time.Minute)},
		{Namespace: "ops", ParseStatus: message.ParseSuccess, Event: &alert.Event{Status: "firing"}, ReceivedAt: now.Add(-3 * time.Minute)},
		{Namespace: "ops", ParseStatus: message.ParseSuccess, Event: &alert.Event{Status: "firing"}, ReceivedAt: now.Add(-4 * time.Minute)},
		{Namespace: "db", ParseStatus: message.ParseSuccess, Event: &alert.Event{Status: "firing"}, ReceivedAt: now.Add(-5 * time.Minute)},
	} {
		if _, err := messageRepo.Save(context.Background(), item); err != nil {
			t.Fatalf("Save() error = %v", err)
		}
	}
	server := NewServer(service)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/current-alerts/summary", nil)
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var response CurrentAlertSummaryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Total != 6 || response.Success != 5 || response.Failed != 1 || response.Firing != 4 || response.Resolved != 1 || len(response.Namespaces) != 2 {
		t.Fatalf("summary response = %+v", response)
	}
	if response.Namespaces[0].Namespace != "ops" || response.Namespaces[0].Total != 5 || response.Namespaces[0].Failed != 1 || response.Namespaces[0].Firing != 3 {
		t.Fatalf("namespace summary = %+v", response.Namespaces)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/current-alerts/summary?namespace=ops", nil)
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("filtered status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var filtered CurrentAlertSummaryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &filtered); err != nil {
		t.Fatalf("decode filtered response: %v", err)
	}
	if filtered.Total != 5 || filtered.Success != 4 || filtered.Failed != 1 || filtered.Firing != 3 || filtered.Resolved != 1 || len(filtered.Namespaces) != 1 {
		t.Fatalf("filtered summary response = %+v", filtered)
	}
	if filtered.Namespaces[0].Namespace != "ops" {
		t.Fatalf("filtered namespaces = %+v", filtered.Namespaces)
	}
}

func TestServerReturnsBadRequestForAlertEventQuerySyntaxError(t *testing.T) {
	reader := &stubEventReader{
		err: eventlog.QuerySyntaxError{Message: "LokiSQL 语法错误：parse error at line 1"},
	}
	server := NewServer(alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithEventReader(reader),
	))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/alert-events?query=%7Bapp%3D%22alertflow%22", nil)
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "LokiSQL 语法错误") {
		t.Fatalf("body = %s, want syntax error", rec.Body.String())
	}
}

func TestServerListsAlertEventSuggestionsFromLoki(t *testing.T) {
	reader := &stubEventReader{
		suggestions: []string{"namespace", "severity"},
	}
	server := NewServer(alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithEventReader(reader),
	))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/alert-events/suggestions?kind=label&prefix=se&limit=5", nil)
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if reader.suggestionQuery.Kind != "label" || reader.suggestionQuery.Prefix != "se" || reader.suggestionQuery.Limit != 5 {
		t.Fatalf("suggestion query = %+v", reader.suggestionQuery)
	}
	var response struct {
		Items []string `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got, want := strings.Join(response.Items, ","), "namespace,severity"; got != want {
		t.Fatalf("items = %q, want %q", got, want)
	}
}

func TestServerUpdatesNamespaceArrayPathWithEventBuildRules(t *testing.T) {
	server := newTestServer()
	createNamespace(t, server)

	body := bytes.NewBufferString(`{
		"array_path": "$.alerts",
		"mapping": {
			"alert_name": "$.labels.alertname",
			"status": "$.status",
			"severity": "$.labels.severity"
		},
		"event_build_rules": [
			{
				"id": "default",
				"name": "默认生成规则",
				"enabled": false,
				"status": "valid",
				"array_path": "$.alerts",
				"rules": {
					"namespace": {"type": "system", "value": "namespace"},
					"provider": {"type": "const", "value": "custom"},
					"alert_name": {"type": "path", "path": "$.labels.alertname"},
					"status": {"type": "path", "path": "$.status"},
					"severity": {"type": "path", "path": "$.labels.severity"}
				}
			}
		]
	}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/namespaces/payment-prod/mapping", body)
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("update event build rules status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var response NamespaceResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if response.ArrayPath != "$.alerts" {
		t.Fatalf("array path = %q, want $.alerts", response.ArrayPath)
	}
	if len(response.EventBuildRules) != 1 {
		t.Fatalf("event build rules = %d, want 1", len(response.EventBuildRules))
	}
	if response.EventBuildRules[0].ArrayPath != "$.alerts" {
		t.Fatalf("rule array path = %q, want $.alerts", response.EventBuildRules[0].ArrayPath)
	}
}

func TestServerRejectsEnabledInvalidEventBuildRule(t *testing.T) {
	server := newTestServer()
	createNamespace(t, server)

	body := bytes.NewBufferString(`{
		"array_path": "",
		"mapping": {},
		"event_build_rules": [
			{
				"id": "default",
				"name": "默认生成规则",
				"enabled": true,
				"status": "invalid",
				"array_path": "",
				"rules": {
					"namespace": {"type": "system", "value": "namespace"},
					"provider": {"type": "const", "value": "custom"},
					"alert_name": {"type": "path", "path": "$.labels.alertname"},
					"status": {"type": "path", "path": "$.status"},
					"severity": {"type": "path", "path": "$.labels.severity"}
				}
			}
		]
	}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/namespaces/payment-prod/mapping", body)
	server.ServeHTTP(rec, req)
	if rec.Code == http.StatusOK {
		t.Fatalf("invalid event build rule should be rejected, got status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "invalid event build rule cannot be enabled") {
		t.Fatalf("invalid event build rule response = %s, want rejection reason", rec.Body.String())
	}
}

func TestServerRejectsMultipleEnabledEventBuildRules(t *testing.T) {
	server := newTestServer()
	createNamespace(t, server)

	body := bytes.NewBufferString(`{
		"array_path": "$.alerts",
		"mapping": {},
		"event_build_rules": [
			{
				"id": "default",
				"name": "默认生成规则",
				"enabled": true,
				"status": "valid",
				"array_path": "$.alerts",
				"rules": {
					"namespace": {"type": "system", "value": "namespace"},
					"provider": {"type": "const", "value": "custom"},
					"alert_name": {"type": "path", "path": "$.labels.alertname"},
					"status": {"type": "path", "path": "$.status"},
					"severity": {"type": "path", "path": "$.labels.severity"}
				}
			},
			{
				"id": "new-rule",
				"name": "新规则",
				"enabled": true,
				"status": "valid",
				"array_path": "$.alerts",
				"rules": {
					"namespace": {"type": "system", "value": "namespace"},
					"provider": {"type": "const", "value": "custom"},
					"alert_name": {"type": "path", "path": "$.labels.alertname"},
					"status": {"type": "path", "path": "$.status"},
					"severity": {"type": "path", "path": "$.labels.severity"}
				}
			}
		]
	}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/namespaces/payment-prod/mapping", body)
	server.ServeHTTP(rec, req)
	if rec.Code == http.StatusOK {
		t.Fatalf("multiple enabled event build rules should be rejected, got status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "已有启用规则无法启用") {
		t.Fatalf("multiple enabled event build rule response = %s, want enabled conflict reason", rec.Body.String())
	}
}

func TestServerUpdatesNamespaceMetadataWithoutChangingKey(t *testing.T) {
	server := newTestServer()
	createNamespace(t, server)

	body := bytes.NewBufferString(`{
		"key": "renamed-key",
		"display_name": "支付生产更新",
		"description": "更新后的描述"
	}`)
	updateRec := httptest.NewRecorder()
	updateReq := httptest.NewRequest(http.MethodPut, "/api/v1/namespaces/payment-prod", body)
	server.ServeHTTP(updateRec, updateReq)
	if updateRec.Code != http.StatusOK {
		t.Fatalf("update status = %d, body = %s", updateRec.Code, updateRec.Body.String())
	}
	var updateResponse NamespaceResponse
	if err := json.Unmarshal(updateRec.Body.Bytes(), &updateResponse); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if updateResponse.Key != "payment-prod" {
		t.Fatalf("key = %q, want payment-prod", updateResponse.Key)
	}
	if updateResponse.DisplayName != "支付生产更新" {
		t.Fatalf("display_name = %q", updateResponse.DisplayName)
	}
	if updateResponse.Description != "更新后的描述" {
		t.Fatalf("description = %q", updateResponse.Description)
	}

	listRec := httptest.NewRecorder()
	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/namespaces", nil)
	server.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", listRec.Code, listRec.Body.String())
	}
	var listResponse struct {
		Items []NamespaceResponse `json:"items"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResponse); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(listResponse.Items) != 1 {
		t.Fatalf("namespace count = %d, want 1", len(listResponse.Items))
	}
	if listResponse.Items[0].Key != "payment-prod" {
		t.Fatalf("listed key = %q, want payment-prod", listResponse.Items[0].Key)
	}
	if listResponse.Items[0].DisplayName != "支付生产更新" {
		t.Fatalf("listed display_name = %q", listResponse.Items[0].DisplayName)
	}
}

func TestServerUpdatesNamespaceEnabled(t *testing.T) {
	server := newTestServer()
	createNamespace(t, server)

	disableBody := bytes.NewBufferString(`{"enabled": false}`)
	disableRec := httptest.NewRecorder()
	disableReq := httptest.NewRequest(http.MethodPut, "/api/v1/namespaces/payment-prod/enabled", disableBody)
	server.ServeHTTP(disableRec, disableReq)
	if disableRec.Code != http.StatusOK {
		t.Fatalf("disable status = %d, body = %s", disableRec.Code, disableRec.Body.String())
	}
	var disableResponse NamespaceResponse
	if err := json.Unmarshal(disableRec.Body.Bytes(), &disableResponse); err != nil {
		t.Fatalf("decode disable response: %v", err)
	}
	if disableResponse.Enabled {
		t.Fatalf("enabled = true, want false")
	}

	listRec := httptest.NewRecorder()
	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/namespaces", nil)
	server.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", listRec.Code, listRec.Body.String())
	}
	var listResponse struct {
		Items []NamespaceResponse `json:"items"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResponse); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(listResponse.Items) != 1 {
		t.Fatalf("namespace count = %d, want 1", len(listResponse.Items))
	}
	if listResponse.Items[0].Enabled {
		t.Fatalf("listed enabled = true, want false")
	}

	ingestRec := httptest.NewRecorder()
	ingestReq := httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/payment-prod", bytes.NewBufferString(`{"name":"HighCPU"}`))
	server.ServeHTTP(ingestRec, ingestReq)
	if ingestRec.Code != http.StatusConflict {
		t.Fatalf("disabled ingest status = %d, body = %s", ingestRec.Code, ingestRec.Body.String())
	}

	enableBody := bytes.NewBufferString(`{"enabled": true}`)
	enableRec := httptest.NewRecorder()
	enableReq := httptest.NewRequest(http.MethodPut, "/api/v1/namespaces/payment-prod/enabled", enableBody)
	server.ServeHTTP(enableRec, enableReq)
	if enableRec.Code != http.StatusOK {
		t.Fatalf("enable status = %d, body = %s", enableRec.Code, enableRec.Body.String())
	}
	var enableResponse NamespaceResponse
	if err := json.Unmarshal(enableRec.Body.Bytes(), &enableResponse); err != nil {
		t.Fatalf("decode enable response: %v", err)
	}
	if !enableResponse.Enabled {
		t.Fatalf("enabled = false, want true")
	}
}

func TestServerUpdatesNamespaceDedupPolicy(t *testing.T) {
	server := newTestServer()
	createNamespace(t, server)

	body := bytes.NewBufferString(`{
		"enabled": true,
		"window_seconds": 120,
		"reset_on_resolved": true,
		"dedup_key": "{{ namespace }}|{{ alert_name }}|{{ labels.service }}"
	}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/namespaces/payment-prod/dedup-policy", body)
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("dedup policy status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var response NamespaceResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode dedup policy response: %v", err)
	}
	if response.DedupPolicy.WindowSeconds != 120 || !response.DedupPolicy.Enabled || !response.DedupPolicy.ResetOnResolved {
		t.Fatalf("dedup policy = %+v", response.DedupPolicy)
	}
	if response.KeyTemplates.Dedup != "{{ namespace }}|{{ alert_name }}|{{ labels.service }}" {
		t.Fatalf("dedup template = %q", response.KeyTemplates.Dedup)
	}
}

func TestServerUpdatesEventRuleDedupTemplate(t *testing.T) {
	server := newTestServer()
	createNamespace(t, server)

	body := bytes.NewBufferString(`{
		"enabled": true,
		"window_seconds": 120,
		"reset_on_resolved": true,
		"rule_id": "default",
		"dedup_key": "{{ namespace }}|{{ labels.service }}"
	}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/namespaces/payment-prod/dedup-policy", body)
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("dedup policy status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var response NamespaceResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode dedup policy response: %v", err)
	}
	if len(response.EventBuildRules) == 0 {
		t.Fatal("event build rules should be returned")
	}
	if response.EventBuildRules[0].KeyTemplates.Dedup != "{{ namespace }}|{{ labels.service }}" {
		t.Fatalf("rule dedup template = %q", response.EventBuildRules[0].KeyTemplates.Dedup)
	}
	if response.KeyTemplates.Dedup == "{{ namespace }}|{{ labels.service }}" {
		t.Fatalf("namespace dedup template should remain legacy fallback, got %q", response.KeyTemplates.Dedup)
	}
}

func TestServerDeletesNamespace(t *testing.T) {
	server := newTestServer()
	createNamespace(t, server)

	deleteRec := httptest.NewRecorder()
	deleteReq := httptest.NewRequest(http.MethodDelete, "/api/v1/namespaces/payment-prod", nil)
	server.ServeHTTP(deleteRec, deleteReq)
	if deleteRec.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, body = %s", deleteRec.Code, deleteRec.Body.String())
	}

	listRec := httptest.NewRecorder()
	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/namespaces", nil)
	server.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", listRec.Code, listRec.Body.String())
	}
	var response struct {
		Items []NamespaceResponse `json:"items"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(response.Items) != 0 {
		t.Fatalf("namespace count = %d, want 0", len(response.Items))
	}

	notFoundRec := httptest.NewRecorder()
	notFoundReq := httptest.NewRequest(http.MethodDelete, "/api/v1/namespaces/payment-prod", nil)
	server.ServeHTTP(notFoundRec, notFoundReq)
	if notFoundRec.Code != http.StatusNotFound {
		t.Fatalf("delete missing status = %d, body = %s", notFoundRec.Code, notFoundRec.Body.String())
	}
}

func TestNamespaceMessageResponseUsesEventStartAsTriggeredAt(t *testing.T) {
	startedAt := time.Date(2026, 5, 19, 7, 1, 0, 0, time.UTC)
	endedAt := time.Date(2026, 5, 19, 7, 11, 0, 0, time.UTC)
	receivedAt := time.Date(2026, 5, 19, 7, 36, 27, 0, time.UTC)

	response := newNamespaceMessageResponse(message.Message{
		ID:                 7,
		Namespace:          "payment-prod",
		Provider:           "custom",
		ParseStatus:        message.ParseSuccess,
		EventBuildRuleID:   "default",
		EventBuildRuleName: "默认生成规则",
		Event: &alert.Event{
			AlertName: "HighCPU",
			StartsAt:  &startedAt,
			EndsAt:    &endedAt,
		},
		Raw:        map[string]any{},
		ReceivedAt: receivedAt,
	})

	if response.TriggeredAt != startedAt.Format(time.RFC3339) {
		t.Fatalf("triggered_at = %q, want %q", response.TriggeredAt, startedAt.Format(time.RFC3339))
	}
	if response.EndedAt != endedAt.Format(time.RFC3339) {
		t.Fatalf("ended_at = %q, want %q", response.EndedAt, endedAt.Format(time.RFC3339))
	}
	if response.EventBuildRuleID != "default" || response.EventBuildRuleName != "默认生成规则" {
		t.Fatalf("event build rule = %q/%q", response.EventBuildRuleID, response.EventBuildRuleName)
	}
}

func createNamespace(t *testing.T, server http.Handler) {
	t.Helper()
	body := bytes.NewBufferString(`{
		"name": "payment-prod",
		"display_name": "支付生产",
		"description": "支付生产告警接入空间",
		"provider": "custom",
		"mapping": {
			"alert_name": "$.alarm.name",
			"status": "$.alarm.state",
			"severity": "$.alarm.level",
			"labels.service": "$.service.name",
			"labels.instance": "$.host.ip"
		},
		"value_maps": {
			"status": {"ALARM": "firing", "OK": "resolved"},
			"severity": {"P0": "critical", "P1": "warning"}
		},
		"key_templates": {
			"dedup_key": "{{ namespace }}|{{ alert_name }}|{{ labels.service }}|{{ labels.instance }}",
			"group_key": "{{ namespace }}|{{ labels.service }}|{{ alert_name }}|{{ severity }}",
			"storm_key": "{{ namespace }}|{{ labels.service }}"
		}
	}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/namespaces", body)
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create namespace status = %d, body = %s", rec.Code, rec.Body.String())
	}
	enableRec := httptest.NewRecorder()
	enableReq := httptest.NewRequest(http.MethodPut, "/api/v1/namespaces/payment-prod/enabled", bytes.NewBufferString(`{"enabled": true}`))
	server.ServeHTTP(enableRec, enableReq)
	if enableRec.Code != http.StatusOK {
		t.Fatalf("enable namespace status = %d, body = %s", enableRec.Code, enableRec.Body.String())
	}
}

func newTestServer() *Server {
	return NewServer(alerting.NewService(
		memory.NewNamespaceRepository(),
		alerting.WithMessageRepository(memory.NewMessageRepository()),
	))
}

func newIdentityServiceForTest(t *testing.T) *identity.Service {
	t.Helper()
	identityService := identity.NewService(memory.NewIdentityRepository())
	if err := identityService.EnsureDefaultAdmin(t.Context()); err != nil {
		t.Fatalf("EnsureDefaultAdmin() error = %v", err)
	}
	return identityService
}

func loginForTest(t *testing.T, server *Server) string {
	t.Helper()
	loginRec := httptest.NewRecorder()
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"admin","password":"AlertFlow@123456"}`))
	server.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", loginRec.Code, loginRec.Body.String())
	}
	var response LoginResponse
	if err := json.Unmarshal(loginRec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	return response.Token
}

type stubEventReader struct {
	query           eventlog.Query
	suggestionQuery eventlog.SuggestionQuery
	events          []eventlog.Event
	suggestions     []string
	err             error
}

func (s *stubEventReader) QueryEvents(_ context.Context, query eventlog.Query) ([]eventlog.Event, error) {
	s.query = query
	if s.err != nil {
		return nil, s.err
	}
	return s.events, nil
}

func (s *stubEventReader) QuerySuggestions(_ context.Context, query eventlog.SuggestionQuery) ([]string, error) {
	s.suggestionQuery = query
	if s.err != nil {
		return nil, s.err
	}
	return s.suggestions, nil
}
