package tui

import (
	"errors"
	"strings"
	"testing"

	"github.com/Psylar87/gotab/internal/cron"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func TestReviewDeletedJobAndConfirmSave(t *testing.T) {
	const original = "# retained\n@daily echo original\n"
	table := &testTable{text: original}
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	m := sizedModel(editor)
	handleKeyPress(m, "d")
	handleKeyPress(m, "enter")
	require.Contains(t, m.View(), "Unsaved changes: 1 · u Review")
	handleKeyPress(m, "u")
	require.Contains(t, m.View(), "Deleted")
	require.Contains(t, m.View(), "@daily · echo original")
	handleKeyPress(m, "s")
	require.Equal(t, ViewConfirm, m.CurrentView)
	require.Contains(t, m.View(), "Save 1 change")
	require.Equal(t, original, table.text)
	handleKeyPress(m, "esc")
	table.err = errors.New("denied")
	for _, key := range []string{"u", "s", "enter", "u"} {
		handleKeyPress(m, key)
	}
	require.Contains(t, m.View(), "Deleted")
	table.err = nil
	handleKeyPress(m, "s")
	handleKeyPress(m, "enter")
	require.Equal(t, "# retained\n", table.text)
	handleKeyPress(m, "u")
	require.Contains(t, m.View(), "No pending changes")
	handleKeyPress(m, "s")
	require.Equal(t, ViewChanges, m.CurrentView)
}

func TestReviewMixedChangesAndConflict(t *testing.T) {
	table := &testTable{text: "@daily echo old\n@weekly cleanup\n"}
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	jobs := editor.Jobs()
	require.NoError(t, editor.Put(jobs[0].ID, "report", "echo new", "@monthly"))
	require.NoError(t, editor.Toggle(jobs[0].ID))
	require.NoError(t, editor.Toggle(jobs[1].ID))
	require.NoError(t, editor.Put("", "extra", "true", "@daily"))
	m := sizedModel(editor)
	view := ansi.Strip(m.View())
	for _, text := range []string{"Unsaved changes: 3", "▸ ~ report", "○ cleanup", "+ extra"} {
		require.Contains(t, view, text)
	}
	handleKeyPress(m, "u")
	view = ansi.Strip(m.View())
	for _, text := range []string{"Modified", "Before", "Active · @daily · echo old", "After", "Paused · @monthly · echo new", "Paused · cleanup", "Added · extra"} {
		require.Contains(t, view, text)
	}
	table.text = "# external\n"
	m.Update(checkResult{err: cron.ErrExternalChange})
	require.Contains(t, m.View(), "External changes")
	handleKeyPress(m, "s")
	require.Equal(t, ViewConflict, m.CurrentView)
	require.Equal(t, "# external\n", table.text)
	handleKeyPress(m, "esc")
	require.Contains(t, m.View(), "Unsaved changes: 3")
}

func TestReviewScrollAndResize(t *testing.T) {
	editor, err := cron.Open(&testTable{}, func(string) error { return nil })
	require.NoError(t, err)
	require.NoError(t, editor.Put("", "first", "echo "+strings.Repeat("界", 200), "@daily"))
	require.NoError(t, editor.Put("", "last", "echo final", "@weekly"))
	m := NewModel(editor)
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 12})
	handleKeyPress(m, "u")
	require.NotContains(t, m.View(), "Added · last")
	handleKeyPress(m, "end")
	require.Contains(t, m.View(), "Added · last")
	require.Equal(t, 40, lipgloss.Width(m.View()))
	require.Equal(t, 12, lipgloss.Height(m.View()))
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 30})
	require.Contains(t, m.View(), "first")
	require.Contains(t, m.View(), "echo final")
	handleKeyPress(m, "esc")
	require.Equal(t, ViewList, m.CurrentView)
}
