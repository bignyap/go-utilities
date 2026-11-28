package main

import (
	"context"
	"fmt"
	"log"

	"github.com/bignyap/go-utilities/database"
	"github.com/jackc/pgx/v5"
)

func main() {
	cs := &database.ConnectionString{
		Host:     "localhost",
		Port:     "5432",
		User:     "postgres",
		Password: "password",
		Database: "appdb",
		Options:  map[string]string{"sslmode": "disable"},
	}

	poolCfg := database.DefaultPoolConfig()
	poolCfg.EnableTenantScoped = true

	conn, err := database.NewConnection(database.PostgresDriver, cs, poolCfg)
	if err != nil {
		log.Fatalf("failed to create connection: %v", err)
	}
	if err := conn.Connect(); err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	ctx := context.Background()
	err = database.WithTenantTx(ctx, conn.GetPgxPool(), "tenant-123", func(tx pgx.Tx) error {
		page := database.NewPagination(1, 20)
		fmt.Printf("Querying page limit=%d offset=%d\n", page.Limit, page.Offset)
		return nil
	})
	if err != nil && !database.IsUniqueViolation(err) {
		log.Fatalf("transaction failed: %v", err)
	}
}
