package audit

import (
	"context"
	"fmt"

	"github.com/bignyap/go-utilities/outbox"
)

// Record writes a normalized, redacted audit Event into the service's transactional outbox table
// inside the caller's database transaction (pgx.Tx).
func Record(ctx context.Context, db outbox.DBTX, evt Event) error {
	return recordWithDefaultService(ctx, db, "", evt)
}

// Recorder binds a default service name for convenient transactional audit recording.
type Recorder struct {
	service string
}

// NewRecorder creates a Recorder bound to a service name (e.g. "kgb-directory").
func NewRecorder(service string) *Recorder {
	return &Recorder{service: service}
}

// Record writes an audit Event inside the caller's database transaction using the Recorder's service name.
func (r *Recorder) Record(ctx context.Context, db outbox.DBTX, evt Event) error {
	svc := ""
	if r != nil {
		svc = r.service
	}
	return recordWithDefaultService(ctx, db, svc, evt)
}

func recordWithDefaultService(ctx context.Context, db outbox.DBTX, defaultService string, evt Event) error {
	evt.Normalize(ctx, defaultService)
	if err := evt.Validate(); err != nil {
		return fmt.Errorf("invalid audit event: %w", err)
	}

	routingKey := evt.TenantID
	if routingKey == "" {
		routingKey = "platform"
	}

	return outbox.Record(
		ctx,
		db,
		StreamName,
		evt.Action,
		evt,
		outbox.WithKey(routingKey),
		outbox.WithHeader("service", evt.Service),
		outbox.WithHeader("event_id", evt.EventID),
	)
}
