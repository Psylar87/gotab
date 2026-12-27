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
	require.Contains(t, m.View(), "@daily")
	require.Contains(t, m.View(), "echo original")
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
	view = strings.Join(strings.Fields(view), " ")
	for _, text := range []string{"3 job changes", "Modified · report", "Status Active → Paused", "Old schedule @daily", "Schedule @monthly", "Old command echo old", "Command echo new", "Paused · cleanup", "Added · extra"} {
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

func TestReviewResumedJobAndFooter(t *testing.T) {
	const text = "# gotab: 550e8400-e29b-41d4-a716-446655440001 Weekly digest\n# gotab-paused: @weekly echo digest\n"
	editor, err := cron.Open(&testTable{text: text}, func(string) error { return nil })
	require.NoError(t, err)
	require.NoError(t, editor.Toggle(editor.Jobs()[0].ID))
	m := sizedModel(editor)
	handleKeyPress(m, "u")
	for _, theme := range builtinThemes() {
		m.styles = newStyles(colorRenderer(), theme.palette)
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		body := m.renderReview(72, 20)
		require.Contains(t, body, m.styles.success.Render("● Resumed"))
		plain := ansi.Strip(body)
		require.Contains(t, plain, "Paused → Active")
		require.Contains(t, plain, "1 job change")
		require.NotContains(t, plain, "Scroll")
		require.True(t, strings.HasSuffix(plain, "s Save"+strings.Repeat(" ", 58)+"Esc Back"))
	}
	m.Update(checkResult{err: cron.ErrExternalChange})
	require.NotContains(t, ansi.Strip(m.View()), "s Save")
}

func TestReviewNarrowLayouts(t *testing.T) {
	editor, err := cron.Open(&testTable{}, func(string) error { return nil })
	require.NoError(t, err)
	command := "echo " + strings.Repeat("界 ", 70) + "done"
	require.NoError(t, editor.Put("", "Backup", command, "@daily"))
	m := sizedModel(editor)
	handleKeyPress(m, "u")
	for width := 30; width <= 78; width++ {
		m.Update(tea.WindowSizeMsg{Width: width, Height: 12})
		_, body, visible := m.panel()
		require.True(t, visible)
		require.LessOrEqual(t, lipgloss.Width(body), width-6)
		require.Contains(t, ansi.Strip(body), "↑↓")
		handleKeyPress(m, "end")
		// The final word can itself wrap. Reconstruct the value across
		// continuation lines and check that no characters were dropped.
		require.Equal(t, len(m.reviewRows), m.reviewOffset+5)
		var value strings.Builder
		column := -1
		for _, row := range m.reviewRows {
			row = ansi.Strip(row)
			if column < 0 {
				column = strings.Index(row, "echo ")
			}
			if column >= 0 {
				value.WriteString(row[column:])
			}
		}
		require.Equal(t, command, value.String())
		handleKeyPress(m, "home")
		require.Zero(t, m.reviewOffset)
	}
}
