package main

import (
	"context"
	"log"

	"github.com/caesar-john/vanessa-laundry-project/internal/config"
	"github.com/caesar-john/vanessa-laundry-project/internal/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	db, err := database.OpenForMigration(ctx, cfg.DatabaseDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := database.Migrate(ctx, db, cfg.MigrationDir); err != nil {
		log.Fatal(err)
	}
	log.Println("Migration berhasil diterapkan")
}
