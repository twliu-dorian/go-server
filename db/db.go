package db

import (
	"context"
	"database/sql"
	"log"
	"time"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

// Open database and tune for SQLite.
// DSN enables foreign keys via _pragma.
func Init() {
	dsn := "file:app.db?_pragma=foreign_keys(ON)"
	var err error
	DB, err = sql.Open("sqlite", dsn)
	if err != nil {
		log.Fatal("open sqlite:", err)
	}

	// SQLite is file-based; keep connections small.
	DB.SetMaxOpenConns(1)
	DB.SetMaxIdleConns(1)
	DB.SetConnMaxLifetime(0)

	// Simple ping with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := DB.PingContext(ctx); err != nil {
		log.Fatal("ping sqlite:", err)
	}
}
