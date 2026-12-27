package tui

import (
	"errors"
	"strings"
	"time"

	"github.com/Psylar87/gotab/internal/cron"
	tea "github.com/charmbracelet/bubbletea"
)

type externalState struct {
	generation uint64
	changed    bool
	readErr    error
}

type checkTick struct{}
type checkResult struct {
	system     *time.Location
	generation uint64
	err        error
}

func (m *Model) checkExternal() tea.Cmd {
	// Capture the editor's value-receiver method on the UI thread.
	check := m.editor.CheckExternal
	generation := m.external.generation
	return func() tea.Msg {
		return checkResult{generation: generation, err: check(), system: cron.SystemLocation()}
	}
}

func (m *Model) recordCheck(err error) {
	switch {
	case errors.Is(err, cron.ErrExternalChange):
		if !m.external.changed && m.CurrentView == ViewList {
			m.CurrentView = ViewConflict
		}
		m.external.changed = true
		m.external.readErr = nil
	case err != nil:
		// A read failure does not prove that a previous conflict went away.
		m.external.readErr = err
	default:
		m.external.changed = false
		m.external.readErr = nil
		if m.CurrentView == ViewConflict {
			m.CurrentView = ViewList
		}
	}
}

// Results from a read started before a save or reload are no longer current,
// including when a foreground save discovered a newer conflict.
func (m *Model) syncAction(action func() error) func() error {
	return func() error {
		m.external.generation++
		err := action()
		if err == nil || errors.Is(err, cron.ErrExternalChange) {
			m.recordCheck(err)
		}
		return err
	}
}

func (m *Model) renderConflict() string {
	w, _ := m.contentAreaSize()
	message := "The system crontab changed outside gotab."
	if m.editor.Dirty() {
		message += " Reloading will discard your unsaved changes."
	}
	lines := []string{m.styles.text.Width(w).Render(message), ""}
	for _, line := range wrapSegments([]string{"i Reload", "Esc Keep editing"}, "   ", w) {
		lines = append(lines, m.styles.secondary.Render(line))
	}
	return strings.Join(lines, "\n")
}
