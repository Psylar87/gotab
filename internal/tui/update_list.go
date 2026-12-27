package tui

import (
	"fmt"

	"github.com/Psylar87/gotab/internal/logger"
	tea "github.com/charmbracelet/bubbletea"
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
		m.beginForm(nil)
	case "?":
		m.helpOffset = 0
		m.CurrentView = ViewHelp
	case "t":
		m.openThemes()
	case "enter":
		if job := m.GetSelectedJob(); job != nil {
			m.beginForm(job)
		}
	case "d":
		m = prepareDeleteConfirm(m)
	case " ":
		m = toggleSelectedJob(m)
	case "i":
		prepareReloadConfirm(m)
	case "s":
		prepareSaveConfirm(m)
	case "b":
		prepareBackupConfirm(m)
	case "l":
		openSelectedJobLogs(m)
	case "e":
		m.openEnvironment()
	case "u":
		m.reviewOffset = 0
		m.CurrentView = ViewChanges
		m.layoutReview()
	case "q", "ctrl+c":
		prepareQuitConfirm(m)
	}

	return m
}

func prepareDeleteConfirm(m *Model) *Model {
	job := m.GetSelectedJob()
	if job == nil {
		return m
	}

	m.CurrentView = ViewConfirm
	m.ConfirmMessage = fmt.Sprintf("Delete job '%s'?", job.Name)
	m.ConfirmAction = func() error {
		return m.editor.Delete(job.ID)
	}

	return m
}

func toggleSelectedJob(m *Model) *Model {
	job := m.GetSelectedJob()
	if job == nil {
		return m
	}

	newStopped := !job.Stopped
	if err := m.editor.Toggle(job.ID); err != nil {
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

type runResult struct {
	id   string
	name string
	err  error
}

func runSelectedJob(m *Model) tea.Cmd {
	job := m.GetSelectedJob()
	if job == nil {
		return nil
	}
	id, name, command := job.ID, job.Name, job.NativeCommand()
	m.InfoMsg = fmt.Sprintf("Running job: %s", name)
	return func() tea.Msg {
		_, err := logger.NewJobLogger(id, command).Run()
		return runResult{id: id, name: name, err: err}
	}
}

func prepareReloadConfirm(m *Model) {
	m.CurrentView = ViewConfirm
	m.ConfirmMessage = "Reload system crontab?"
	if m.editor.Dirty() {
		m.ConfirmMessage = "Discard unsaved changes and reload crontab?"
	}
	m.ConfirmAction = m.syncAction(m.editor.Reload)
}

func prepareSaveConfirm(m *Model) {
	if m.external.changed {
		m.CurrentView = ViewConflict
		return
	}
	m.CurrentView = ViewConfirm
	m.ConfirmMessage = "Save to system crontab?"
	if m.pendingCount() > 0 {
		m.ConfirmMessage = "Save " + changeCount(m.pendingCount()) + " to system crontab?"
		if len(m.pathChanges) > 0 {
			m.ConfirmMessage = "Save " + changeCount(m.pendingCount()) + ", including PATH, to system crontab?"
		}
	}
	m.ConfirmAction = m.syncAction(m.editor.Save)
}

func prepareBackupConfirm(m *Model) {
	m.CurrentView = ViewConfirm
	m.ConfirmMessage = "Back up the installed crontab?"
	m.ConfirmAction = m.editor.Backup
}

func openSelectedJobLogs(m *Model) {
	job := m.GetSelectedJob()
	if job == nil {
		return
	}

	content, err := logger.ReadLog(job.ID)
	if err != nil {
		m.ErrMsg = err.Error()
		return
	}
	m.CurrentView = ViewLogs
	m.logs = logPanel{id: job.ID, name: job.Name, data: content}
	m.layoutLogs()
	m.logs.scroll("end")
}

func prepareQuitConfirm(m *Model) {
	m.CurrentView = ViewConfirm
	m.ConfirmMessage = "Quit gotab?"
	if m.editor.Dirty() {
		m.ConfirmMessage = "Discard unsaved changes and quit?"
	}
	m.ConfirmAction = func() error {
		m.ShouldQuit = true
		return nil
	}
}
