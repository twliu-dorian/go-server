package db

import (
	"context"
	"database/sql"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"time"
)

func Migrate(dir string) {
	entries := []string{}
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && filepath.Ext(path) == ".sql" {
			entries = append(entries, path)
		}
		return nil
	})
	sort.Strings(entries)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	tx, err := DB.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		log.Fatal("begin migrate:", err)
	}

	for _, p := range entries {
		b, err := os.ReadFile(p)
		if err != nil {
			_ = tx.Rollback()
			log.Fatalf("read %s: %v", p, err)
		}
		if _, err := tx.ExecContext(ctx, string(b)); err != nil {
			_ = tx.Rollback()
			log.Fatalf("exec %s: %v", p, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal("commit migrate:", err)
	}
}
