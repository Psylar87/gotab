package storage

import (
	"os"
	"path/filepath"
	"time"

	"github.com/Psylar87/gotab/internal/config"
	"github.com/google/uuid"
)

// BackupCrontab saves the installed crontab as a plain-text snapshot.
func BackupCrontab(text string) error {
	if err := config.CheckDir(config.BackupPath); err != nil {
		return err
	}
	name := time.Now().UTC().Format("20060102T150405Z") + "-" + uuid.NewString() + ".crontab"
	f, err := os.OpenFile(filepath.Join(config.BackupPath, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(text)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}
