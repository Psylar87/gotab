package config

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

var (
	DataPath   string
	BackupPath string
	LogPath    string
)

func EnsureDirs() error {
	DataPath = os.Getenv("GOTAB_HOME")
	if DataPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("set GOTAB_HOME to a private directory: %w", err)
		}
		DataPath = filepath.Join(home, ".gotab")
	}
	DataPath = filepath.Clean(DataPath)
	BackupPath = filepath.Join(DataPath, "backups")
	LogPath = filepath.Join(DataPath, "logs")
	dirs := []string{DataPath, BackupPath, LogPath}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		if err := CheckDir(dir); err != nil {
			return err
		}
	}
	return nil
}

// CheckDir rejects unsafe existing paths without changing the user's permissions.
func CheckDir(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !info.IsDir() || !ok || int(stat.Uid) != os.Geteuid() || info.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("%q must be a private directory owned by you (0700, no symlink)", path)
	}
	return nil
}
