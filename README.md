# Go Utilities

A modular collection of reusable Go components to simplify backend development. It includes structured logging, resilient HTTP clients, Kafka & Redis Pub/Sub/Streams, PostgreSQL connection/tenant/outbox utilities, HTTP/gRPC server setup, OpenTelemetry, JWT verification, KMS envelope encryption, object storage, and WebSockets.

---

## Packages

| Package | Description | Example |
| :--- | :--- | :--- |
| `converter` | Type conversions for strings, `sql.Null*`, `pgtype.*`, and `TimeOrDate` | [examples/converter](examples/converter/main.go) |
| `counter` | Buffered in-memory counter worker with periodic/threshold Redis flushes | [examples/counter](examples/counter/main.go) |
| `crypto` | Envelope encryption (`AES-256-GCM`) with pluggable KMS (`local`, `vault`) | [examples/crypto](examples/crypto/main.go) |
| `database` | PostgreSQL (`pgxpool`), MySQL, SQLite connections, `WithTx`, tenant RLS, pagination, PG error helpers | [examples/database](examples/database/main.go) |
| `formvalidator` | HTTP form parsing and typed field validation using `converter` | [examples/formvalidator](examples/formvalidator/main.go) |
| `httpclient` | Resilient HTTP client with `heimdall/v7` retries, Hystrix circuit breaker, mTLS, and trace propagation | [examples/httpclient](examples/httpclient/main.go) |
| `jwt` | Keycloak/OIDC JWKS verification with caching, kid refresh, and issuer allowlisting | [examples/jwt](examples/jwt/main.go) |
| `kafka` | Sarama Kafka producer, consumer group, and config builders (Local & AWS MSK) | [examples/kafka](examples/kafka/main.go) |
| `logger` | Context-first structured logging (`zerolog` + `Mock` + `DefaultLogger`) | [examples/logger](examples/logger/main.go) |
| `memcache` | In-memory TTL cache wrapper built on `go-cache` | [examples/memcache](examples/memcache/main.go) |
| `otel` | OpenTelemetry tracing & metrics (`console`, `otlp`, `elastic-apm`), plus `otel/middleware` & `otel/grpc` | [examples/otel](examples/otel/example.go) |
| `outbox` | Transactional outbox writer and `LISTEN`/`NOTIFY` relay with DLQ support | [examples/outbox](examples/outbox/main.go) |
| `pubsub` | Unified Pub/Sub and Stream publisher/consumer over Redis, Kafka, or noop | [examples/pubsub](examples/pubsub/main.go) |
| `redis` | Single-node & cluster `redis.UniversalClient` factory with `redisotel` tracing/metrics | [examples/redis](examples/redis/main.go) |
| `server` | Gin HTTP server & gRPC server lifecycle, middleware (trace ID, CORS, recovery, redaction), and error mapping | [examples/server](examples/server/main.go) |
| `storage` | Object storage service (`minio`, `s3`) with upload, download, range, copy, delete, and presigned URLs | [examples/storage](examples/storage/main.go) |
| `websocket` | Thread-safe WebSocket hub, client read/write pumps, rooms/groups, and origin checks | [examples/websocket](examples/websocket/main.go) |

---

## Project Structure

```text
go-utilities/
├── converter/       # String, sql.Null*, pgtype, and time converters
├── counter/         # Buffered Redis counter worker
├── crypto/          # Envelope encryption & KMS providers (local, vault)
├── database/        # DB connections, transactions, tenant RLS, PG error helpers
├── examples/        # Runnable examples for every package
├── formvalidator/   # HTTP form parsing & validation
├── httpclient/      # HTTP client with retries, circuit breaker, mTLS, tracing
├── jwt/             # OIDC/Keycloak JWT & JWKS verification
├── kafka/           # Sarama producer, consumer group, and config helpers
├── logger/          # Context-aware structured logging (zerolog, mock, noop)
├── memcache/        # In-memory TTL cache
├── otel/            # OpenTelemetry provider, config, Gin middleware, gRPC interceptors
├── outbox/          # Transactional outbox writer & LISTEN/NOTIFY relay
├── pubsub/          # Unified Pub/Sub & Streams over Redis / Kafka
├── redis/           # Redis single-node & cluster client factory
├── server/          # HTTP (Gin) & gRPC server, middleware, structured errors
├── storage/         # Object storage (MinIO & AWS S3)
└── websocket/       # WebSocket hub, client pumps, and broadcasting
```

---

## Installation

```bash
go get github.com/bignyap/go-utilities
```

---

## Quick Usage Examples

### Logger

```go
package main

import (
	"context"

	"github.com/bignyap/go-utilities/logger"
)

func main() {
	log := logger.GetGlobalLogger()
	log.Info(context.Background(), "Application started", logger.String("env", "dev"))
}
```

### Database

```go
package main

import (
	"context"
	"log"

	"github.com/bignyap/go-utilities/database"
	"github.com/jackc/pgx/v5"
)

func main() {
	cs := &database.ConnectionString{
		Host: "localhost", Port: "5432", User: "user", Password: "password", Database: "dbname",
		Options: map[string]string{"sslmode": "disable"},
	}

	conn, err := database.NewConnection(database.PostgresDriver, cs, database.DefaultPoolConfig())
	if err != nil {
		log.Fatalf("failed to create connection: %v", err)
	}
	if err := conn.Connect(); err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	_ = database.WithTx(context.Background(), conn.GetPgxPool(), func(tx pgx.Tx) error {
		return nil
	})
}
```

### HTTP Client

```go
package main

import (
	"context"
	"net/http"

	"github.com/bignyap/go-utilities/httpclient"
)

func main() {
	client := httpclient.NewHystixClient("https://api.example.com", httpclient.DefaultConfig(), nil)
	var response map[string]interface{}
	if err := client.DoRequestWithContext(context.Background(), http.MethodGet, "/endpoint", nil, nil, &response, nil); err != nil {
		panic(err)
	}
}
```

### PubSub & Streams

```go
package main

import (
	"context"

	"github.com/bignyap/go-utilities/pubsub"
)

func main() {
	client, err := pubsub.NewPubSub(pubsub.Config{
		Type:    "redis",
		Enabled: true,
		Redis:   &pubsub.RedisConfig{URL: "localhost:6379"},
	})
	if err != nil {
		panic(err)
	}
	defer client.Close()

	_, _ = client.PublishStream(context.Background(), "events", map[string]interface{}{"event": "created"})
}
```

### Server (HTTP & gRPC)

```go
package main

import (
	"github.com/bignyap/go-utilities/logger"
	"github.com/bignyap/go-utilities/server"
)

func main() {
	cfg := server.DefaultConfig(server.ServerHTTP)
	srv := server.NewHTTPServer(cfg, server.WithLogger(logger.GetGlobalLogger()))
	_ = srv.Start()
}
```

---

## License

This project is licensed under the MIT License.
