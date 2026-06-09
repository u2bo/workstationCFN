package iam

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"workstation-cfn/internal/server/shared"
)

func TestAuthHandlersRecordLoginSuccessAndFailureAudit(t *testing.T) {
	sqlDB := newIAMServiceTestDB(t)
	seedIAMHandlersAdminRole(t, sqlDB)
	seedIAMHandlersUser(t, sqlDB, CreateUserRequest{
		ID:                "usr_1",
		Username:          "alice",
		PasswordHash:      "hash:password",
		Role:              "admin",
		DisplayName:       "Alice",
		RoleID:            "role_admin",
		Status:            "active",
		TokenVersion:      1,
		PasswordChangedAt: 1000,
		CreatedAt:         1000,
		UpdatedAt:         1000,
	})
	recorder := &auditCapture{}
	handlers := Handlers{
		DB:            sqlDB,
		AuthService:   newIAMTestAuthService(sqlDB),
		PasswordHash:  func(value string) string { return "hash:" + value },
		AuditRecorder: recorder,
	}

	success := httptest.NewRecorder()
	successReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"alice","password":"password"}`))
	successReq.RemoteAddr = "10.0.0.8:52100"
	successReq.Header.Set("X-Workstation-Client", "web_console")
	handlers.handleLogin(success, successReq)
	if success.Code != http.StatusOK {
		t.Fatalf("login success status=%d body=%s", success.Code, success.Body.String())
	}

	failure := httptest.NewRecorder()
	failureReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"alice","password":"wrong"}`))
	handlers.handleLogin(failure, failureReq)
	if failure.Code != http.StatusUnauthorized {
		t.Fatalf("login failure status=%d body=%s", failure.Code, failure.Body.String())
	}

	if len(recorder.events) != 2 {
		t.Fatalf("expected two audit events, got %+v", recorder.events)
	}
	if recorder.events[0].Module != "auth" || recorder.events[0].Action != "login" || recorder.events[0].Result != "success" || recorder.actors[0].Username != "alice" {
		t.Fatalf("unexpected login success audit: actor=%+v event=%+v", recorder.actors[0], recorder.events[0])
	}
	if recorder.events[1].Module != "auth" || recorder.events[1].Action != "login" || recorder.events[1].Result != "failure" {
		t.Fatalf("unexpected login failure audit: %+v", recorder.events[1])
	}
	if recorder.events[1].Metadata["password"] != nil || recorder.events[1].ChangeSummary["password"] != nil {
		t.Fatalf("login failure audit should not include password: %+v", recorder.events[1])
	}
}

func TestUserHandlersRecordCreateAndResetPasswordAudit(t *testing.T) {
	sqlDB := newIAMManagementTestDB(t)
	seedIAMRole(t, sqlDB, "role_operator", "operator", "Operator", 1)
	recorder := &auditCapture{}
	users := UserHandlers{
		DB:            sqlDB,
		AuthService:   newIAMTestAuthService(sqlDB),
		NowMillis:     func(context.Context) int64 { return 2000 },
		RandomID:      func(prefix string) (string, error) { return prefix + "_2", nil },
		PasswordHash:  func(value string) string { return "hash:" + value },
		AuditRecorder: recorder,
	}
	actor := AuthUser{ID: "usr_admin", Username: "admin", DisplayName: "Admin", RoleCode: "admin"}

	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewBufferString(`{"username":"bob","display_name":"Bob","password":"Secret123!","role_id":"role_operator"}`))
	createRecorder := httptest.NewRecorder()
	users.HandleUsers(createRecorder, createReq, actor)
	if createRecorder.Code != http.StatusCreated {
		t.Fatalf("create user status=%d body=%s", createRecorder.Code, createRecorder.Body.String())
	}

	resetReq := httptest.NewRequest(http.MethodPost, "/api/v1/users/usr_2/reset-password", bytes.NewBufferString(`{"password":"NewSecret123!"}`))
	resetRecorder := httptest.NewRecorder()
	users.HandleUserRoute(resetRecorder, resetReq, actor)
	if resetRecorder.Code != http.StatusOK {
		t.Fatalf("reset password status=%d body=%s", resetRecorder.Code, resetRecorder.Body.String())
	}

	if len(recorder.events) != 2 {
		t.Fatalf("expected two user audit events, got %+v", recorder.events)
	}
	if recorder.events[0].Module != "users" || recorder.events[0].Action != "create" || recorder.events[0].ObjectName != "bob" {
		t.Fatalf("unexpected create user audit: %+v", recorder.events[0])
	}
	if recorder.events[1].Module != "users" || recorder.events[1].Action != "reset_password" || recorder.events[1].ObjectID != "usr_2" {
		t.Fatalf("unexpected reset password audit: %+v", recorder.events[1])
	}
	for _, event := range recorder.events {
		if event.ChangeSummary["password"] != nil || event.Metadata["password"] != nil {
			t.Fatalf("user audit should not include password: %+v", event)
		}
	}
}

func TestRoleHandlersRecordPermissionUpdateAudit(t *testing.T) {
	sqlDB := newIAMManagementTestDB(t)
	seedIAMRole(t, sqlDB, "role_ops", "ops", "Ops", 1)
	seedIAMRolePermission(t, sqlDB, "role_ops", PermissionNodesView)
	recorder := &auditCapture{}
	roles := RoleHandlers{
		DB:            sqlDB,
		NowMillis:     func(context.Context) int64 { return 3000 },
		RandomID:      func(prefix string) (string, error) { return prefix + "_2", nil },
		AuditRecorder: recorder,
	}
	actor := AuthUser{ID: "usr_admin", Username: "admin", DisplayName: "Admin", RoleCode: "admin"}

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/roles/role_ops", bytes.NewBufferString(`{"name":"Ops","permissions":["nodes:view","audit:view"]}`))
	res := httptest.NewRecorder()
	roles.HandleRoleRoute(res, req, actor)
	if res.Code != http.StatusOK {
		t.Fatalf("update role status=%d body=%s", res.Code, res.Body.String())
	}

	if len(recorder.events) != 1 {
		t.Fatalf("expected one role audit event, got %+v", recorder.events)
	}
	event := recorder.events[0]
	if event.Module != "roles" || event.Action != "update_permissions" || event.ObjectID != "role_ops" || event.Result != "success" {
		t.Fatalf("unexpected role audit event: %+v", event)
	}
}

type auditCapture struct {
	actors []shared.AuditActor
	events []shared.AuditEvent
}

func (c *auditCapture) RecordAudit(ctx context.Context, actor shared.AuditActor, event shared.AuditEvent) error {
	c.actors = append(c.actors, actor)
	c.events = append(c.events, event)
	return nil
}

