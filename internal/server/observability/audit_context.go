package observability

import (
	"context"
	"net/http"

	"workstation-cfn/internal/server/shared"
)

type AuditContextOptions = shared.AuditRequestOptions

type auditActorContextKey struct{}

func ContextWithAuditActor(ctx context.Context, actor AuditActorContext) context.Context {
	return context.WithValue(ctx, auditActorContextKey{}, actor)
}

func AuditActorFromContext(ctx context.Context) (AuditActorContext, bool) {
	if ctx == nil {
		return AuditActorContext{}, false
	}
	actor, ok := ctx.Value(auditActorContextKey{}).(AuditActorContext)
	return actor, ok
}

func AuditContextFromRequest(r *http.Request, opts AuditContextOptions) AuditActorContext {
	return shared.AuditActorFromRequest(r, opts)
}

func NormalizeAuditClientType(value string) string {
	return shared.NormalizeAuditClientType(value)
}

func AuditClientName(clientType string) string {
	return shared.AuditClientName(clientType)
}
