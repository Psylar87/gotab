package config

import (
	"cmp"
	"os"
	"path/filepath"
)

var (
	DataPath   string
	BackupPath string
	LogPath    string
)

func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.TempDir()
	}

	DataPath = cmp.Or(os.Getenv("GOTAB_HOME"), os.Getenv("GOTAB_DB_PATH"), filepath.Join(home, ".gotab"))
	BackupPath = filepath.Join(DataPath, "backups")
	LogPath = filepath.Join(DataPath, "logs")
}

func EnsureDirs() error {
	dirs := []string{DataPath, BackupPath, LogPath}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
	}
	return nil
}
