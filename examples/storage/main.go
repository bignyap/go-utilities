package main

import (
	"bytes"
	"context"
	"fmt"
	"log"

	"github.com/bignyap/go-utilities/storage"
)

func main() {
	ctx := context.Background()

	// Uses STORAGE_TYPE ("minio" or "s3") and corresponding env vars.
	svc, err := storage.NewStorageService()
	if err != nil {
		log.Fatalf("failed to create storage service: %v", err)
	}

	data := []byte("hello storage")
	path, err := svc.Upload(ctx, "tenant-1", "notes/hello.txt", bytes.NewReader(data), int64(len(data)), "text/plain")
	if err != nil {
		log.Fatalf("upload failed: %v", err)
	}

	url, err := svc.GetPresignedURL(ctx, path, 300)
	if err != nil {
		log.Fatalf("presign failed: %v", err)
	}
	fmt.Printf("Uploaded to %s, presigned URL: %s\n", path, url)
}
