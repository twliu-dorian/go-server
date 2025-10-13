// db/migrate.go
package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"sort"
)

func Migrate(d *sql.DB, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	// sort by filename to run in order: 001_..., 002_..., etc.
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		// only run .sql files
		if filepath.Ext(e.Name()) != ".sql" {
			continue
		}
		path := filepath.Join(dir, e.Name())
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if _, err := d.Exec(string(b)); err != nil {
			return err
		}
	}
	return nil
}
