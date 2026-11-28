package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/bignyap/go-utilities/jwt"
)

func main() {
	// Configure AUTH_URL or AUTH_ALLOWED_HOSTS in your environment before calling ReloadConfig.
	jwt.ReloadConfig()

	req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer <your-jwt-token>")

	token, err := jwt.ExtractToken(req)
	if err != nil {
		log.Fatalf("missing token: %v", err)
	}

	claims, err := jwt.ParseAndVerifyJWT(token)
	if err != nil {
		log.Fatalf("invalid token: %v", err)
	}

	fmt.Printf("Verified claims: %v\n", claims)
}
