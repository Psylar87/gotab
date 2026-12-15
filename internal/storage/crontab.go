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
	name := time.Now().UTC().Format("20060102T150405Z") + "-" + uuid.NewString() + ".crontab"
	return os.WriteFile(filepath.Join(config.BackupPath, name), []byte(text), 0600)
}
