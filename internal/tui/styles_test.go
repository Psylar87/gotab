package tui

import (
	"io"
	"strings"
	"testing"

	"github.com/Psylar87/gotab/internal/cron"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/require"
)

func TestDefaultStyles(t *testing.T) {
	editor, err := cron.Open(&testTable{}, func(string) error { return nil })
	require.NoError(t, err)
	s := NewModel(editor).styles
	for _, tc := range []struct {
		style lipgloss.Style
		color lipgloss.Color
		bold  bool
	}{
		{s.text, "#cdd6f4", false},
		{s.secondary, "#bac2de", false},
		{s.border, "#7f849c", false},
		{s.success, "#a6e3a1", false},
		{s.failure, "#f38ba8", false},
		{s.info, "#74c7ec", false},
		{s.warning, "#f9e2af", false},
		{s.key, "#cba6f7", true},
		{s.selection, "#74c7ec", false},
		{s.pending, "#fab387", false},
		{s.name, "#b4befe", true},
	} {
		require.Equal(t, tc.color, tc.style.GetForeground())
		require.Equal(t, lipgloss.Color("#1e1e2e"), tc.style.GetBackground())
		require.Equal(t, tc.bold, tc.style.GetBold())
	}
}

// Use a private renderer so tests exercise real escape sequences even in CI.
func colorRenderer() *lipgloss.Renderer {
	r := lipgloss.NewRenderer(io.Discard)
	r.SetColorProfile(termenv.TrueColor)
	return r
}

func TestThemeSwitchPreservesViews(t *testing.T) {
	const original = "@reboot /bin/echo example\n"
	editor, err := cron.Open(&testTable{text: original}, func(string) error { return nil })
	require.NoError(t, err)
	m := sizedModel(editor)
	m.styles = newStyles(colorRenderer(), mocha())
	m.Update(tea.WindowSizeMsg{Width: 130, Height: 36})
	other := sizedModel(editor)
	other.styles = m.styles
	unchanged := other.View()

	check := func(label string) {
		t.Helper()
		before := m.View()
		require.Contains(t, ansi.Strip(before), label)
		require.Contains(t, before, "48;2;30;30;46")
		m.applyTheme(theme{})
		plain := m.View()
		require.Equal(t, ansi.Strip(before), ansi.Strip(plain))
		require.NotContains(t, plain, "48;2;")
		require.NotContains(t, plain, "38;2;")
		m.applyTheme(mocha())
		require.Equal(t, before, m.View())
	}

	check("Cron Jobs")
	m.applyTheme(theme{selection: "6"})
	require.Contains(t, m.View(), "\x1b[36m▸")
	require.NotContains(t, m.View(), "48;")
	require.Equal(t, unchanged, other.View())
	m.applyTheme(mocha())
	handleKeyPress(m, "?")
	check("Keyboard Shortcuts")
	m.openEnvironment()
	check("Job Environment")
	prepareDeleteConfirm(m)
	check("Confirm Action")
	m.CurrentView = ViewConflict
	check("External Changes")
	m.beginForm(nil)
	m.form.inputs[name].SetValue("Unsaved")
	check("Create Job")
	m.beginForm(m.Jobs[0])
	m.form.focus(command)
	m.form.inputs[command].SetCursor(3)
	check("Edit Job")
	require.Equal(t, 3, m.form.inputs[command].Position())
	require.True(t, m.form.inputs[command].Focused())
	require.False(t, editor.Dirty())
	m.CurrentView = ViewList
	toggleSelectedJob(m)
	handleKeyPress(m, "u")
	check("Pending Changes")
	require.True(t, editor.Dirty())
	m.Update(tea.WindowSizeMsg{Width: 28, Height: 8})
	check("Enlarge terminal")
}

func TestThemeSwitchPreservesLogScroll(t *testing.T) {
	m := logModel()
	m.styles = newStyles(colorRenderer(), mocha())
	m.logs.data.Stdout = strings.Repeat("example\n", 80)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.logs.scroll("pgdown")
	offset := m.logs.offset
	require.Positive(t, offset)
	before := m.View()
	m.applyTheme(theme{success: "#123456"})
	require.Contains(t, m.View(), "38;2;18;52;86")
	require.NotContains(t, m.View(), "48;2;")
	require.NotContains(t, strings.Join(m.logs.rows, ""), "48;2;")
	require.Equal(t, offset, m.logs.offset)
	require.Equal(t, ansi.Strip(before), ansi.Strip(m.View()))
	m.applyTheme(mocha())
	require.Equal(t, before, m.View())
}
