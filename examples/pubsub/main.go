package main

import (
	"context"
	"fmt"
	"log"

	"github.com/bignyap/go-utilities/pubsub"
)

func main() {
	ctx := context.Background()

	client, err := pubsub.NewPubSub(pubsub.Config{
		Type:      "redis",
		Enabled:   true,
		Namespace: "myapp",
		Redis:     &pubsub.RedisConfig{URL: "localhost:6379"},
	})
	if err != nil {
		log.Fatalf("failed to create pubsub client: %v", err)
	}
	defer client.Close()

	id, err := client.PublishStream(ctx, "events", map[string]interface{}{
		"event": "user.registered",
		"id":    "u-123",
	}, pubsub.WithMaxLen(1000, true))
	if err != nil {
		log.Fatalf("publish stream failed: %v", err)
	}
	fmt.Println("Published stream message ID:", id)
}
