package storage

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/Psylar87/gotab/internal/config"
	"github.com/google/uuid"
)

func safeRemove(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func safeCloseRows(rows *sql.Rows) {
	if err := rows.Close(); err != nil {
		log.Printf("failed to close rows: %v", err)
	}
}

func safeCloseFile(f *os.File) {
	if err := f.Close(); err != nil {
		log.Printf("failed to close file: %v", err)
	}
}

type BackupRepository struct {
	db *sql.DB
}

type Backup struct {
	ID        string
	Filename  string
	CreatedAt time.Time
}

func NewBackupRepository() *BackupRepository {
	return &BackupRepository{db: GetDB()}
}

func (r *BackupRepository) Create() (*Backup, error) {
	backup := &Backup{
		ID:        uuid.New().String(),
		Filename:  fmt.Sprintf("backup_%d.db", time.Now().Unix()),
		CreatedAt: time.Now(),
	}

	if err := r.copyDatabase(backup.Filename); err != nil {
		return nil, err
	}

	query := `INSERT INTO backups (id, filename, created_at) VALUES (?, ?, ?)`
	_, err := r.db.Exec(query, backup.ID, backup.Filename, backup.CreatedAt.Unix())
	if err != nil {
		if rerr := safeRemove(filepath.Join(config.BackupPath, backup.Filename)); rerr != nil {
			return nil, fmt.Errorf("failed to insert: %w, cleanup failed: %v", err, rerr)
		}
		return nil, err
	}

	return backup, nil
}

func (r *BackupRepository) GetAll() ([]*Backup, error) {
	query := `SELECT id, filename, created_at FROM backups ORDER BY created_at DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer safeCloseRows(rows)

	var backups []*Backup
	for rows.Next() {
		var b Backup
		if err := rows.Scan(&b.ID, &b.Filename, &b.CreatedAt); err != nil {
			return nil, err
		}
		backups = append(backups, &b)
	}

	return backups, nil
}

func (r *BackupRepository) GetByID(id string) (*Backup, error) {
	query := `SELECT id, filename, created_at FROM backups WHERE id = ?`

	var b Backup
	err := r.db.QueryRow(query, id).Scan(&b.ID, &b.Filename, &b.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &b, nil
}

func (r *BackupRepository) Restore(filename string) error {
	src := filepath.Join(config.BackupPath, filename)
	dst := config.DBPathname()

	backupFile := dst + ".backup"
	if err := copyFile(dst, backupFile); err != nil {
		return fmt.Errorf("failed to create backup before restore: %w", err)
	}

	if err := copyFile(src, dst); err != nil {
		if rerr := copyFile(backupFile, dst); rerr != nil {
			return fmt.Errorf("failed to restore: %w, failed to recover: %v", err, rerr)
		}
		if rerr := safeRemove(backupFile); rerr != nil {
			return fmt.Errorf("failed to restore: %w, cleanup failed: %v", err, rerr)
		}
		return fmt.Errorf("failed to restore: %w", err)
	}

	if err := safeRemove(backupFile); err != nil {
		return fmt.Errorf("failed to cleanup backup file: %w", err)
	}
	return nil
}

func (r *BackupRepository) Delete(id string) error {
	backup, err := r.GetByID(id)
	if err != nil {
		return err
	}
	if backup == nil {
		return nil
	}

	if err := safeRemove(filepath.Join(config.BackupPath, backup.Filename)); err != nil {
		return err
	}

	query := `DELETE FROM backups WHERE id = ?`
	_, err = r.db.Exec(query, id)
	return err
}

func (r *BackupRepository) copyDatabase(filename string) error {
	src := config.DBPathname()
	dst := filepath.Join(config.BackupPath, filename)
	return copyFile(src, dst)
}

func copyFile(src, dst string) error {
	from, err := os.Open(src)
	if err != nil {
		return err
	}
	defer safeCloseFile(from)

	to, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer safeCloseFile(to)

	_, err = io.Copy(to, from)
	return err
}
