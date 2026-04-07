package storage

import (
	"database/sql"
	"time"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/google/uuid"
)

type JobRepository struct {
	db *sql.DB
}

type rowScanner interface {
	Scan(dest ...any) error
}

func NewJobRepository() *JobRepository {
	return &JobRepository{db: GetDB()}
}

func (r *JobRepository) Create(job *cron.CronJob) error {
	if job.ID == "" {
		job.ID = uuid.New().String()
	}

	query := `
		INSERT INTO jobs (id, name, command, schedule, stopped, logging, created_at, saved)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.Exec(query, job.ID, job.Name, job.Command, job.Schedule,
		boolToInt(job.Stopped), boolToInt(job.Logging), job.CreatedAt.Unix(), boolToInt(job.Saved))

	return err
}

func (r *JobRepository) Update(job *cron.CronJob) error {
	query := `
		UPDATE jobs
		SET name = ?, command = ?, schedule = ?, stopped = ?, logging = ?, saved = ?
		WHERE id = ?
	`

	_, err := r.db.Exec(query, job.Name, job.Command, job.Schedule,
		boolToInt(job.Stopped), boolToInt(job.Logging), boolToInt(job.Saved), job.ID)

	return err
}

func (r *JobRepository) Delete(id string) error {
	query := `DELETE FROM jobs WHERE id = ?`
	_, err := r.db.Exec(query, id)
	return err
}

func (r *JobRepository) GetByID(id string) (*cron.CronJob, error) {
	query := `SELECT id, name, command, schedule, stopped, logging, created_at, saved FROM jobs WHERE id = ?`
	job, err := scanJob(r.db.QueryRow(query, id))

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return job, nil
}

func (r *JobRepository) GetAll() ([]*cron.CronJob, error) {
	query := `SELECT id, name, command, schedule, stopped, logging, created_at, saved FROM jobs ORDER BY created_at DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer safeCloseRows(rows)

	var jobs []*cron.CronJob
	for rows.Next() {
		job, err := scanJob(rows)
		if err != nil {
			return nil, err
		}

		jobs = append(jobs, job)
	}

	return jobs, nil
}

func (r *JobRepository) SetStopped(id string, stopped bool) error {
	query := `UPDATE jobs SET stopped = ?, saved = 0 WHERE id = ?`
	_, err := r.db.Exec(query, boolToInt(stopped), id)
	return err
}

func (r *JobRepository) MarkAllSaved() error {
	query := `UPDATE jobs SET saved = 1`
	_, err := r.db.Exec(query)
	return err
}

func (r *JobRepository) Count() (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM jobs").Scan(&count)
	return count, err
}

func (r *JobRepository) JobExists(name, command, schedule string) (bool, error) {
	query := `SELECT COUNT(*) FROM jobs WHERE name = ? AND command = ? AND schedule = ?`
	var count int
	err := r.db.QueryRow(query, name, command, schedule).Scan(&count)
	return count > 0, err
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func intToBool(i int) bool {
	return i == 1
}

func scanJob(scanner rowScanner) (*cron.CronJob, error) {
	var job cron.CronJob
	var stopped, logging, saved int
	var createdAt int64

	err := scanner.Scan(&job.ID, &job.Name, &job.Command, &job.Schedule,
		&stopped, &logging, &createdAt, &saved)
	if err != nil {
		return nil, err
	}

	job.CreatedAt = time.Unix(createdAt, 0)
	job.Stopped = intToBool(stopped)
	job.Logging = intToBool(logging)
	job.Saved = intToBool(saved)

	return &job, nil
}
