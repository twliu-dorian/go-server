package main

import (
	"log"
	"os"
	"path/filepath"

	"database/sql"

	_ "github.com/mattn/go-sqlite3"

	"github.com/gin-gonic/gin"

	"go-server/db"   // adjust module path as needed
	"go-server/user" // adjust module path as needed
)

func openDB(dsn string) *sql.DB {
	d, err := sql.Open("sqlite3", dsn)
	if err != nil {
		log.Fatal(err)
	}
	return d
}

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "file:app.db?_foreign_keys=on"
	}

	d := openDB(dsn)
	defer d.Close()

	// run migrations
	wd, _ := os.Getwd()
	if err := db.Migrate(d, filepath.Join(wd, "migrations")); err != nil {
		log.Fatal(err)
	}

	store := user.NewStore(d)
	issuer := user.NewOpaqueTokenIssuer()
	svc := user.NewService(store, issuer)

	r := gin.Default()
	user.RegisterRoutes(r, svc)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
