package directory

import (
	"errors"
	"net/http"

	serveriam "workstation-cfn/internal/server/iam"
	"workstation-cfn/internal/server/shared"
)

const (
	auditModuleAuth      = "auth"
	auditModuleDirectory = "directory"
)

func (h Handlers) recordAudit(r *http.Request, event shared.AuditEvent) error {
	if h.AuditRecorder == nil {
		return nil
	}
	return h.AuditRecorder.RecordAudit(r.Context(), directoryAuditActorFromRequest(r), normalizeDirectoryAuditEvent(event))
}

func (h Handlers) recordAuditWithActor(r *http.Request, actor shared.AuditActor, event shared.AuditEvent) error {
	if h.AuditRecorder == nil {
		return nil
	}
	return h.AuditRecorder.RecordAudit(r.Context(), actor, normalizeDirectoryAuditEvent(event))
}

func directoryAuditActorFromRequest(r *http.Request) shared.AuditActor {
	return shared.AuditActorFromContextOrRequest(r.Context(), r, shared.AuditRequestOptions{})
}

func directoryAuditActorFromAuthUser(r *http.Request, user serveriam.AuthUser) shared.AuditActor {
	actor := shared.AuditActorFromRequest(r, shared.AuditRequestOptions{})
	actor.UserID = user.ID
	actor.Username = user.Username
	actor.DisplayName = user.DisplayName
	actor.RoleCode = user.RoleCode
	return actor
}

func normalizeDirectoryAuditEvent(event shared.AuditEvent) shared.AuditEvent {
	if event.Result == "" {
		event.Result = shared.AuditResultSuccess
	}
	if event.ChangeSummary == nil {
		event.ChangeSummary = map[string]any{}
	}
	if event.Metadata == nil {
		event.Metadata = map[string]any{}
	}
	return event
}

func ldapLoginSuccessAuditEvent(r *http.Request, result LoginResult, sessionID string) shared.AuditEvent {
	actor := shared.AuditActorFromRequest(r, shared.AuditRequestOptions{})
	return shared.AuditEvent{
		Module:     auditModuleAuth,
		Action:     "ldap_login",
		ObjectType: "user",
		ObjectID:   result.UserID,
		ObjectName: result.Username,
		Result:     shared.AuditResultSuccess,
		Metadata: map[string]any{
			"source":             "ldap",
			"client_ip":          actor.IPAddress,
			"user_agent":         actor.UserAgent,
			"username":           result.Username,
			"user_dn":            result.UserDN,
			"groups":             directoryAuditGroupNames(result.Groups),
			"mapped_role_id":     result.RoleID,
			"matched_mapping_id": result.MatchedMappingID,
			"session_id":         sessionID,
		},
	}
}

func ldapLoginFailureAuditEvent(r *http.Request, username string, err error) shared.AuditEvent {
	actor := shared.AuditActorFromRequest(r, shared.AuditRequestOptions{})
	return shared.AuditEvent{
		Module:        auditModuleAuth,
		Action:        "ldap_login",
		ObjectType:    "user",
		ObjectName:    username,
		Result:        shared.AuditResultFailure,
		FailureReason: safeDirectoryFailureReason(err),
		Metadata: map[string]any{
			"source":     "ldap",
			"client_ip":  actor.IPAddress,
			"user_agent": actor.UserAgent,
			"username":   username,
		},
	}
}

func directorySettingsAuditEvent(settings Settings, req settingsPayload) shared.AuditEvent {
	return shared.AuditEvent{
		Module:     auditModuleDirectory,
		Action:     "update_settings",
		ObjectType: "directory_settings",
		ObjectID:   "default",
		ObjectName: settings.LoginLabel,
		Result:     shared.AuditResultSuccess,
		ChangeSummary: map[string]any{
			"enabled":                settings.Enabled,
			"login_label":            settings.LoginLabel,
			"default_login_method":   settings.DefaultLoginMethod,
			"server_url":             settings.ServerURL,
			"start_tls_enabled":      settings.StartTLSEnabled,
			"tls_skip_verify":        settings.TLSSkipVerify,
			"bind_dn":                settings.BindDN,
			"bind_password_changed":  req.BindPassword != "",
			"user_base_dn":           settings.UserBaseDN,
			"user_filter":            settings.UserFilter,
			"group_base_dn":          settings.GroupBaseDN,
			"group_filter":           settings.GroupFilter,
			"default_role_id":        settings.DefaultRoleID,
			"group_name_attribute":   settings.GroupNameAttribute,
			"group_member_attribute": settings.GroupMemberAttribute,
			"username_attribute":     settings.UsernameAttribute,
			"display_name_attribute": settings.DisplayNameAttribute,
			"email_attribute":        settings.EmailAttribute,
			"bind_password_set":      settings.BindPasswordSet,
		},
	}
}

func directoryRoleMappingAuditEvent(action string, mapping RoleMapping) shared.AuditEvent {
	return shared.AuditEvent{
		Module:     auditModuleDirectory,
		Action:     action,
		ObjectType: "directory_role_mapping",
		ObjectID:   mapping.ID,
		ObjectName: mapping.GroupValue,
		Result:     shared.AuditResultSuccess,
		ChangeSummary: map[string]any{
			"group_match_type": mapping.GroupMatchType,
			"group_value":      mapping.GroupValue,
			"role_id":          mapping.RoleID,
			"priority":         mapping.Priority,
			"enabled":          mapping.Enabled,
		},
		Metadata: map[string]any{
			"group_match_type": mapping.GroupMatchType,
			"group_value":      mapping.GroupValue,
			"role_id":          mapping.RoleID,
			"priority":         mapping.Priority,
			"enabled":          mapping.Enabled,
		},
	}
}

func directoryTestConnectionAuditEvent(settings Settings, result string, failureReason string) shared.AuditEvent {
	event := shared.AuditEvent{
		Module:     auditModuleDirectory,
		Action:     "test_connection",
		ObjectType: "directory_settings",
		ObjectID:   "default",
		ObjectName: settings.ServerURL,
		Result:     result,
		Metadata: map[string]any{
			"server_url":        settings.ServerURL,
			"start_tls_enabled": settings.StartTLSEnabled,
			"tls_skip_verify":   settings.TLSSkipVerify,
		},
	}
	if failureReason != "" {
		event.FailureReason = failureReason
	}
	return event
}

func directoryTestLoginSuccessAuditEvent(result LoginResult) shared.AuditEvent {
	return shared.AuditEvent{
		Module:     auditModuleDirectory,
		Action:     "test_login",
		ObjectType: "directory_user",
		ObjectID:   result.ExternalID,
		ObjectName: result.Username,
		Result:     shared.AuditResultSuccess,
		Metadata: map[string]any{
			"source":             "ldap",
			"username":           result.Username,
			"user_dn":            result.UserDN,
			"groups":             directoryAuditGroupNames(result.Groups),
			"mapped_role_id":     result.RoleID,
			"matched_mapping_id": result.MatchedMappingID,
		},
	}
}

func directoryTestLoginFailureAuditEvent(username string, err error) shared.AuditEvent {
	return shared.AuditEvent{
		Module:        auditModuleDirectory,
		Action:        "test_login",
		ObjectType:    "directory_user",
		ObjectName:    username,
		Result:        shared.AuditResultFailure,
		FailureReason: safeDirectoryFailureReason(err),
		Metadata: map[string]any{
			"source":   "ldap",
			"username": username,
		},
	}
}

func directoryAuditGroupNames(groups []GroupEntry) []string {
	names := make([]string, 0, len(groups))
	for _, group := range groups {
		if group.Name != "" {
			names = append(names, group.Name)
			continue
		}
		names = append(names, group.DN)
	}
	return names
}

func safeDirectoryFailureReason(err error) string {
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		return "invalid directory credentials"
	case errors.Is(err, ErrShadowUserDisabled):
		return "directory shadow user disabled"
	case errors.Is(err, ErrAccessDenied):
		return "directory access denied"
	case errors.Is(err, ErrDirectoryUnavailable):
		return "directory unavailable"
	case errors.Is(err, ErrValidation):
		return "directory request validation failed"
	default:
		return "directory login failed"
	}
}
