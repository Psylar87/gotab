package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) *JobRepository {
	tmpDir := t.TempDir()
	testDir := filepath.Join(tmpDir, "gotab_test_"+t.Name())
	require.NoError(t, os.MkdirAll(testDir, 0755))
	dbPath := filepath.Join(testDir, "gotab.db")
	require.NoError(t, OpenForTest(dbPath))
	return NewJobRepository()
}

func TestJobRepository_Create(t *testing.T) {
	repo := setupTestDB(t)
	defer func() { require.NoError(t, Close()) }()

	job := &cron.CronJob{
		ID:        uuid.New().String(),
		Name:      "test-job",
		Command:   "/bin/echo hello",
		Schedule:  "* * * * *",
		CreatedAt: time.Now(),
	}

	err := repo.Create(job)
	require.NoError(t, err)

	got, err := repo.GetByID(job.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Equal(t, job.Name, got.Name)
	require.Equal(t, job.Command, got.Command)
}

func TestJobRepository_Update(t *testing.T) {
	repo := setupTestDB(t)
	defer func() { require.NoError(t, Close()) }()

	job := &cron.CronJob{
		ID:        uuid.New().String(),
		Name:      "test-job",
		Command:   "/bin/echo hello",
		Schedule:  "* * * * *",
		CreatedAt: time.Now(),
	}

	require.NoError(t, repo.Create(job))

	job.Name = "updated-job"
	job.Command = "/bin/echo updated"
	err := repo.Update(job)
	require.NoError(t, err)

	got, err := repo.GetByID(job.ID)
	require.NoError(t, err)
	require.Equal(t, "updated-job", got.Name)
}

func TestJobRepository_Delete(t *testing.T) {
	repo := setupTestDB(t)
	defer func() { require.NoError(t, Close()) }()

	job := &cron.CronJob{
		ID:        uuid.New().String(),
		Name:      "test-job",
		Command:   "/bin/echo hello",
		Schedule:  "* * * * *",
		CreatedAt: time.Now(),
	}

	require.NoError(t, repo.Create(job))

	err := repo.Delete(job.ID)
	require.NoError(t, err)

	got, err := repo.GetByID(job.ID)
	require.NoError(t, err)
	require.Nil(t, got)
}

func TestJobRepository_GetAll(t *testing.T) {
	repo := setupTestDB(t)
	defer func() { require.NoError(t, Close()) }()

	for i := 0; i < 3; i++ {
		job := &cron.CronJob{
			ID:        uuid.New().String(),
			Name:      "test-job",
			Command:   "/bin/echo hello",
			Schedule:  "* * * * *",
			CreatedAt: time.Now(),
		}
		require.NoError(t, repo.Create(job))
	}

	jobs, err := repo.GetAll()
	require.NoError(t, err)
	require.Len(t, jobs, 3)
}

func TestJobRepository_SetStopped(t *testing.T) {
	repo := setupTestDB(t)
	defer func() { require.NoError(t, Close()) }()

	job := &cron.CronJob{
		ID:        uuid.New().String(),
		Name:      "test-job",
		Command:   "/bin/echo hello",
		Schedule:  "* * * * *",
		Stopped:   false,
		CreatedAt: time.Now(),
	}

	require.NoError(t, repo.Create(job))

	err := repo.SetStopped(job.ID, true)
	require.NoError(t, err)

	got, err := repo.GetByID(job.ID)
	require.NoError(t, err)
	require.True(t, got.Stopped)
}

func TestJobRepository_JobExists(t *testing.T) {
	repo := setupTestDB(t)
	defer func() { require.NoError(t, Close()) }()

	job := &cron.CronJob{
		ID:        uuid.New().String(),
		Name:      "test-job",
		Command:   "/bin/echo hello",
		Schedule:  "* * * * *",
		CreatedAt: time.Now(),
	}

	require.NoError(t, repo.Create(job))

	exists, err := repo.JobExists("test-job", "/bin/echo hello", "* * * * *")
	require.NoError(t, err)
	require.True(t, exists)

	exists, err = repo.JobExists("nonexistent", "/bin/nothing", "* * * * *")
	require.NoError(t, err)
	require.False(t, exists)
}
