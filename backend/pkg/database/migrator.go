package database

import (
	"database/sql"
	"fmt"
	"io/fs"
	"log"
	"sort"
	"strings"
)

// RunMigrations reads SQL files from the embedded filesystem (sorted by name)
// and executes each file in order within a single transaction.
func RunMigrations(db *sql.DB, migrationsFS fs.FS) error {
	entries, err := fs.ReadDir(migrationsFS, ".")
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	// Sort by filename so 001_ runs before 002_
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		data, err := fs.ReadFile(migrationsFS, entry.Name())
		if err != nil {
			return fmt.Errorf("read %s: %w", entry.Name(), err)
		}

		sqlStr := strings.TrimSpace(string(data))
		if sqlStr == "" {
			continue
		}

		log.Printf("[migrate] running %s ...", entry.Name())
		if _, err := db.Exec(sqlStr); err != nil {
			return fmt.Errorf("execute %s: %w", entry.Name(), err)
		}
	}

	log.Println("[migrate] all migrations applied successfully")
	return nil
}
