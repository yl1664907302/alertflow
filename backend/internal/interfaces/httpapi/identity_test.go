package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/yl1664907302/alertflow/backend/internal/application/alerting"
	"github.com/yl1664907302/alertflow/backend/internal/application/identity"
	"github.com/yl1664907302/alertflow/backend/internal/infrastructure/memory"
)

func TestServerAuthenticatesAndManagesUsersAndGroups(t *testing.T) {
	server := newIdentityTestServer(t)

	loginRec := httptest.NewRecorder()
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"admin","password":"AlertFlow@123456"}`))
	server.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", loginRec.Code, loginRec.Body.String())
	}
	var login LoginResponse
	if err := json.Unmarshal(loginRec.Body.Bytes(), &login); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if login.Token == "" || login.User.Username != "admin" {
		t.Fatalf("login response = %+v", login)
	}

	unauthRec := httptest.NewRecorder()
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	server.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("unauth users status = %d, want 401", unauthRec.Code)
	}

	groupRec := httptest.NewRecorder()
	groupReq := authedRequest(http.MethodPost, "/api/v1/user-groups", `{"name":"ops","display_name":"运维组","description":"基础设施告警"}`, login.Token)
	server.ServeHTTP(groupRec, groupReq)
	if groupRec.Code != http.StatusCreated {
		t.Fatalf("create group status = %d, body = %s", groupRec.Code, groupRec.Body.String())
	}
	var group UserGroupResponse
	if err := json.Unmarshal(groupRec.Body.Bytes(), &group); err != nil {
		t.Fatalf("decode group response: %v", err)
	}

	userRec := httptest.NewRecorder()
	userReq := authedRequest(http.MethodPost, "/api/v1/users", `{"username":"lisi","display_name":"李四","role":"viewer","password":"UserPass@123","group_ids":[`+jsonNumber(group.ID)+`]}`, login.Token)
	server.ServeHTTP(userRec, userReq)
	if userRec.Code != http.StatusCreated {
		t.Fatalf("create user status = %d, body = %s", userRec.Code, userRec.Body.String())
	}
	var user UserResponse
	if err := json.Unmarshal(userRec.Body.Bytes(), &user); err != nil {
		t.Fatalf("decode user response: %v", err)
	}
	if user.Username != "lisi" || len(user.Groups) != 1 || user.Groups[0].Name != "ops" {
		t.Fatalf("user response = %+v", user)
	}

	disableRec := httptest.NewRecorder()
	disableReq := authedRequest(http.MethodPut, "/api/v1/users/"+jsonNumber(user.ID)+"/enabled", `{"enabled":false}`, login.Token)
	server.ServeHTTP(disableRec, disableReq)
	if disableRec.Code != http.StatusOK {
		t.Fatalf("disable user status = %d, body = %s", disableRec.Code, disableRec.Body.String())
	}

	disabledLoginRec := httptest.NewRecorder()
	disabledLoginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"lisi","password":"UserPass@123"}`))
	server.ServeHTTP(disabledLoginRec, disabledLoginReq)
	if disabledLoginRec.Code != http.StatusUnauthorized {
		t.Fatalf("disabled login status = %d, want 401", disabledLoginRec.Code)
	}
}

func authedRequest(method string, path string, body string, token string) *http.Request {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer "+token)
	return req
}

func jsonNumber(value int64) string {
	return strconv.FormatInt(value, 10)
}

func newIdentityTestServer(t *testing.T) *Server {
	t.Helper()
	identityService := identity.NewService(memory.NewIdentityRepository())
	if err := identityService.EnsureDefaultAdmin(t.Context()); err != nil {
		t.Fatalf("EnsureDefaultAdmin() error = %v", err)
	}
	return NewServer(
		alerting.NewService(memory.NewNamespaceRepository(), alerting.WithMessageRepository(memory.NewMessageRepository())),
		WithIdentityService(identityService),
	)
}
