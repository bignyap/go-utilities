package main

import (
	"context"
	"fmt"
	"log"

	"github.com/bignyap/go-utilities/crypto"
)

func main() {
	ctx := context.Background()

	svc, err := crypto.NewEncryptionServiceWithProvider(crypto.KMSProviderLocal)
	if err != nil {
		log.Fatalf("failed to create encryption service: %v", err)
	}
	defer svc.Close()

	aad := "tenant-123"
	encrypted, err := svc.EncryptMessage(ctx, []byte("secret payload"), aad)
	if err != nil {
		log.Fatalf("encrypt failed: %v", err)
	}

	decrypted, err := svc.DecryptMessage(ctx, encrypted, aad)
	if err != nil {
		log.Fatalf("decrypt failed: %v", err)
	}

	fmt.Printf("KeyID=%s Decrypted=%s\n", svc.GetKeyID(), string(decrypted))
}
