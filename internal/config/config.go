package config

import (
	"os"
	"path/filepath"
)

var (
	DBPath     string
	BackupPath string
	LogPath    string
)

func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.TempDir()
	}

	defaultDBPath := filepath.Join(home, ".gotab")

	DBPath = os.Getenv("GOTAB_DB_PATH")
	if DBPath == "" {
		DBPath = defaultDBPath
	}

	BackupPath = filepath.Join(DBPath, "backups")
	LogPath = filepath.Join(DBPath, "logs")
}

func EnsureDirs() error {
	dirs := []string{DBPath, BackupPath, LogPath}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}

func DBPathname() string {
	return filepath.Join(DBPath, "gotab.db")
}
