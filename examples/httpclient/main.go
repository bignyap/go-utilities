package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/bignyap/go-utilities/httpclient"
)

func main() {
	cfg := httpclient.DefaultConfig()
	cfg.Timeout = 10 * time.Second

	client := httpclient.NewHystixClient("https://httpbin.org", cfg, nil)

	var resp map[string]interface{}
	err := client.DoRequestWithContext(context.Background(), http.MethodGet, "/get", map[string]string{"hello": "world"}, nil, &resp, nil)
	if err != nil {
		log.Fatalf("request failed: %v", err)
	}

	fmt.Printf("Response keys: %d\n", len(resp))
}
