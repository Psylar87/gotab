package tui

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/Psylar87/gotab/internal/storage"
)

var (
	errFormNameRequired     = errors.New("name is required")
	errFormCommandRequired  = errors.New("command is required")
	errFormScheduleRequired = errors.New("schedule is required")
)

func handleFormKeyDown(m *Model, key string) *Model {
	switch key {
	case "esc", "escape":
		m.CurrentView = ViewList
	case "tab", "down":
		m.FormField = (m.FormField + 1) % 3
	case "shift+tab", "up":
		m.FormField = (m.FormField + 2) % 3
	case "backspace", "ctrl+h", "delete":
		field := activeFormField(m)
		if field != nil && *field != "" {
			_, size := utf8.DecodeLastRuneInString(*field)
			if size > 0 {
				*field = (*field)[:len(*field)-size]
			}
		}
	case "enter":
		m = handleFormSubmit(m)
	default:
		if key == " " || utf8.RuneCountInString(key) == 1 {
			field := activeFormField(m)
			if field != nil {
				*field += key
				m.FormError = ""
			}
		}
	}

	return m
}

func activeFormField(m *Model) *string {
	switch m.FormField {
	case 0:
		return &m.FormName
	case 1:
		return &m.FormCommand
	case 2:
		return &m.FormSchedule
	default:
		return nil
	}
}

func handleFormSubmit(m *Model) *Model {
	if err := validateForm(m); err != nil {
		m.FormError = err.Error()
		m.FormValid = false
		return m
	}

	m.FormError = ""
	m.FormValid = true

	repo := storage.NewJobRepository()

	if m.CurrentView == ViewAdd {
		job := cron.NewJob(m.FormName, m.FormCommand, m.FormSchedule)
		if err := repo.Create(job); err != nil {
			m.ErrMsg = err.Error()
			return m
		}
		m.InfoMsg = "Job created"
	} else if m.CurrentView == ViewEdit && m.JobToEdit != nil {
		m.JobToEdit.Name = m.FormName
		m.JobToEdit.Command = m.FormCommand
		m.JobToEdit.Schedule = m.FormSchedule
		if err := repo.Update(m.JobToEdit); err != nil {
			m.ErrMsg = err.Error()
			return m
		}
		m.InfoMsg = "Job updated"
	}

	m.ReloadJobs()
	m.CurrentView = ViewList
	return m
}

func validateForm(m *Model) error {
	if strings.TrimSpace(m.FormName) == "" {
		return errFormNameRequired
	}
	if strings.TrimSpace(m.FormCommand) == "" {
		return errFormCommandRequired
	}
	if strings.TrimSpace(m.FormSchedule) == "" {
		return errFormScheduleRequired
	}
	if err := cron.ValidateSchedule(m.FormSchedule); err != nil {
		return err
	}

	return nil
}
