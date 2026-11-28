package main

import (
	"context"
	"log"

	"github.com/bignyap/go-utilities/database"
	"github.com/bignyap/go-utilities/logger"
	"github.com/bignyap/go-utilities/outbox"
	"github.com/bignyap/go-utilities/pubsub"
	"github.com/jackc/pgx/v5"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	appLog := logger.GetGlobalLogger()

	conn, err := database.NewConnection(database.PostgresDriver, &database.ConnectionString{
		Host: "localhost", Port: "5432", User: "postgres", Password: "password", Database: "appdb",
		Options: map[string]string{"sslmode": "disable"},
	}, nil)
	if err != nil || conn.Connect() != nil {
		log.Fatalf("db connect failed: %v", err)
	}
	defer conn.Close()

	ps, err := pubsub.NewPubSub(pubsub.Config{
		Type:    "redis",
		Enabled: true,
		Redis:   &pubsub.RedisConfig{URL: "localhost:6379"},
	})
	if err != nil {
		log.Fatalf("pubsub failed: %v", err)
	}
	defer ps.Close()

	// Record an event atomically inside a DB transaction
	_ = database.WithTx(ctx, conn.GetPgxPool(), func(tx pgx.Tx) error {
		return outbox.Record(ctx, tx, "orders", "order.created", map[string]any{"order_id": "ord-1"}, outbox.WithKey("tenant-1"))
	})

	// Run the relay worker
	relay := outbox.NewRelay(conn.GetPgxPool(), ps, appLog, outbox.WithDLQStream("orders:dlq"))
	_ = relay.Start(ctx)
}
