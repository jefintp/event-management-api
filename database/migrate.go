package database

import (
	"context"
	"log"

	"event-management/ent"
)

func Migrate(client *ent.Client) {
	err := client.Schema.Create(context.Background())
	if err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	log.Println("Database migrations completed successfully")
}
