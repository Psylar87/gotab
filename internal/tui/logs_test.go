package tui

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Psylar87/gotab/internal/config"
	"github.com/Psylar87/gotab/internal/cron"
	"github.com/Psylar87/gotab/internal/logger"
	"github.com/Psylar87/gotab/internal/pathlist"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func logModel() *Model {
	m := &Model{CurrentView: ViewLogs, styles: newStyles(lipgloss.DefaultRenderer(), mocha())}
	m.logs.name = "Test Job"
	m.logs.data = logger.Log{Available: true, Run: &logger.Execution{
		Started:  time.Date(2026, 12, 20, 15, 53, 36, 0, time.Local),
		Duration: 14479750 * time.Nanosecond, Success: true,
	}}
	return m
}

func TestLogPresentation(t *testing.T) {
	m := logModel()
	view := func() string {
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		return ansi.Strip(m.View())
	}
	m.logs.data.Stdout = "Hello from gotab!\n"
	text := view()
	for _, want := range []string{"Test Job", "✓ Success", "Dec 20, 2026 at 3:53:36 PM", "14.48 ms", "Standard Output", "Hello from gotab!", "Esc Back"} {
		require.Contains(t, text, want)
	}
	for _, unwanted := range []string{"Standard Error", "<nil>", "===", "Scroll", "Exit code"} {
		require.NotContains(t, text, unwanted)
	}
	m.logs.data.Stdout = ""
	require.Contains(t, view(), "No output was produced.")
	m.logs.data.Stderr = "warning"
	require.Contains(t, view(), "✓ Success")
	require.Contains(t, view(), "Standard Error")
	m.logs.data.Run.Success = false
	m.logs.data.Run.Error = "exit status 7"
	require.Contains(t, view(), "✗ Failed")
	require.Contains(t, view(), "Exit code  7")
	m.logs.data.Run.Error = "signal: killed\x1b[2J"
	require.Contains(t, view(), "signal: killed�[2J")
	m.logs.data = logger.Log{}
	require.Contains(t, view(), "No logs available")
	require.NotContains(t, view(), "Success")
	m.logs.data = logger.Log{Available: true, Running: true}
	require.Contains(t, view(), "Running")
	require.Contains(t, view(), "Waiting for output")
	m.logs.data = logger.Log{Available: true, Stdout: "incomplete"}
	require.Contains(t, view(), "Unknown")
	require.Contains(t, view(), "incomplete")
	require.NotContains(t, view(), "Success")
}

func TestScrollLogs(t *testing.T) {
	m := logModel()
	m.logs.data.Stdout = "start\n" + strings.Repeat("長い行", 600) + "\nlast"
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	require.Contains(t, m.View(), "start")
	require.Contains(t, m.View(), "Scroll")
	press(m, tea.KeyDown)
	require.Equal(t, 1, m.logs.offset)
	press(m, tea.KeyUp)
	require.Zero(t, m.logs.offset)
	handleKeyPress(m, "j")
	require.Equal(t, 1, m.logs.offset)
	handleKeyPress(m, "k")
	require.Zero(t, m.logs.offset)
	press(m, tea.KeyPgDown)
	require.Equal(t, m.logs.page, m.logs.offset)
	press(m, tea.KeyPgUp)
	require.Zero(t, m.logs.offset)
	press(m, tea.KeyEnd)
	for _, size := range []tea.WindowSizeMsg{{Width: 30, Height: 10}, {Width: 62, Height: 16}, {Width: 110, Height: 28}} {
		m.Update(size)
		text := ansi.Strip(m.View())
		require.Contains(t, text, "last")
		require.Contains(t, text, "✓ Success")
		require.Contains(t, text, "Esc Back")
		require.Equal(t, size.Width, lipgloss.Width(text))
		require.Equal(t, size.Height, lipgloss.Height(text))
	}
	press(m, tea.KeyHome)
	require.Contains(t, m.View(), "start")
	m.Update(tea.WindowSizeMsg{Width: 20, Height: 8})
	require.Contains(t, m.View(), "Enlarge")
	press(m, tea.KeyEsc)
	require.Equal(t, ViewList, m.CurrentView)
}

func TestManualRunWithJobPathKeepsExistingLogIdentity(t *testing.T) {
	old := config.LogPath
	config.LogPath = t.TempDir()
	t.Cleanup(func() { config.LogPath = old })
	require.NoError(t, os.Chmod(config.LogPath, 0700))
	t.Setenv("PATH", "/bin:/usr/bin")
	table := &testTable{text: "PATH=/bin\n@daily echo \"$PATH\"\n"}
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	j := editor.Jobs()[0]
	m := sizedModel(editor)
	m.Update(runSelectedJob(m)())
	before, err := logger.ReadLog(j.ID)
	require.NoError(t, err)
	require.Equal(t, "/bin:/usr/bin\n", before.Stdout)
	custom, err := pathlist.Check([]string{"/usr/bin", "/bin"})
	require.NoError(t, err)
	require.NoError(t, editor.PutWithPath(j.ID, j.Name, j.Command, j.Schedule, custom))
	require.NoError(t, editor.Save())
	require.NoError(t, editor.Reload())
	require.Equal(t, j.ID, editor.Jobs()[0].ID)
	unchanged, err := logger.ReadLog(j.ID)
	require.NoError(t, err)
	require.Equal(t, before, unchanged)
	m = sizedModel(editor)
	m.Update(runSelectedJob(m)())
	after, err := logger.ReadLog(j.ID)
	require.NoError(t, err)
	require.Equal(t, "/usr/bin:/bin\n", after.Stdout)
	require.NotNil(t, after.Run)
	require.True(t, after.Run.Success)
}

func TestManualRunUpdatesOpenLog(t *testing.T) {
	old := config.LogPath
	config.LogPath = t.TempDir()
	t.Cleanup(func() { config.LogPath = old })
	require.NoError(t, os.Chmod(config.LogPath, 0700))
	const original = "@daily echo hello\n"
	table := &testTable{text: original}
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	m := sizedModel(editor)
	run := runSelectedJob(m)
	handleKeyPress(m, "l")
	require.Contains(t, m.View(), "No logs available")
	m.Update(run())
	require.Equal(t, ViewLogs, m.CurrentView)
	require.Contains(t, m.View(), "✓ Success")
	require.Contains(t, m.View(), "hello")
	require.False(t, editor.Dirty())
	require.Equal(t, original, table.text)
}
