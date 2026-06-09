package observability

import (
	"context"
	"net/http"

	"workstation-cfn/internal/server/shared"
)

type AuditContextOptions = shared.AuditRequestOptions

func ContextWithAuditActor(ctx context.Context, actor AuditActorContext) context.Context {
	return shared.ContextWithAuditActor(ctx, actor)
}

func AuditActorFromContext(ctx context.Context) (AuditActorContext, bool) {
	return shared.AuditActorFromContext(ctx)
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
