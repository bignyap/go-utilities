package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/bignyap/go-utilities/counter"
	"github.com/bignyap/go-utilities/redis"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	rdb, err := redis.New(ctx, redis.DefaultConfig())
	if err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}
	defer rdb.Close()

	cw := counter.NewCounterWorker(rdb, 5*time.Second, 100, 1024)
	go cw.Start(ctx)

	cw.Increment("api_calls", "tenant-1", 1)
	if err := cw.FlushNow("api_calls", ctx); err != nil {
		log.Printf("flush error: %v", err)
	}
	cw.Stop()
	fmt.Println("Counter worker stopped cleanly")
}
