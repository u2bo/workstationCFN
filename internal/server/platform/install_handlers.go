package platform

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"workstation-cfn/internal/server/httpapi"
	"workstation-cfn/internal/server/shared"
)

type AdminBootstrapper interface {
	CreateInitialAdmin(ctx context.Context, req InitialAdminRequest) (InitialAdminResult, error)
}

type InitialAdminRequest struct {
	Username    string
	Password    string
	DisplayName string
	Description string
}

type InitialAdminResult struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
}

type InstallHandlers struct {
	SQLDB         *sql.DB
	Env           RuntimeEnvironment
	Preflight     func(context.Context, RuntimeEnvironment) PreflightReport
	Admin         AdminBootstrapper
	NowMillis     func(context.Context) int64
	NewID         func(prefix string) (string, error)
	AuditRecorder shared.AuditRecorder
}

type installStateResponse struct {
	Initialized     bool   `json:"initialized"`
	Status          string `json:"status"`
	RecommendedStep string `json:"recommended_step"`
}

type installConfigPayload struct {
	Config map[string]string `json:"config"`
}

type installCompletePayload struct {
	Config map[string]string `json:"config"`
	Admin  struct {
		Username    string `json:"username"`
		Password    string `json:"password"`
		DisplayName string `json:"display_name"`
		Description string `json:"description"`
		Note        string `json:"note"`
	} `json:"admin"`
}

func (h InstallHandlers) HandleState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeInstallMethodNotAllowed(w)
		return
	}
	installation, err := EnsureInstallation(r.Context(), h.SQLDB, h.now(r.Context()))
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, installStateResponseFromInstallation(installation))
}

func (h InstallHandlers) HandlePreflight(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeInstallMethodNotAllowed(w)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, h.runPreflight(r.Context()))
}

func (h InstallHandlers) HandleValidateConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeInstallMethodNotAllowed(w)
		return
	}
	if initialized, err := h.installationInitialized(r.Context()); err != nil {
		httpapi.WriteError(w, err)
		return
	} else if initialized {
		writeAlreadyInitialized(w)
		return
	}

	var req installConfigPayload
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	items, err := h.validateConfigPatch(r.Context(), req.Config)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "items": items})
}

func (h InstallHandlers) HandleComplete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeInstallMethodNotAllowed(w)
		return
	}
	installation, err := EnsureInstallation(r.Context(), h.SQLDB, h.now(r.Context()))
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if installation.Status == InstallationInitialized {
		writeAlreadyInitialized(w)
		return
	}

	var req installCompletePayload
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Admin.Password) == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "admin.password is required"})
		return
	}

	report := h.runPreflight(r.Context())
	if report.Status == CheckBlocked {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusConflict, Code: "PREFLIGHT_BLOCKED", Message: "preflight has blocking checks"})
		return
	}

	if _, err := h.patchConfig(r.Context(), req.Config); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	admin, err := h.createInitialAdmin(r.Context(), req)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if err := CompleteInstallation(r.Context(), h.SQLDB, CompleteInstallationStoreRequest{
		InstallationID: installation.ID,
		AdminUserID:    admin.UserID,
		ActorID:        admin.UserID,
		NowMillis:      h.now(r.Context()),
	}); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	actor := platformAuditActor(r)
	actor.UserID = admin.UserID
	actor.Username = admin.Username
	if auditErr := h.recordAudit(r, actor, shared.AuditEvent{
		Module:     "platform_config",
		Action:     "complete_install",
		ObjectType: "platform_installation",
		ObjectID:   installation.ID,
		ObjectName: "initial_setup",
		Result:     shared.AuditResultSuccess,
		ChangeSummary: map[string]any{
			"config_keys": stringMapKeys(req.Config),
			"admin_user":  admin.Username,
		},
		Metadata: map[string]any{
			"preflight_status": report.Status,
		},
	}); auditErr != nil {
		httpapi.WriteError(w, auditErr)
		return
	}
	httpapi.WriteJSONStatus(w, http.StatusCreated, map[string]any{"ok": true, "initialized": true, "admin": admin})
}

func (h InstallHandlers) validateConfigPatch(_ context.Context, patch map[string]string) ([]ServerConfigItem, error) {
	items := DefaultServerConfig(h.Env)
	updated, fieldErrors := ValidateServerConfigPatch(items, patch)
	if len(fieldErrors) > 0 {
		return nil, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "server config validation failed"}
	}
	return updated, nil
}

func (h InstallHandlers) patchConfig(ctx context.Context, patch map[string]string) ([]ServerConfigItem, error) {
	if err := h.seedDefaultConfig(ctx); err != nil {
		return nil, err
	}
	if len(patch) == 0 {
		return ListServerConfig(ctx, h.SQLDB)
	}
	items, err := PatchServerConfig(ctx, h.SQLDB, patch, "install_wizard", h.now(ctx))
	if err != nil {
		var validationErr ServerConfigValidationError
		if errors.As(err, &validationErr) {
			return nil, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "server config validation failed"}
		}
		return nil, err
	}
	return items, nil
}

func (h InstallHandlers) seedDefaultConfig(ctx context.Context) error {
	return SeedDefaultServerConfig(ctx, h.SQLDB, DefaultServerConfig(h.Env), "system", h.now(ctx))
}

func (h InstallHandlers) installationInitialized(ctx context.Context) (bool, error) {
	installation, err := EnsureInstallation(ctx, h.SQLDB, h.now(ctx))
	if err != nil {
		return false, err
	}
	return installation.Status == InstallationInitialized, nil
}

func (h InstallHandlers) runPreflight(ctx context.Context) PreflightReport {
	if h.Preflight != nil {
		return h.Preflight(ctx, h.Env)
	}
	return RunDockerPreflight(ctx, h.Env, PreflightDeps{})
}

func (h InstallHandlers) createInitialAdmin(ctx context.Context, req installCompletePayload) (InitialAdminResult, error) {
	if h.Admin == nil {
		return InitialAdminResult{}, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "ADMIN_BOOTSTRAPPER_MISSING", Message: "admin bootstrapper is not configured"}
	}
	username := strings.TrimSpace(req.Admin.Username)
	if username == "" {
		username = "admin"
	}
	description := strings.TrimSpace(req.Admin.Description)
	if description == "" {
		description = strings.TrimSpace(req.Admin.Note)
	}
	return h.Admin.CreateInitialAdmin(ctx, InitialAdminRequest{
		Username:    username,
		Password:    req.Admin.Password,
		DisplayName: strings.TrimSpace(req.Admin.DisplayName),
		Description: description,
	})
}

func (h InstallHandlers) now(ctx context.Context) int64 {
	if h.NowMillis != nil {
		return h.NowMillis(ctx)
	}
	return time.Now().UnixMilli()
}

func installStateResponseFromInstallation(installation PlatformInstallation) installStateResponse {
	initialized := installation.Status == InstallationInitialized
	recommendedStep := "preflight"
	if initialized {
		recommendedStep = "login"
	}
	return installStateResponse{
		Initialized:     initialized,
		Status:          string(installation.Status),
		RecommendedStep: recommendedStep,
	}
}

func writeInstallMethodNotAllowed(w http.ResponseWriter) {
	httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
}

func writeAlreadyInitialized(w http.ResponseWriter) {
	httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusConflict, Code: "ALREADY_INITIALIZED", Message: "platform already initialized"})
}

func stringMapKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	return keys
}
