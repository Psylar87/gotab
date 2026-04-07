package tui

import (
	"fmt"
	"log"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/Psylar87/gotab/internal/logger"
	"github.com/Psylar87/gotab/internal/storage"
)

func handleListKeyDown(m *Model, key string) *Model {
	switch key {
	case "up", "k":
		if m.SelectedIndex > 0 {
			m.SelectedIndex--
		}
	case "down", "j":
		if m.SelectedIndex < len(m.Jobs)-1 {
			m.SelectedIndex++
		}
	case "n":
		beginNewForm(m)
	case "enter":
		if job := m.GetSelectedJob(); job != nil {
			beginEditForm(m, job)
		}
	case "d":
		m = prepareDeleteConfirm(m)
	case " ":
		m = toggleSelectedJob(m)
	case "r":
		runSelectedJob(m)
	case "i":
		prepareImportConfirm(m)
	case "s":
		prepareSaveConfirm(m)
	case "b":
		prepareBackupConfirm(m)
	case "l":
		openSelectedJobLogs(m)
	case "q", "ctrl+c":
		prepareQuitConfirm(m)
	}

	return m
}

func beginNewForm(m *Model) {
	m.CurrentView = ViewAdd
	m.JobToEdit = nil
	m.FormName = ""
	m.FormCommand = ""
	m.FormSchedule = ""
	m.FormField = 0
	m.FormError = ""
	m.FormValid = false
}

func beginEditForm(m *Model, job *cron.CronJob) {
	m.CurrentView = ViewEdit
	m.JobToEdit = job
	m.FormName = job.Name
	m.FormCommand = job.Command
	m.FormSchedule = job.Schedule
	m.FormField = 0
	m.FormError = ""
	m.FormValid = true
}

func prepareDeleteConfirm(m *Model) *Model {
	job := m.GetSelectedJob()
	if job == nil {
		return m
	}

	m.CurrentView = ViewConfirm
	m.ConfirmMessage = fmt.Sprintf("Delete job '%s'?", job.Name)
	m.ConfirmAction = func() error {
		repo := storage.NewJobRepository()
		return repo.Delete(job.ID)
	}

	return m
}

func toggleSelectedJob(m *Model) *Model {
	job := m.GetSelectedJob()
	if job == nil {
		return m
	}

	repo := storage.NewJobRepository()
	newStopped := !job.Stopped
	if err := repo.SetStopped(job.ID, newStopped); err != nil {
		m.ErrMsg = err.Error()
		return m
	}

	m.ReloadJobs()
	action := "resumed"
	if newStopped {
		action = "paused"
	}
	m.InfoMsg = fmt.Sprintf("Job %s %s", job.Name, action)

	return m
}

func runSelectedJob(m *Model) {
	job := m.GetSelectedJob()
	if job == nil {
		return
	}

	go func() {
		jobLogger := logger.NewJobLogger(job.ID, job.Command)
		if _, err := jobLogger.Run(); err != nil {
			log.Printf("Failed to run job: %v", err)
		}
	}()
	m.InfoMsg = fmt.Sprintf("Running job: %s", job.Name)
}

func prepareImportConfirm(m *Model) {
	m.CurrentView = ViewConfirm
	m.ConfirmMessage = "Import from system crontab? This will add new jobs."
	m.ConfirmAction = func() error {
		jobs, err := cron.ImportFromCrontab()
		if err != nil {
			return err
		}

		repo := storage.NewJobRepository()
		for _, job := range jobs {
			exists, err := repo.JobExists(job.Name, job.Command, job.Schedule)
			if err != nil {
				log.Printf("Failed to check job existence: %v", err)
				continue
			}
			if !exists {
				if err := repo.Create(job); err != nil {
					log.Printf("Failed to create job: %v", err)
				}
			}
		}

		return nil
	}
}

func prepareSaveConfirm(m *Model) {
	m.CurrentView = ViewConfirm
	m.ConfirmMessage = "Save to system crontab?"
	m.ConfirmAction = func() error {
		jobs, err := storage.NewJobRepository().GetAll()
		if err != nil {
			return err
		}
		return cron.SaveToCrontab(jobs)
	}
}

func prepareBackupConfirm(m *Model) {
	m.CurrentView = ViewConfirm
	m.ConfirmMessage = "Create a backup?"
	m.ConfirmAction = func() error {
		_, err := storage.NewBackupRepository().Create()
		return err
	}
}

func openSelectedJobLogs(m *Model) {
	job := m.GetSelectedJob()
	if job == nil {
		return
	}

	m.CurrentView = ViewLogs
	m.LogJobID = job.ID
	content, err := logger.ReadLog(job.ID)
	if err != nil {
		m.LogsContent = ""
		log.Printf("Failed to read logs: %v", err)
		return
	}

	m.LogsContent = content
}

func prepareQuitConfirm(m *Model) {
	m.CurrentView = ViewConfirm
	m.ConfirmMessage = "Quit gotab?"
	m.ConfirmAction = func() error {
		m.ShouldQuit = true
		return nil
	}
}
