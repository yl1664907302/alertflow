package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/yl1664907302/alertflow/backend/internal/application/alerting"
	identityapp "github.com/yl1664907302/alertflow/backend/internal/application/identity"
	"github.com/yl1664907302/alertflow/backend/internal/domain/eventlog"
	identitydomain "github.com/yl1664907302/alertflow/backend/internal/domain/identity"
	"github.com/yl1664907302/alertflow/backend/internal/domain/keys"
	"github.com/yl1664907302/alertflow/backend/internal/domain/message"
	"github.com/yl1664907302/alertflow/backend/internal/domain/namespace"
	"github.com/yl1664907302/alertflow/backend/internal/domain/normalization"
	"github.com/yl1664907302/alertflow/backend/internal/domain/standardfield"
)

type IngestResponse = alerting.IngestResult

type contextKey string

const currentUserContextKey contextKey = "currentUser"

type CreateNamespaceRequest struct {
	Key          string                  `json:"key"`
	Name         string                  `json:"name"`
	DisplayName  string                  `json:"display_name"`
	Description  string                  `json:"description"`
	Provider     string                  `json:"provider"`
	ArrayPath    string                  `json:"array_path"`
	Mapping      map[string]string       `json:"mapping"`
	ValueMaps    normalization.ValueMaps `json:"value_maps"`
	KeyTemplates keys.Templates          `json:"key_templates"`
}

type NamespaceResponse struct {
	Key             string                         `json:"key"`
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
	DedupPolicy     namespace.DedupPolicy          `json:"dedup_policy"`
	WebhookRoute    string                         `json:"webhook_route"`
	ReceivedToday   int                            `json:"received_today"`
	FailedToday     int                            `json:"failed_today"`
}

type UpdateNamespaceMappingRequest struct {
	ArrayPath       string                         `json:"array_path"`
	Mapping         map[string]string              `json:"mapping"`
	EventBuildRules []normalization.EventBuildRule `json:"event_build_rules"`
}

type UpdateNamespaceRequest struct {
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
}

type UpdateNamespaceEnabledRequest struct {
	Enabled bool `json:"enabled"`
}

type UpdateNamespaceDedupPolicyRequest struct {
	Enabled         bool   `json:"enabled"`
	WindowSeconds   int    `json:"window_seconds"`
	ResetOnResolved bool   `json:"reset_on_resolved"`
	RuleID          string `json:"rule_id"`
	DedupKey        string `json:"dedup_key"`
}

type StandardFieldResponse = standardfield.Field

type CreateStandardFieldRequest struct {
	Key         string `json:"key"`
	DisplayName string `json:"display_name"`
	DataType    string `json:"data_type"`
	Required    bool   `json:"required"`
	Description string `json:"description"`
}

type UpdateStandardFieldRequest struct {
	DisplayName string `json:"display_name"`
	DataType    string `json:"data_type"`
	Required    bool   `json:"required"`
	Description string `json:"description"`
}

type NamespaceMessageResponse struct {
	ID                 int64             `json:"id"`
	Namespace          string            `json:"namespace"`
	Provider           string            `json:"provider"`
	ParseStatus        string            `json:"parse_status"`
	ErrorMessage       string            `json:"error_message,omitempty"`
	EventBuildRuleID   string            `json:"event_build_rule_id,omitempty"`
	EventBuildRuleName string            `json:"event_build_rule_name,omitempty"`
	DedupKey           string            `json:"dedup_key,omitempty"`
	GroupKey           string            `json:"group_key,omitempty"`
	StormKey           string            `json:"storm_key,omitempty"`
	DedupStatus        string            `json:"dedup_status,omitempty"`
	DuplicateCount     int               `json:"duplicate_count,omitempty"`
	StandardValues     map[string]string `json:"standard_values"`
	Raw                map[string]any    `json:"raw"`
	ReceivedAt         string            `json:"received_at"`
	TriggeredAt        string            `json:"triggered_at,omitempty"`
	EndedAt            string            `json:"ended_at,omitempty"`
}

type AlertEventResponse struct {
	Timestamp            string            `json:"timestamp"`
	ID                   string            `json:"id,omitempty"`
	ReceivedAt           string            `json:"received_at,omitempty"`
	Namespace            string            `json:"namespace"`
	Provider             string            `json:"provider"`
	ParseStatus          string            `json:"parse_status"`
	ErrorMessage         string            `json:"error_message,omitempty"`
	EventBuildRuleID     string            `json:"event_build_rule_id,omitempty"`
	EventBuildRuleName   string            `json:"event_build_rule_name,omitempty"`
	DedupKey             string            `json:"dedup_key,omitempty"`
	GroupKey             string            `json:"group_key,omitempty"`
	StormKey             string            `json:"storm_key,omitempty"`
	DedupStatus          string            `json:"dedup_status,omitempty"`
	DuplicateCount       int               `json:"duplicate_count,omitempty"`
	AlertName            string            `json:"alert_name"`
	Status               string            `json:"status"`
	Severity             string            `json:"severity"`
	Instance             string            `json:"instance,omitempty"`
	Summary              string            `json:"summary,omitempty"`
	Fields               map[string]string `json:"fields"`
	RawStored            bool              `json:"raw_stored"`
	Raw                  map[string]any    `json:"raw"`
	Acknowledged         bool              `json:"acknowledged"`
	AcknowledgedByUserID int64             `json:"acknowledged_by_user_id,omitempty"`
	AcknowledgedByName   string            `json:"acknowledged_by_name,omitempty"`
	AcknowledgedAt       string            `json:"acknowledged_at,omitempty"`
}

type AlertAcknowledgementRequest struct {
	Namespace string `json:"namespace"`
	DedupKey  string `json:"dedup_key"`
}

type AlertStateResponse struct {
	Namespace            string `json:"namespace"`
	DedupKey             string `json:"dedup_key"`
	Status               string `json:"status"`
	Acknowledged         bool   `json:"acknowledged"`
	AcknowledgedByUserID int64  `json:"acknowledged_by_user_id,omitempty"`
	AcknowledgedByName   string `json:"acknowledged_by_name,omitempty"`
	AcknowledgedAt       string `json:"acknowledged_at,omitempty"`
}

type CurrentAlertResponse struct {
	Namespace            string            `json:"namespace"`
	DedupKey             string            `json:"dedup_key"`
	Status               string            `json:"status"`
	Acknowledged         bool              `json:"acknowledged"`
	AcknowledgedByUserID int64             `json:"acknowledged_by_user_id,omitempty"`
	AcknowledgedByName   string            `json:"acknowledged_by_name,omitempty"`
	AcknowledgedAt       string            `json:"acknowledged_at,omitempty"`
	LastEventAt          string            `json:"last_event_at"`
	Provider             string            `json:"provider,omitempty"`
	ParseStatus          string            `json:"parse_status,omitempty"`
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

type CurrentAlertNamespaceSummaryResponse struct {
	Namespace      string `json:"namespace"`
	Total          int    `json:"total"`
	Success        int    `json:"success"`
	Failed         int    `json:"failed"`
	Firing         int    `json:"firing"`
	Resolved       int    `json:"resolved"`
	LastReceivedAt string `json:"last_received_at,omitempty"`
}

type CurrentAlertSummaryResponse struct {
	Total      int                                    `json:"total"`
	Success    int                                    `json:"success"`
	Failed     int                                    `json:"failed"`
	Firing     int                                    `json:"firing"`
	Resolved   int                                    `json:"resolved"`
	Namespaces []CurrentAlertNamespaceSummaryResponse `json:"namespaces"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token     string       `json:"token"`
	User      UserResponse `json:"user"`
	ExpiresAt string       `json:"expires_at"`
}

type UserResponse struct {
	ID          int64               `json:"id"`
	Username    string              `json:"username"`
	DisplayName string              `json:"display_name"`
	Role        string              `json:"role"`
	Enabled     bool                `json:"enabled"`
	Groups      []UserGroupResponse `json:"groups"`
	CreatedAt   string              `json:"created_at"`
	UpdatedAt   string              `json:"updated_at"`
}

type UserGroupResponse struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type CreateUserRequest struct {
	Username    string  `json:"username"`
	DisplayName string  `json:"display_name"`
	Role        string  `json:"role"`
	Password    string  `json:"password"`
	GroupIDs    []int64 `json:"group_ids"`
}

type UpdateUserEnabledRequest struct {
	Enabled bool `json:"enabled"`
}

type ResetUserPasswordRequest struct {
	Password string `json:"password"`
}

type UpdateUserGroupsRequest struct {
	GroupIDs []int64 `json:"group_ids"`
}

type SaveUserGroupRequest struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
}

type Server struct {
	mux      *http.ServeMux
	service  *alerting.Service
	identity *identityapp.Service
}

type Option func(*Server)

func WithIdentityService(service *identityapp.Service) Option {
	return func(server *Server) {
		server.identity = service
	}
}

func NewServer(service *alerting.Service, options ...Option) *Server {
	server := &Server{
		mux:     http.NewServeMux(),
		service: service,
	}
	for _, option := range options {
		option(server)
	}
	server.routes()
	return server
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.identity != nil && s.requiresAuthentication(r) {
		user, err := s.identity.Authenticate(r.Context(), bearerToken(r))
		if err != nil {
			writeError(w, http.StatusUnauthorized, err)
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), currentUserContextKey, user))
	}
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.healthz)
	s.mux.HandleFunc("POST /api/v1/auth/login", s.login)
	s.mux.HandleFunc("GET /api/v1/auth/me", s.currentUser)
	s.mux.HandleFunc("POST /api/v1/auth/logout", s.logout)
	s.mux.HandleFunc("GET /api/v1/users", s.listUsers)
	s.mux.HandleFunc("POST /api/v1/users", s.createUser)
	s.mux.HandleFunc("PUT /api/v1/users/{id}/enabled", s.updateUserEnabled)
	s.mux.HandleFunc("POST /api/v1/users/{id}/password", s.resetUserPassword)
	s.mux.HandleFunc("PUT /api/v1/users/{id}/groups", s.updateUserGroups)
	s.mux.HandleFunc("GET /api/v1/user-groups", s.listUserGroups)
	s.mux.HandleFunc("POST /api/v1/user-groups", s.createUserGroup)
	s.mux.HandleFunc("PUT /api/v1/user-groups/{id}", s.updateUserGroup)
	s.mux.HandleFunc("DELETE /api/v1/user-groups/{id}", s.deleteUserGroup)
	s.mux.HandleFunc("GET /api/v1/current-alerts/summary", s.currentAlertSummary)
	s.mux.HandleFunc("GET /api/v1/current-alerts", s.listCurrentAlerts)
	s.mux.HandleFunc("GET /api/v1/alert-events/suggestions", s.listAlertEventSuggestions)
	s.mux.HandleFunc("POST /api/v1/alert-events/acknowledgement", s.acknowledgeAlertEvent)
	s.mux.HandleFunc("DELETE /api/v1/alert-events/acknowledgement", s.unacknowledgeAlertEvent)
	s.mux.HandleFunc("GET /api/v1/alert-events", s.listAlertEvents)
	s.mux.HandleFunc("GET /api/v1/standard-fields", s.listStandardFields)
	s.mux.HandleFunc("POST /api/v1/standard-fields", s.createStandardField)
	s.mux.HandleFunc("PUT /api/v1/standard-fields/{key}", s.updateStandardField)
	s.mux.HandleFunc("DELETE /api/v1/standard-fields/{key}", s.deleteStandardField)
	s.mux.HandleFunc("GET /api/v1/namespaces", s.listNamespaces)
	s.mux.HandleFunc("POST /api/v1/namespaces", s.createNamespace)
	s.mux.HandleFunc("PUT /api/v1/namespaces/{namespace}", s.updateNamespace)
	s.mux.HandleFunc("DELETE /api/v1/namespaces/{namespace}", s.deleteNamespace)
	s.mux.HandleFunc("GET /api/v1/namespaces/{namespace}/messages", s.listNamespaceMessages)
	s.mux.HandleFunc("PUT /api/v1/namespaces/{namespace}/mapping", s.updateNamespaceMapping)
	s.mux.HandleFunc("POST /api/v1/namespaces/{namespace}/mapping/check", s.checkNamespaceMapping)
	s.mux.HandleFunc("PUT /api/v1/namespaces/{namespace}/enabled", s.updateNamespaceEnabled)
	s.mux.HandleFunc("PUT /api/v1/namespaces/{namespace}/dedup-policy", s.updateNamespaceDedupPolicy)
	s.mux.HandleFunc("POST /api/v1/webhooks/", s.ingestWebhook)
}

func (s *Server) requiresAuthentication(r *http.Request) bool {
	if r.Method == http.MethodOptions || r.URL.Path == "/healthz" || r.URL.Path == "/api/v1/auth/login" {
		return false
	}
	if strings.HasPrefix(r.URL.Path, "/api/v1/webhooks/") {
		return false
	}
	return strings.HasPrefix(r.URL.Path, "/api/")
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if s.identity == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("identity service disabled"))
		return
	}
	defer r.Body.Close()
	var request LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode login: %w", err))
		return
	}
	session, err := s.identity.Login(r.Context(), request.Username, request.Password)
	if err != nil {
		writeIdentityError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, LoginResponse{
		Token:     session.Token,
		User:      newUserResponse(session.User),
		ExpiresAt: session.ExpiresAt.Format(time.RFC3339),
	})
}

func (s *Server) currentUser(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, identityapp.ErrUnauthorized)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": newUserResponse(user)})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if s.identity != nil {
		s.identity.Logout(r.Context(), bearerToken(r))
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	items, err := s.identity.ListUsers(r.Context())
	if err != nil {
		writeIdentityError(w, err)
		return
	}
	responses := make([]UserResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, newUserResponse(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": responses})
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	defer r.Body.Close()
	var request CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode user: %w", err))
		return
	}
	item, err := s.identity.CreateUser(r.Context(), identityapp.UserInput{
		Username:    request.Username,
		DisplayName: request.DisplayName,
		Role:        request.Role,
		Password:    request.Password,
		GroupIDs:    request.GroupIDs,
	})
	if err != nil {
		writeIdentityError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, newUserResponse(item))
}

func (s *Server) updateUserEnabled(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	id, ok := pathInt64(w, r, "id")
	if !ok {
		return
	}
	defer r.Body.Close()
	var request UpdateUserEnabledRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode user enabled: %w", err))
		return
	}
	item, err := s.identity.SetUserEnabled(r.Context(), id, request.Enabled)
	if err != nil {
		writeIdentityError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newUserResponse(item))
}

func (s *Server) resetUserPassword(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	id, ok := pathInt64(w, r, "id")
	if !ok {
		return
	}
	defer r.Body.Close()
	var request ResetUserPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode reset password: %w", err))
		return
	}
	if err := s.identity.ResetPassword(r.Context(), id, request.Password); err != nil {
		writeIdentityError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) updateUserGroups(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	id, ok := pathInt64(w, r, "id")
	if !ok {
		return
	}
	defer r.Body.Close()
	var request UpdateUserGroupsRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode user groups: %w", err))
		return
	}
	item, err := s.identity.SetUserGroups(r.Context(), id, request.GroupIDs)
	if err != nil {
		writeIdentityError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newUserResponse(item))
}

func (s *Server) listUserGroups(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	items, err := s.identity.ListGroups(r.Context())
	if err != nil {
		writeIdentityError(w, err)
		return
	}
	responses := make([]UserGroupResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, newUserGroupResponse(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": responses})
}

func (s *Server) createUserGroup(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	defer r.Body.Close()
	var request SaveUserGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode user group: %w", err))
		return
	}
	item, err := s.identity.CreateGroup(r.Context(), identityapp.GroupInput{
		Name:        request.Name,
		DisplayName: request.DisplayName,
		Description: request.Description,
	})
	if err != nil {
		writeIdentityError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, newUserGroupResponse(item))
}

func (s *Server) updateUserGroup(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	id, ok := pathInt64(w, r, "id")
	if !ok {
		return
	}
	defer r.Body.Close()
	var request SaveUserGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode user group: %w", err))
		return
	}
	item, err := s.identity.UpdateGroup(r.Context(), id, identityapp.GroupInput{
		Name:        request.Name,
		DisplayName: request.DisplayName,
		Description: request.Description,
	})
	if err != nil {
		writeIdentityError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newUserGroupResponse(item))
}

func (s *Server) deleteUserGroup(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	id, ok := pathInt64(w, r, "id")
	if !ok {
		return
	}
	if err := s.identity.DeleteGroup(r.Context(), id); err != nil {
		writeIdentityError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) createNamespace(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var request CreateNamespaceRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode namespace: %w", err))
		return
	}

	created, err := s.service.CreateNamespace(r.Context(), request.toNamespace())
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, newNamespaceResponse(created))
}

func (s *Server) listNamespaces(w http.ResponseWriter, r *http.Request) {
	items, err := s.service.ListNamespaces(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	since := startOfToday(time.Now())
	responses := make([]NamespaceResponse, 0, len(items))
	for _, item := range items {
		stats, err := s.service.NamespaceMessageStatsSince(r.Context(), item.Name, since)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		responses = append(responses, newNamespaceResponse(item, stats))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": responses})
}

func (s *Server) updateNamespace(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var request UpdateNamespaceRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode namespace: %w", err))
		return
	}

	updated, err := s.service.UpdateNamespaceMetadata(r.Context(), r.PathValue("namespace"), request.DisplayName, request.Description)
	if err != nil {
		writeApplicationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newNamespaceResponse(updated))
}

func (s *Server) deleteNamespace(w http.ResponseWriter, r *http.Request) {
	if err := s.service.DeleteNamespace(r.Context(), r.PathValue("namespace")); err != nil {
		writeApplicationError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listStandardFields(w http.ResponseWriter, r *http.Request) {
	items, err := s.service.ListStandardFields(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	responses := make([]StandardFieldResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": responses})
}

func (s *Server) createStandardField(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var request CreateStandardFieldRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode standard field: %w", err))
		return
	}
	field := standardfield.Field{
		Key:         request.Key,
		DisplayName: request.DisplayName,
		DataType:    request.DataType,
		Required:    request.Required,
		Description: request.Description,
	}
	if err := s.service.CreateStandardField(r.Context(), field); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, field)
}

func (s *Server) updateStandardField(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var request UpdateStandardFieldRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode standard field: %w", err))
		return
	}
	field := standardfield.Field{
		DisplayName: request.DisplayName,
		DataType:    request.DataType,
		Required:    request.Required,
		Description: request.Description,
	}
	if err := s.service.UpdateStandardField(r.Context(), r.PathValue("key"), field); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, field)
}

func (s *Server) deleteStandardField(w http.ResponseWriter, r *http.Request) {
	if err := s.service.DeleteStandardField(r.Context(), r.PathValue("key")); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listAlertEvents(w http.ResponseWriter, r *http.Request) {
	query, err := parseAlertEventQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	items, err := s.service.ListAlertEvents(r.Context(), query)
	if err != nil {
		var querySyntaxErr eventlog.QuerySyntaxError
		if errors.As(err, &querySyntaxErr) {
			writeError(w, http.StatusBadRequest, querySyntaxErr)
			return
		}
		writeError(w, http.StatusBadGateway, err)
		return
	}
	responses := make([]AlertEventResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, newAlertEventResponse(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": responses})
}

func (s *Server) listCurrentAlerts(w http.ResponseWriter, r *http.Request) {
	query, err := parseCurrentAlertQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	items, err := s.service.ListCurrentAlerts(r.Context(), query)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	responses := make([]CurrentAlertResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, newCurrentAlertResponse(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": responses})
}

func (s *Server) currentAlertSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := s.service.CurrentAlertSummary(r.Context(), strings.TrimSpace(r.URL.Query().Get("namespace")))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, newCurrentAlertSummaryResponse(summary))
}

func (s *Server) acknowledgeAlertEvent(w http.ResponseWriter, r *http.Request) {
	request, err := decodeAlertAcknowledgementRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	actor, err := alertActorFromRequest(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, err)
		return
	}
	item, err := s.service.AcknowledgeAlert(r.Context(), request.Namespace, request.DedupKey, actor)
	if err != nil {
		writeApplicationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newAlertStateResponse(item))
}

func (s *Server) unacknowledgeAlertEvent(w http.ResponseWriter, r *http.Request) {
	request, err := decodeAlertAcknowledgementRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	actor, err := alertActorFromRequest(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, err)
		return
	}
	item, err := s.service.UnacknowledgeAlert(r.Context(), request.Namespace, request.DedupKey, actor)
	if err != nil {
		writeApplicationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newAlertStateResponse(item))
}

func (s *Server) listAlertEventSuggestions(w http.ResponseWriter, r *http.Request) {
	query, err := parseAlertEventSuggestionQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	items, err := s.service.ListAlertEventSuggestions(r.Context(), query)
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func decodeAlertAcknowledgementRequest(r *http.Request) (AlertAcknowledgementRequest, error) {
	defer r.Body.Close()
	var request AlertAcknowledgementRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		return AlertAcknowledgementRequest{}, fmt.Errorf("decode acknowledgement request: %w", err)
	}
	request.Namespace = strings.TrimSpace(request.Namespace)
	request.DedupKey = strings.TrimSpace(request.DedupKey)
	if request.Namespace == "" {
		return AlertAcknowledgementRequest{}, fmt.Errorf("namespace is required")
	}
	if request.DedupKey == "" {
		return AlertAcknowledgementRequest{}, fmt.Errorf("dedup key is required")
	}
	return request, nil
}

func alertActorFromRequest(r *http.Request) (alerting.AlertActor, error) {
	user, ok := currentUserFromContext(r.Context())
	if !ok {
		return alerting.AlertActor{}, identityapp.ErrUnauthorized
	}
	return alerting.AlertActor{
		UserID:      user.ID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
	}, nil
}

func (s *Server) listNamespaceMessages(w http.ResponseWriter, r *http.Request) {
	limit := 5
	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf("invalid limit"))
			return
		}
		limit = parsed
	}
	timeField := message.NormalizeTimeField(r.URL.Query().Get("time_field"))
	items, err := s.service.ListNamespaceMessages(r.Context(), r.PathValue("namespace"), limit, timeField)
	if err != nil {
		writeApplicationError(w, err)
		return
	}
	responses := make([]NamespaceMessageResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, newNamespaceMessageResponse(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": responses})
}

func parseAlertEventQuery(r *http.Request) (eventlog.Query, error) {
	limit := 100
	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return eventlog.Query{}, fmt.Errorf("invalid limit")
		}
		limit = parsed
	}
	start, err := parseOptionalTime(r.URL.Query().Get("start"))
	if err != nil {
		return eventlog.Query{}, fmt.Errorf("invalid start")
	}
	end, err := parseOptionalTime(r.URL.Query().Get("end"))
	if err != nil {
		return eventlog.Query{}, fmt.Errorf("invalid end")
	}
	return eventlog.Query{
		Query:       strings.TrimSpace(r.URL.Query().Get("query")),
		Namespace:   strings.TrimSpace(r.URL.Query().Get("namespace")),
		Status:      strings.TrimSpace(r.URL.Query().Get("status")),
		Severity:    strings.TrimSpace(r.URL.Query().Get("severity")),
		ParseStatus: strings.TrimSpace(r.URL.Query().Get("parse_status")),
		Start:       start,
		End:         end,
		Limit:       limit,
	}, nil
}

func parseCurrentAlertQuery(r *http.Request) (alerting.CurrentAlertQuery, error) {
	limit := 100
	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return alerting.CurrentAlertQuery{}, fmt.Errorf("invalid limit")
		}
		limit = parsed
	}
	query := alerting.CurrentAlertQuery{
		Namespace: strings.TrimSpace(r.URL.Query().Get("namespace")),
		Status:    strings.TrimSpace(r.URL.Query().Get("status")),
		Limit:     limit,
	}
	if value := strings.TrimSpace(r.URL.Query().Get("acknowledged")); value != "" {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return alerting.CurrentAlertQuery{}, fmt.Errorf("invalid acknowledged")
		}
		query.Acknowledged = &parsed
	}
	return query, nil
}

func parseAlertEventSuggestionQuery(r *http.Request) (eventlog.SuggestionQuery, error) {
	limit := 20
	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return eventlog.SuggestionQuery{}, fmt.Errorf("invalid limit")
		}
		limit = parsed
	}
	start, err := parseOptionalTime(r.URL.Query().Get("start"))
	if err != nil {
		return eventlog.SuggestionQuery{}, fmt.Errorf("invalid start")
	}
	end, err := parseOptionalTime(r.URL.Query().Get("end"))
	if err != nil {
		return eventlog.SuggestionQuery{}, fmt.Errorf("invalid end")
	}
	kind := strings.TrimSpace(r.URL.Query().Get("kind"))
	if kind == "" {
		kind = "label"
	}
	if kind != "label" && kind != "label_value" {
		return eventlog.SuggestionQuery{}, fmt.Errorf("invalid suggestion kind")
	}
	label := strings.TrimSpace(r.URL.Query().Get("label"))
	if kind == "label_value" && label == "" {
		return eventlog.SuggestionQuery{}, fmt.Errorf("label is required")
	}
	return eventlog.SuggestionQuery{
		Kind:   kind,
		Label:  label,
		Prefix: strings.TrimSpace(r.URL.Query().Get("prefix")),
		Start:  start,
		End:    end,
		Limit:  limit,
	}, nil
}

func parseOptionalTime(value string) (time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return time.Time{}, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err == nil {
		return parsed, nil
	}
	return time.Parse(time.RFC3339Nano, value)
}

func (s *Server) updateNamespaceMapping(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var request UpdateNamespaceMappingRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode namespace mapping: %w", err))
		return
	}
	if request.Mapping == nil {
		request.Mapping = map[string]string{}
	}
	var updated namespace.Namespace
	var err error
	if len(request.EventBuildRules) > 0 {
		updated, err = s.service.UpdateNamespaceEventBuildRules(r.Context(), r.PathValue("namespace"), request.ArrayPath, request.EventBuildRules)
	} else {
		updated, err = s.service.UpdateNamespaceMapping(r.Context(), r.PathValue("namespace"), request.ArrayPath, request.Mapping)
	}
	if err != nil {
		writeApplicationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newNamespaceResponse(updated))
}

func (s *Server) checkNamespaceMapping(w http.ResponseWriter, r *http.Request) {
	updated, err := s.service.RefreshNamespaceEventBuildRules(r.Context(), r.PathValue("namespace"))
	if err != nil {
		writeApplicationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newNamespaceResponse(updated))
}

func (s *Server) updateNamespaceEnabled(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var request UpdateNamespaceEnabledRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode namespace enabled: %w", err))
		return
	}
	updated, err := s.service.UpdateNamespaceEnabled(r.Context(), r.PathValue("namespace"), request.Enabled)
	if err != nil {
		writeApplicationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newNamespaceResponse(updated))
}

func (s *Server) updateNamespaceDedupPolicy(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var request UpdateNamespaceDedupPolicyRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode dedup policy: %w", err))
		return
	}
	updated, err := s.service.UpdateNamespaceDedupPolicy(r.Context(), r.PathValue("namespace"), namespace.DedupPolicy{
		Enabled:         request.Enabled,
		WindowSeconds:   request.WindowSeconds,
		ResetOnResolved: request.ResetOnResolved,
	}, request.RuleID, request.DedupKey)
	if err != nil {
		writeApplicationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newNamespaceResponse(updated))
}

func (s *Server) ingestWebhook(w http.ResponseWriter, r *http.Request) {
	namespaceName, provider, ok := parseWebhookPath(r.URL.Path)
	if !ok {
		writeError(w, http.StatusNotFound, fmt.Errorf("invalid webhook path"))
		return
	}

	payload, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("read payload: %w", err))
		return
	}
	result, err := s.service.IngestWebhook(r.Context(), namespaceName, provider, payload)
	if err != nil {
		writeApplicationError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, result)
}

func parseWebhookPath(path string) (string, string, bool) {
	parts := strings.Split(strings.TrimPrefix(path, "/api/v1/webhooks/"), "/")
	if len(parts) == 1 && parts[0] != "" {
		return parts[0], "", true
	}
	if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
		return parts[0], parts[1], true
	}
	return "", "", false
}

func (r CreateNamespaceRequest) toNamespace() namespace.Namespace {
	key := r.Key
	if key == "" {
		key = r.Name
	}
	return namespace.Namespace{
		Name:         key,
		DisplayName:  r.DisplayName,
		Description:  r.Description,
		Provider:     r.Provider,
		ArrayPath:    r.ArrayPath,
		Mapping:      r.Mapping,
		ValueMaps:    r.ValueMaps,
		KeyTemplates: r.KeyTemplates,
	}
}

func newNamespaceResponse(item namespace.Namespace, statsValues ...message.Stats) NamespaceResponse {
	item = item.WithDefaults()
	var stats message.Stats
	if len(statsValues) > 0 {
		stats = statsValues[0]
	}
	return NamespaceResponse{
		Key:             item.Name,
		Name:            item.Name,
		DisplayName:     item.DisplayName,
		Description:     item.Description,
		Provider:        item.Provider,
		Enabled:         item.Enabled,
		ArrayPath:       item.ArrayPath,
		Mapping:         item.Mapping,
		EventBuildRules: item.EventBuildRules,
		ValueMaps:       item.ValueMaps,
		KeyTemplates:    item.KeyTemplates,
		DedupPolicy:     item.DedupPolicy,
		WebhookRoute:    fmt.Sprintf("/api/v1/webhooks/%s", item.Name),
		ReceivedToday:   stats.Received,
		FailedToday:     stats.Failed,
	}
}

func startOfToday(now time.Time) time.Time {
	return startOfTodayInLocation(now, time.Local)
}

func startOfTodayInLocation(now time.Time, location *time.Location) time.Time {
	year, month, day := now.In(location).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, location).UTC()
}

func newNamespaceMessageResponse(item message.Message) NamespaceMessageResponse {
	response := NamespaceMessageResponse{
		ID:                 item.ID,
		Namespace:          item.Namespace,
		Provider:           item.Provider,
		ParseStatus:        item.ParseStatus,
		ErrorMessage:       item.ErrorMessage,
		EventBuildRuleID:   item.EventBuildRuleID,
		EventBuildRuleName: item.EventBuildRuleName,
		DedupKey:           item.DedupKey,
		GroupKey:           item.GroupKey,
		StormKey:           item.StormKey,
		DedupStatus:        item.DedupStatus,
		DuplicateCount:     item.DuplicateCount,
		StandardValues:     item.StandardValues(),
		Raw:                item.Raw,
		ReceivedAt:         item.ReceivedAt.Format(time.RFC3339),
	}
	triggeredAt := item.TriggeredAt
	if triggeredAt.IsZero() && item.Event != nil && item.Event.StartsAt != nil {
		triggeredAt = *item.Event.StartsAt
	}
	if !triggeredAt.IsZero() {
		response.TriggeredAt = triggeredAt.Format(time.RFC3339)
	}
	endedAt := item.EndedAt
	if endedAt.IsZero() && item.Event != nil && item.Event.EndsAt != nil {
		endedAt = *item.Event.EndsAt
	}
	if !endedAt.IsZero() {
		response.EndedAt = endedAt.Format(time.RFC3339)
	}
	return response
}

func newAlertEventResponse(item eventlog.Event) AlertEventResponse {
	response := AlertEventResponse{
		Timestamp:            item.Timestamp.Format(time.RFC3339),
		ID:                   item.ID,
		ReceivedAt:           alertEventReceivedAt(item),
		Namespace:            item.Namespace,
		Provider:             item.Provider,
		ParseStatus:          item.ParseStatus,
		ErrorMessage:         item.ErrorMessage,
		EventBuildRuleID:     item.EventBuildRuleID,
		EventBuildRuleName:   item.EventBuildRuleName,
		DedupKey:             item.DedupKey,
		GroupKey:             item.GroupKey,
		StormKey:             item.StormKey,
		DedupStatus:          item.DedupStatus,
		DuplicateCount:       item.DuplicateCount,
		AlertName:            item.AlertName,
		Status:               item.Status,
		Severity:             item.Severity,
		Instance:             item.Instance,
		Summary:              item.Summary,
		Fields:               item.Fields,
		RawStored:            item.RawStored,
		Raw:                  item.Raw,
		Acknowledged:         item.Acknowledged,
		AcknowledgedByUserID: item.AcknowledgedByUserID,
		AcknowledgedByName:   item.AcknowledgedByName,
	}
	if item.AcknowledgedAt != nil {
		response.AcknowledgedAt = item.AcknowledgedAt.Format(time.RFC3339)
	}
	return response
}

func newAlertStateResponse(item alerting.AlertState) AlertStateResponse {
	response := AlertStateResponse{
		Namespace:            item.Namespace,
		DedupKey:             item.DedupKey,
		Status:               item.Status,
		Acknowledged:         item.Acknowledged,
		AcknowledgedByUserID: item.AcknowledgedByUserID,
		AcknowledgedByName:   item.AcknowledgedByName,
	}
	if item.AcknowledgedAt != nil {
		response.AcknowledgedAt = item.AcknowledgedAt.Format(time.RFC3339)
	}
	return response
}

func newCurrentAlertResponse(item alerting.CurrentAlert) CurrentAlertResponse {
	response := CurrentAlertResponse{
		Namespace:            item.Namespace,
		DedupKey:             item.DedupKey,
		Status:               item.Status,
		Acknowledged:         item.Acknowledged,
		AcknowledgedByUserID: item.AcknowledgedByUserID,
		AcknowledgedByName:   item.AcknowledgedByName,
		LastEventAt:          item.LastEventAt.Format(time.RFC3339),
		Provider:             item.Provider,
		ParseStatus:          item.ParseStatus,
		EventBuildRuleID:     item.EventBuildRuleID,
		EventBuildRuleName:   item.EventBuildRuleName,
		GroupKey:             item.GroupKey,
		StormKey:             item.StormKey,
		DedupStatus:          item.DedupStatus,
		DuplicateCount:       item.DuplicateCount,
		AlertName:            item.AlertName,
		AlertStatus:          item.AlertStatus,
		Severity:             item.Severity,
		Instance:             item.Instance,
		Summary:              item.Summary,
		Fields:               item.Fields,
	}
	if item.AcknowledgedAt != nil {
		response.AcknowledgedAt = item.AcknowledgedAt.Format(time.RFC3339)
	}
	return response
}

func newCurrentAlertSummaryResponse(summary alerting.CurrentAlertSummary) CurrentAlertSummaryResponse {
	namespaces := make([]CurrentAlertNamespaceSummaryResponse, 0, len(summary.Namespaces))
	for _, item := range summary.Namespaces {
		response := CurrentAlertNamespaceSummaryResponse{
			Namespace: item.Namespace,
			Total:     item.Total,
			Success:   item.Success,
			Failed:    item.Failed,
			Firing:    item.Firing,
			Resolved:  item.Resolved,
		}
		if !item.LastReceivedAt.IsZero() {
			response.LastReceivedAt = item.LastReceivedAt.Format(time.RFC3339)
		}
		namespaces = append(namespaces, response)
	}
	return CurrentAlertSummaryResponse{
		Total:      summary.Total,
		Success:    summary.Success,
		Failed:     summary.Failed,
		Firing:     summary.Firing,
		Resolved:   summary.Resolved,
		Namespaces: namespaces,
	}
}

func alertEventReceivedAt(item eventlog.Event) string {
	if item.ReceivedAt != "" {
		return item.ReceivedAt
	}
	return item.Timestamp.Format(time.RFC3339)
}

func currentUserFromContext(ctx context.Context) (identitydomain.User, bool) {
	item, ok := ctx.Value(currentUserContextKey).(identitydomain.User)
	return item, ok
}

func (s *Server) requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	user, ok := currentUserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, identityapp.ErrUnauthorized)
		return false
	}
	if user.Role != identityapp.RoleAdmin {
		writeError(w, http.StatusForbidden, identityapp.ErrForbidden)
		return false
	}
	return true
}

func bearerToken(r *http.Request) string {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(header), "bearer ") {
		return strings.TrimSpace(header[len("Bearer "):])
	}
	return ""
}

func pathInt64(w http.ResponseWriter, r *http.Request, key string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(key), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid %s", key))
		return 0, false
	}
	return id, true
}

func newUserResponse(item identitydomain.User) UserResponse {
	groups := make([]UserGroupResponse, 0, len(item.Groups))
	for _, group := range item.Groups {
		groups = append(groups, newUserGroupResponse(group))
	}
	return UserResponse{
		ID:          item.ID,
		Username:    item.Username,
		DisplayName: item.DisplayName,
		Role:        item.Role,
		Enabled:     item.Enabled,
		Groups:      groups,
		CreatedAt:   formatOptionalTime(item.CreatedAt),
		UpdatedAt:   formatOptionalTime(item.UpdatedAt),
	}
}

func newUserGroupResponse(item identitydomain.Group) UserGroupResponse {
	return UserGroupResponse{
		ID:          item.ID,
		Name:        item.Name,
		DisplayName: item.DisplayName,
		Description: item.Description,
		CreatedAt:   formatOptionalTime(item.CreatedAt),
		UpdatedAt:   formatOptionalTime(item.UpdatedAt),
	}
}

func formatOptionalTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Format(time.RFC3339)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func writeApplicationError(w http.ResponseWriter, err error) {
	if errors.Is(err, alerting.ErrNamespaceNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if errors.Is(err, alerting.ErrNamespaceDisabled) {
		writeError(w, http.StatusConflict, err)
		return
	}
	if errors.Is(err, alerting.ErrNoEnabledEventBuildRule) {
		writeError(w, http.StatusConflict, err)
		return
	}
	var mismatch alerting.ProviderMismatchError
	if errors.As(err, &mismatch) {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeError(w, http.StatusBadRequest, err)
}

func writeIdentityError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, identityapp.ErrInvalidCredentials), errors.Is(err, identityapp.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, err)
	case errors.Is(err, identityapp.ErrForbidden):
		writeError(w, http.StatusForbidden, err)
	case errors.Is(err, identityapp.ErrUserNotFound), errors.Is(err, identityapp.ErrGroupNotFound):
		writeError(w, http.StatusNotFound, err)
	default:
		writeError(w, http.StatusBadRequest, err)
	}
}
