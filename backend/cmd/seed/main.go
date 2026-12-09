// seed verifies and populates authoritative master data without deleting marketplace data.
// Usage: go run ./cmd/seed
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/your-org/used-tools-marketplace/internal/config"
	"github.com/your-org/used-tools-marketplace/internal/database"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()

	pool, err := pgxpool.New(context.Background(), cfg.DSN())
	if err != nil {
		log.Fatalf("connect failed: %v", err)
	}
	defer pool.Close()

	ctx := context.Background()

	if err := database.VerifyOrSeed(ctx, pool, ""); err != nil {
		log.Fatalf("master data seed failed: %v", err)
	}

	fmt.Println("\n✓ Authoritative master data verified. Existing users and marketplace data were preserved.")
	os.Exit(0)
}
