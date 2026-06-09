package observability

import (
	"context"
	"database/sql"
	"fmt"

	"workstation-cfn/internal/server/shared"
)

type AuditRecorder interface {
	Record(ctx context.Context, input AuditEventInput) error
}

type DBAuditRecorder struct {
	DB        *sql.DB
	NowMillis func(context.Context) int64
	NewID     func(string) (string, error)
}

func (r DBAuditRecorder) Record(ctx context.Context, input AuditEventInput) error {
	actor, _ := AuditActorFromContext(ctx)
	return r.RecordWithActor(ctx, actor, input)
}

func (r DBAuditRecorder) RecordWithActor(ctx context.Context, actor AuditActorContext, input AuditEventInput) error {
	if r.DB == nil {
		return fmt.Errorf("audit recorder database is required")
	}
	id, err := r.newID("aud")
	if err != nil {
		return err
	}
	_, err = CreateAuditEvent(ctx, r.DB, AuditEventCreateRequest{
		NewID:      id,
		NowMillis:  r.now(ctx),
		Actor:      actor,
		EventInput: input,
	})
	return err
}

func (r DBAuditRecorder) RecordAudit(ctx context.Context, actor shared.AuditActor, event shared.AuditEvent) error {
	return r.RecordWithActor(ctx, actor, event)
}

type NoopAuditRecorder struct{}

func (NoopAuditRecorder) Record(context.Context, AuditEventInput) error {
	return nil
}

func (NoopAuditRecorder) RecordAudit(context.Context, shared.AuditActor, shared.AuditEvent) error {
	return nil
}

func (r DBAuditRecorder) now(ctx context.Context) int64 {
	if r.NowMillis != nil {
		return r.NowMillis(ctx)
	}
	return shared.ContextNow(ctx)
}

func (r DBAuditRecorder) newID(prefix string) (string, error) {
	if r.NewID != nil {
		return r.NewID(prefix)
	}
	return shared.RandomID(prefix)
}
