package audit

import (
	"context"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/trace"
)

type actorContextKey struct{}

// ActorContext holds request-scoped actor and tracing metadata propagated through context.Context.
type ActorContext struct {
	Service  string
	TenantID string
	Actor    Actor
	Request  RequestContext
}

// WithActorContext attaches an ActorContext to ctx.
func WithActorContext(ctx context.Context, ac ActorContext) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, actorContextKey{}, ac)
}

// ActorContextFromContext retrieves ActorContext from ctx if present.
func ActorContextFromContext(ctx context.Context) (ActorContext, bool) {
	if ctx == nil {
		return ActorContext{}, false
	}
	ac, ok := ctx.Value(actorContextKey{}).(ActorContext)
	return ac, ok
}

// WithSystemActor attaches a system/job actor (e.g. "trial-expiry-job", "mfa-reconcile") to ctx.
func WithSystemActor(ctx context.Context, jobName string) context.Context {
	ac, _ := ActorContextFromContext(ctx)
	ac.Actor = Actor{
		Type: ActorTypeSystem,
		ID:   jobName,
	}
	return WithActorContext(ctx, ac)
}

// WithServiceActor attaches a service-to-service actor (e.g. "kgb-keycloak-sync") to ctx.
func WithServiceActor(ctx context.Context, serviceName string) context.Context {
	ac, _ := ActorContextFromContext(ctx)
	ac.Actor = Actor{
		Type: ActorTypeService,
		ID:   serviceName,
	}
	return WithActorContext(ctx, ac)
}

// ContextMiddleware extracts authenticated actor and HTTP metadata from Gin context
// and attaches an ActorContext onto c.Request.Context() for downstream service layers.
// Register this middleware AFTER auth middleware (RequireAuth / ServiceAuth).
func ContextMiddleware(serviceName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		var actor Actor
		if euid := getString(c, "external_user_id"); euid != "" {
			actor.Type = ActorTypeUser
			actor.ID = euid
			actor.KeycloakSub = getString(c, "user_id")
		} else if sub := getString(c, "user_id"); sub != "" {
			actor.Type = ActorTypeUser
			actor.ID = sub
			actor.KeycloakSub = sub
		} else if svc := getString(c, "service_name"); svc != "" {
			actor.Type = ActorTypeService
			actor.ID = svc
		} else {
			actor.Type = ActorTypeSystem
			actor.ID = "anonymous"
		}

		actor.Email = getString(c, "email")
		if rawRoles, ok := c.Get("roles"); ok {
			if roles, ok := rawRoles.([]string); ok && len(roles) > 0 {
				actor.Roles = append([]string(nil), roles...)
			}
		}

		reqID := c.GetHeader("X-Request-ID")
		if reqID == "" {
			reqID = c.GetHeader("X-Correlation-ID")
		}

		traceID := ""
		if sc := trace.SpanContextFromContext(ctx); sc.HasTraceID() {
			traceID = sc.TraceID().String()
		}

		route := c.FullPath()
		if route == "" {
			route = c.Request.URL.Path
		}

		ac := ActorContext{
			Service:  serviceName,
			TenantID: getString(c, "tenant_id"),
			Actor:    actor,
			Request: RequestContext{
				IPAddress:  c.ClientIP(),
				UserAgent:  c.Request.UserAgent(),
				RequestID:  reqID,
				TraceID:    traceID,
				HTTPMethod: c.Request.Method,
				HTTPRoute:  route,
			},
		}

		c.Request = c.Request.WithContext(WithActorContext(ctx, ac))
		c.Next()
	}
}

func getString(c *gin.Context, key string) string {
	if v, ok := c.Get(key); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
