package audit

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/bignyap/go-utilities/logger"
	"github.com/bignyap/go-utilities/pubsub"
	"github.com/gin-gonic/gin"
)

const (
	defaultEdgeMaxInFlight    = 64
	defaultEdgePublishTimeout = 3 * time.Second
	sensitiveReadMetaKey      = "_kgb_audit_sensitive_read"
)

type sensitiveReadTag struct {
	ResourceType string
	Action       string
}

// EdgePublisher abstracts stream publishing (satisfied by pubsub.Client).
type EdgePublisher interface {
	PublishStream(ctx context.Context, stream string, message interface{}, opts ...pubsub.StreamOption) (string, error)
}

// EdgeAuditConfig configures asynchronous edge auditing for 401/403 denials and tagged sensitive reads.
type EdgeAuditConfig struct {
	Service        string
	Publisher      EdgePublisher
	Logger         logger.Logger
	MaxInFlight    int
	PublishTimeout time.Duration
}

// TagSensitiveRead marks a specific route (e.g. audit log export or PII export) so EdgeAuditMiddleware
// emits an audit event whenever the route returns a 2xx response.
func TagSensitiveRead(resourceType, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(sensitiveReadMetaKey, sensitiveReadTag{
			ResourceType: resourceType,
			Action:       action,
		})
		c.Next()
	}
}

// EdgeAuditMiddleware asynchronously publishes edge audit events for:
//   - 401 Unauthorized / 403 Forbidden responses (which never open a DB transaction)
//   - 2xx responses on routes explicitly tagged with TagSensitiveRead(...)
//
// It uses a bounded non-blocking semaphore so it can never stall or fail HTTP requests.
func EdgeAuditMiddleware(cfg EdgeAuditConfig) gin.HandlerFunc {
	maxInFlight := cfg.MaxInFlight
	if maxInFlight <= 0 {
		maxInFlight = defaultEdgeMaxInFlight
	}
	timeout := cfg.PublishTimeout
	if timeout <= 0 {
		timeout = defaultEdgePublishTimeout
	}
	sem := make(chan struct{}, maxInFlight)

	return func(c *gin.Context) {
		c.Next()

		if cfg.Publisher == nil {
			return
		}

		status := c.Writer.Status()
		var evt *Event

		switch {
		case status == http.StatusUnauthorized:
			route := c.FullPath()
			if route == "" {
				route = c.Request.URL.Path
			}
			evt = &Event{
				Service: cfg.Service,
				Action:  ActionSecurityAuthnFailed,
				Outcome: OutcomeDenied,
				Resource: Resource{
					Type: "http_endpoint",
					ID:   route,
				},
				Metadata: map[string]any{
					"status_code": status,
				},
			}
		case status == http.StatusForbidden:
			route := c.FullPath()
			if route == "" {
				route = c.Request.URL.Path
			}
			evt = &Event{
				Service: cfg.Service,
				Action:  ActionSecurityAuthzDenied,
				Outcome: OutcomeDenied,
				Resource: Resource{
					Type: "http_endpoint",
					ID:   route,
				},
				Metadata: map[string]any{
					"status_code": status,
				},
			}
		case status >= 200 && status < 300:
			if raw, ok := c.Get(sensitiveReadMetaKey); ok {
				if tag, ok := raw.(sensitiveReadTag); ok && tag.Action != "" {
					evt = &Event{
						Service: cfg.Service,
						Action:  tag.Action,
						Outcome: OutcomeSuccess,
						Resource: Resource{
							Type: tag.ResourceType,
							ID:   c.Param("id"),
						},
						Metadata: map[string]any{
							"status_code": status,
						},
					}
				}
			}
		}

		if evt == nil {
			return
		}

		reqCtx := c.Request.Context()
		evt.Normalize(reqCtx, cfg.Service)
		if evt.Context.IPAddress == "" {
			evt.Context.IPAddress = c.ClientIP()
		}
		if evt.Context.UserAgent == "" {
			evt.Context.UserAgent = c.Request.UserAgent()
		}
		if evt.Context.HTTPMethod == "" {
			evt.Context.HTTPMethod = c.Request.Method
		}
		if evt.Context.HTTPRoute == "" {
			if fp := c.FullPath(); fp != "" {
				evt.Context.HTTPRoute = fp
			} else {
				evt.Context.HTTPRoute = c.Request.URL.Path
			}
		}
		if err := evt.Validate(); err != nil {
			return
		}

		payloadBytes, err := json.Marshal(evt)
		if err != nil {
			return
		}
		routingKey := evt.TenantID
		if routingKey == "" {
			routingKey = "platform"
		}

		select {
		case sem <- struct{}{}:
			bgBase := context.WithoutCancel(reqCtx)
			evCopy := *evt
			go func() {
				defer func() {
					_ = recover()
					<-sem
				}()
				pubCtx, cancel := context.WithTimeout(bgBase, timeout)
				defer cancel()
				streamMsg := map[string]any{
					"event_type": evCopy.Action,
					"service":    evCopy.Service,
					"event_id":   evCopy.EventID,
					"payload":    string(payloadBytes),
				}
				if _, pubErr := cfg.Publisher.PublishStream(pubCtx, StreamName, streamMsg, pubsub.WithKey(routingKey)); pubErr != nil && cfg.Logger != nil {
					cfg.Logger.Warn(pubCtx, "Failed to publish edge audit event",
						logger.String("action", evCopy.Action),
						logger.String("error", pubErr.Error()),
					)
				}
			}()
		default:
			// Drop best-effort edge audit event when bounded worker pool is saturated
		}
	}
}
