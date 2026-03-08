package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // Standard library driver needed by goose
	"github.com/pressly/goose/v3"

	"github.com/xeuxdev/go-blog-api/config"
)

// DB is a global variable to hold the database connection pool
var DB *pgxpool.Pool

// Connect initializes the database connection and runs migrations
func Connect() {
	cfg := config.GetConfig()

	// 1. Connection string
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=require",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
	)

	fmt.Println("Connecting to database...")

	// 2. Create a new pgx connection pool
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}

	// 3. Ping the database to ensure connection is actually established
	err = pool.Ping(context.Background())
	if err != nil {
		log.Fatalf("Unable to ping database: %v\n", err)
	}

	DB = pool
	fmt.Println("Successfully connected to the database!")

	// 4. Run Migrations using goose
	runMigrations(dsn)
}

func runMigrations(dsn string) {
	fmt.Println("Running database migrations...")

	// Goose requires a standard *sql.DB connection, so we open one using the pgx driver
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("Goose could not connect: %v\n", err)
	}
	defer db.Close()

	// Tell goose to use the postgres dialect
	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatalf("Goose failed to set dialect: %v\n", err)
	}

	// Run all "Up" migrations from the "migrations" directory
	if err := goose.Up(db, "migrations"); err != nil {
		log.Fatalf("Goose failed to migrate: %v\n", err)
	}

	fmt.Println("Migrations ran successfully!")
}
