package audit

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/bignyap/go-utilities/pubsub"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockDBTX struct {
	sql  string
	args []any
	err  error
}

func (m *mockDBTX) Exec(_ context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	m.sql = sql
	m.args = arguments
	return pgconn.CommandTag{}, m.err
}

type mockEdgePublisher struct {
	mu       sync.Mutex
	stream   string
	messages []any
	done     chan struct{}
}

func (m *mockEdgePublisher) PublishStream(_ context.Context, stream string, message interface{}, _ ...pubsub.StreamOption) (string, error) {
	m.mu.Lock()
	m.stream = stream
	m.messages = append(m.messages, message)
	m.mu.Unlock()
	select {
	case m.done <- struct{}{}:
	default:
	}
	return "1-0", nil
}

func TestRecorder_RecordsNormalizedRedactedOutboxEvent(t *testing.T) {
	db := &mockDBTX{}
	rec := NewRecorder("kgb-directory")

	ctx := WithActorContext(context.Background(), ActorContext{
		Service:  "kgb-directory",
		TenantID: "tenant-123",
		Actor: Actor{
			Type:        ActorTypeUser,
			ID:          "user-456",
			KeycloakSub: "kc-sub-789",
			Email:       "admin@acme.com",
			Roles:       []string{"kgb-tenant-admin"},
		},
		Request: RequestContext{
			IPAddress:  "203.0.113.10",
			UserAgent:  "test-ua",
			RequestID:  "req-1",
			HTTPMethod: "PUT",
			HTTPRoute:  "/api/v1/kgb-directory/role/:id",
		},
	})

	err := rec.Record(ctx, db, Event{
		Action: ActionRolePermissionAdded,
		Resource: Resource{
			Type: "role",
			ID:   "role-1",
			Name: "Sales",
		},
		Changes: &Changes{
			Before: map[string]any{"permissions": []any{"crm.read"}, "client_secret": "old-secret"},
			After:  map[string]any{"permissions": []any{"crm.read", "crm.write"}, "client_secret": "new-secret"},
		},
		Metadata: map[string]any{
			"api_key": "test-api-key-value",
			"source":  "admin-ui",
		},
	})
	require.NoError(t, err)
	require.Len(t, db.args, 5)

	assert.Equal(t, StreamName, db.args[0])
	assert.Equal(t, "tenant-123", db.args[1])
	assert.Equal(t, ActionRolePermissionAdded, db.args[2])

	payloadBytes, ok := db.args[3].([]byte)
	require.True(t, ok)

	var decoded Event
	require.NoError(t, json.Unmarshal(payloadBytes, &decoded))

	assert.NotEmpty(t, decoded.EventID)
	assert.Equal(t, SchemaVersion, decoded.SchemaVersion)
	assert.Equal(t, "kgb-directory", decoded.Service)
	assert.Equal(t, "tenant-123", decoded.TenantID)
	assert.Equal(t, OutcomeSuccess, decoded.Outcome)
	assert.Equal(t, "user-456", decoded.Actor.ID)
	assert.Equal(t, "kc-sub-789", decoded.Actor.KeycloakSub)
	assert.Equal(t, "admin@acme.com", decoded.Actor.Email)
	assert.Equal(t, RedactedValue, decoded.Changes.Before["client_secret"])
	assert.Equal(t, RedactedValue, decoded.Changes.After["client_secret"])
	assert.Equal(t, RedactedValue, decoded.Metadata["api_key"])
	assert.Equal(t, "admin-ui", decoded.Metadata["source"])
}

func TestWithSystemActor_PlatformRoutingKey(t *testing.T) {
	db := &mockDBTX{}
	ctx := WithSystemActor(context.Background(), "trial-expiry-job")

	err := Record(ctx, db, Event{
		Service: "kgb-directory",
		Action:  ActionTenantTrialExpired,
		Resource: Resource{
			Type: "tenant",
			ID:   "tenant-99",
		},
	})
	require.NoError(t, err)
	assert.Equal(t, "platform", db.args[1])

	var decoded Event
	require.NoError(t, json.Unmarshal(db.args[3].([]byte), &decoded))
	assert.Equal(t, ActorTypeSystem, decoded.Actor.Type)
	assert.Equal(t, "trial-expiry-job", decoded.Actor.ID)
}

func TestContextMiddleware_PopulatesActorContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("tenant_id", "t-1")
		c.Set("external_user_id", "u-1")
		c.Set("user_id", "sub-1")
		c.Set("email", "u@example.com")
		c.Set("roles", []string{"kgb-admin"})
		c.Next()
	})
	r.Use(ContextMiddleware("kgb-directory"))

	var got ActorContext
	var found bool
	r.POST("/api/v1/kgb-directory/role/:id", func(c *gin.Context) {
		got, found = ActorContextFromContext(c.Request.Context())
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/kgb-directory/role/42", nil)
	req.Header.Set("X-Request-ID", "req-abc")
	req.Header.Set("User-Agent", "Mozilla/Test")
	r.ServeHTTP(httptest.NewRecorder(), req)

	require.True(t, found)
	assert.Equal(t, "kgb-directory", got.Service)
	assert.Equal(t, "t-1", got.TenantID)
	assert.Equal(t, ActorTypeUser, got.Actor.Type)
	assert.Equal(t, "u-1", got.Actor.ID)
	assert.Equal(t, "sub-1", got.Actor.KeycloakSub)
	assert.Equal(t, "req-abc", got.Request.RequestID)
	assert.Equal(t, "/api/v1/kgb-directory/role/:id", got.Request.HTTPRoute)
}

func TestEdgeAuditMiddleware_Captures403AndSensitiveRead(t *testing.T) {
	gin.SetMode(gin.TestMode)
	pub := &mockEdgePublisher{done: make(chan struct{}, 4)}

	r := gin.New()
	r.Use(ContextMiddleware("kgb-directory"))
	r.Use(EdgeAuditMiddleware(EdgeAuditConfig{
		Service:   "kgb-directory",
		Publisher: pub,
	}))
	r.GET("/api/v1/forbidden", func(c *gin.Context) {
		c.Status(http.StatusForbidden)
	})
	r.GET("/api/v1/audit-logs/export", TagSensitiveRead("audit_log", ActionAuditLogsExported), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	r.GET("/api/v1/normal", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/v1/forbidden", nil))
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/v1/audit-logs/export", nil))
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/v1/normal", nil))

	for i := 0; i < 2; i++ {
		select {
		case <-pub.done:
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for edge audit publish #%d", i+1)
		}
	}

	pub.mu.Lock()
	defer pub.mu.Unlock()
	assert.Equal(t, StreamName, pub.stream)
	assert.Len(t, pub.messages, 2)
}
