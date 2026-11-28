package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/bignyap/go-utilities/redis"
)

func main() {
	ctx := context.Background()

	cfg := redis.DefaultConfig()
	cfg.EnableTelemetry = true

	client, err := redis.New(ctx, cfg)
	if err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}
	defer client.Close()

	if err := client.Set(ctx, "greeting", "hello", time.Minute).Err(); err != nil {
		log.Fatalf("set failed: %v", err)
	}
	val, err := client.Get(ctx, "greeting").Result()
	if err != nil {
		log.Fatalf("get failed: %v", err)
	}
	fmt.Println("Redis value:", val)
}
