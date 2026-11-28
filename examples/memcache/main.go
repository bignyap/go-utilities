package main

import (
	"fmt"
	"time"

	"github.com/bignyap/go-utilities/memcache"
)

func main() {
	cache := memcache.New(memcache.Config{
		DefaultTTL:      5 * time.Minute,
		CleanupInterval: 10 * time.Minute,
	})

	cache.Set("user:1", "alice", 1*time.Minute)

	if val, ok := cache.Get("user:1"); ok {
		fmt.Println("Cache hit:", val)
	}
	fmt.Println("Item count:", cache.Stats())
}
