package storage

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"

	"github.com/Psylar87/gotab/internal/config"
)

var db *sql.DB

func Open() error {
	return openWithPath(config.DBPathname())
}

func openWithPath(path string) error {
	if err := config.EnsureDirs(); err != nil {
		return fmt.Errorf("failed to create directories: %w", err)
	}

	var err error
	db, err = sql.Open("sqlite", path)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	if err := initSchema(); err != nil {
		return fmt.Errorf("failed to initialize schema: %w", err)
	}

	return nil
}

func OpenForTest(path string) error {
	return openWithPath(path)
}

func Close() error {
	if db != nil {
		return db.Close()
	}
	return nil
}

func initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS jobs (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		command TEXT NOT NULL,
		schedule TEXT NOT NULL,
		stopped INTEGER DEFAULT 0,
		logging INTEGER DEFAULT 0,
		created_at INTEGER NOT NULL,
		saved INTEGER DEFAULT 1
	);

	CREATE TABLE IF NOT EXISTS backups (
		id TEXT PRIMARY KEY,
		filename TEXT NOT NULL,
		created_at INTEGER NOT NULL
	);
	`

	_, err := db.Exec(schema)
	return err
}

func GetDB() *sql.DB {
	return db
}
