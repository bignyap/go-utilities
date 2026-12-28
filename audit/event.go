package audit

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
)

const (
	// StreamName is the canonical Redis Stream / Kafka topic for platform audit events.
	StreamName = "audit:events"

	// SchemaVersion is the current envelope version for AuditEvent.
	SchemaVersion = 1

	// Actor types
	ActorTypeUser    = "user"
	ActorTypeService = "service"
	ActorTypeSystem  = "system"

	// Outcomes
	OutcomeSuccess = "success"
	OutcomeDenied  = "denied"
	OutcomeFailure = "failure"
)

// Canonical dot-delimited action names (<domain>.<verb>).
const (
	// Tenants & Plans
	ActionTenantCreated        = "tenant.created"
	ActionTenantUpdated        = "tenant.updated"
	ActionTenantProvisioned    = "tenant.provisioned"
	ActionTenantDeprovisioned  = "tenant.deprovisioned"
	ActionTenantPlanChanged    = "tenant.plan_changed"
	ActionTenantTrialExpired   = "tenant.trial_expired"
	ActionTenantSettingUpdated = "tenant.setting_updated"

	// Identity & Access
	ActionUserCreated           = "user.created"
	ActionUserUpdated           = "user.updated"
	ActionUserDeleted           = "user.deleted"
	ActionUserProfileUpdated    = "user.profile_updated"
	ActionUserSignupCompleted   = "user.signup_completed"
	ActionUserKeycloakSynced    = "user.keycloak_synced"
	ActionOrganizationCreated   = "organization.created"
	ActionMembershipAdded       = "membership.added"
	ActionMembershipRemoved     = "membership.removed"
	ActionRoleCreated           = "role.created"
	ActionRoleUpdated           = "role.updated"
	ActionRoleDeleted           = "role.deleted"
	ActionRoleAssigned          = "role.assigned"
	ActionRoleRevoked           = "role.revoked"
	ActionRolePermissionAdded   = "role.permission_added"
	ActionRolePermissionRemoved = "role.permission_removed"
	ActionRoleBundleApplied     = "role.bundle_applied"

	// Platform Catalog (Global Admin)
	ActionPlanCreated               = "plan.created"
	ActionPlanUpdated               = "plan.updated"
	ActionApplicationCreated        = "application.created"
	ActionApplicationUpdated        = "application.updated"
	ActionApplicationDeleted        = "application.deleted"
	ActionPermissionTemplateCreated = "permission_template.created"
	ActionPermissionTemplateUpdated = "permission_template.updated"
	ActionPermissionTemplateDeleted = "permission_template.deleted"
	ActionSettingDefinitionCreated  = "setting_definition.created"
	ActionSettingDefinitionUpdated  = "setting_definition.updated"
	ActionSettingDefinitionDeleted  = "setting_definition.deleted"

	// Security & Compliance
	ActionSecurityMFAReconciled = "security.mfa_reconciled"
	ActionSecurityAuthnFailed   = "security.authn_failed"
	ActionSecurityAuthzDenied   = "security.authz_denied"
	ActionAuditLogsPurged       = "audit.logs_purged"
	ActionAuditLogsExported     = "audit.logs_exported"
)

// Actor identifies who performed an audited action.
type Actor struct {
	Type        string   `json:"type"`
	ID          string   `json:"id"`
	KeycloakSub string   `json:"keycloak_sub,omitempty"`
	Email       string   `json:"email,omitempty"`
	Roles       []string `json:"roles,omitempty"`
}

// Resource identifies the target entity of an audited action.
type Resource struct {
	Type string `json:"type"`
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// Changes captures explicitly whitelisted before/after field snapshots.
type Changes struct {
	Before map[string]any `json:"before,omitempty"`
	After  map[string]any `json:"after,omitempty"`
}

// RequestContext captures HTTP and distributed tracing context at event time.
type RequestContext struct {
	IPAddress  string `json:"ip_address,omitempty"`
	UserAgent  string `json:"user_agent,omitempty"`
	RequestID  string `json:"request_id,omitempty"`
	TraceID    string `json:"trace_id,omitempty"`
	HTTPMethod string `json:"http_method,omitempty"`
	HTTPRoute  string `json:"http_route,omitempty"`
}

// Event is the canonical cross-service audit event envelope published to audit:events.
type Event struct {
	EventID       string         `json:"event_id"`
	SchemaVersion int            `json:"schema_version"`
	OccurredAt    time.Time      `json:"occurred_at"`
	Service       string         `json:"service"`
	TenantID      string         `json:"tenant_id,omitempty"`
	Actor         Actor          `json:"actor"`
	Action        string         `json:"action"`
	Outcome       string         `json:"outcome"`
	Resource      Resource       `json:"resource"`
	Changes       *Changes       `json:"changes,omitempty"`
	Context       RequestContext `json:"context,omitempty"`
	Metadata      map[string]any `json:"metadata,omitempty"`
}

// Normalize populates default envelope fields, merges ActorContext from ctx, and redacts sensitive keys.
func (e *Event) Normalize(ctx context.Context, defaultService string) {
	if e.EventID == "" {
		if id, err := uuid.NewV7(); err == nil {
			e.EventID = id.String()
		} else {
			e.EventID = uuid.NewString()
		}
	}
	if e.SchemaVersion == 0 {
		e.SchemaVersion = SchemaVersion
	}
	if e.OccurredAt.IsZero() {
		e.OccurredAt = time.Now().UTC()
	} else {
		e.OccurredAt = e.OccurredAt.UTC()
	}
	if e.Outcome == "" {
		e.Outcome = OutcomeSuccess
	}

	if ac, ok := ActorContextFromContext(ctx); ok {
		if e.Service == "" && ac.Service != "" {
			e.Service = ac.Service
		}
		if e.TenantID == "" && ac.TenantID != "" {
			e.TenantID = ac.TenantID
		}
		if e.Actor.Type == "" {
			e.Actor.Type = ac.Actor.Type
		}
		if e.Actor.ID == "" {
			e.Actor.ID = ac.Actor.ID
		}
		if e.Actor.KeycloakSub == "" {
			e.Actor.KeycloakSub = ac.Actor.KeycloakSub
		}
		if e.Actor.Email == "" {
			e.Actor.Email = ac.Actor.Email
		}
		if len(e.Actor.Roles) == 0 && len(ac.Actor.Roles) > 0 {
			e.Actor.Roles = append([]string(nil), ac.Actor.Roles...)
		}
		if e.Context.IPAddress == "" {
			e.Context.IPAddress = ac.Request.IPAddress
		}
		if e.Context.UserAgent == "" {
			e.Context.UserAgent = ac.Request.UserAgent
		}
		if e.Context.RequestID == "" {
			e.Context.RequestID = ac.Request.RequestID
		}
		if e.Context.TraceID == "" {
			e.Context.TraceID = ac.Request.TraceID
		}
		if e.Context.HTTPMethod == "" {
			e.Context.HTTPMethod = ac.Request.HTTPMethod
		}
		if e.Context.HTTPRoute == "" {
			e.Context.HTTPRoute = ac.Request.HTTPRoute
		}
	}

	if e.Service == "" {
		e.Service = defaultService
	}
	if e.Context.TraceID == "" && ctx != nil {
		if sc := trace.SpanContextFromContext(ctx); sc.HasTraceID() {
			e.Context.TraceID = sc.TraceID().String()
		}
	}
	if e.Actor.Type == "" && e.Actor.ID == "" {
		e.Actor.Type = ActorTypeSystem
		e.Actor.ID = "unknown"
	}

	if e.Changes != nil {
		if len(e.Changes.Before) > 0 {
			e.Changes.Before = RedactMap(e.Changes.Before)
		}
		if len(e.Changes.After) > 0 {
			e.Changes.After = RedactMap(e.Changes.After)
		}
	}
	if len(e.Metadata) > 0 {
		e.Metadata = RedactMap(e.Metadata)
	}
}

// Validate checks that required fields are present before persistence.
func (e *Event) Validate() error {
	if e.Service == "" {
		return errors.New("audit event service cannot be empty")
	}
	if e.Action == "" {
		return errors.New("audit event action cannot be empty")
	}
	if e.Resource.Type == "" {
		return errors.New("audit event resource.type cannot be empty")
	}
	if e.Actor.Type == "" {
		return errors.New("audit event actor.type cannot be empty")
	}
	if e.Actor.ID == "" {
		return errors.New("audit event actor.id cannot be empty")
	}
	return nil
}
