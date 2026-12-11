package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"event-management/ent"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
)

func Connect() *ent.Client {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	// Build PostgreSQL connection string
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_SSLMODE"),
	)

	// Open database connection
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}

	// Verify connection
	if err := db.Ping(); err != nil {
		log.Fatal("Database ping failed:", err)
	}

	if _, err := db.Exec(`CREATE EXTENSION IF NOT EXISTS pg_trgm`); err != nil {
		log.Fatal("Failed to enable PostgreSQL pg_trgm extension:", err)
	}

	// Create Ent SQL driver
	driver := entsql.OpenDB(dialect.Postgres, db)

	// Create Ent client
	client := ent.NewClient(ent.Driver(driver))

	log.Println("PostgreSQL connected successfully")

	return client
}
