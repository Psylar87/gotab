package tui

import (
	"strings"
	"testing"

	"github.com/Psylar87/gotab/internal/cron"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func TestCompactDashboard(t *testing.T) {
	editor, err := cron.Open(&testTable{text: "@daily backup\n@hourly sync\n"}, func(string) error {
		t.Fatal("unexpected backup")
		return nil
	})
	require.NoError(t, err)
	m := NewModel(editor)
	m.Jobs[0].CustomPath = "/usr/bin:/bin:/opt/example/bin"
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 160, Height: 48}} {
		m.Update(size)
		w, _ := m.contentAreaSize()
		require.Equal(t, min(88, size.Width-6), w)
		body := ansi.Strip(m.renderList())
		require.Contains(t, body, "Custom · 3 directories  e Inspect")
		_, footer, ok := strings.Cut(body, "Status")
		require.True(t, ok)
		require.Contains(t, footer, strings.Repeat("─", w)+"\n\n↑↓ Move")
		require.Contains(t, footer, "q Quit")
		require.LessOrEqual(t, lipgloss.Width(body), w)
	}
}

func TestDashboardShortcutWidths(t *testing.T) {
	s := newStyles(colorRenderer(), mocha())
	for w := 24; w <= 116; w++ {
		for _, job := range []*cron.CronJob{nil, {}, {Stopped: true}} {
			row := s.dashboardShortcuts(w, job)
			require.Equal(t, w, lipgloss.Width(row))
			require.NotContains(t, row, "\n")
			plain := ansi.Strip(row)
			require.NotContains(t, plain, "Themes")
			for _, item := range []string{"n New", "? More", "q Quit"} {
				require.Contains(t, plain, item)
			}
			if job == nil {
				require.NotContains(t, plain, "Edit")
				require.NotContains(t, plain, "Run")
				require.NotContains(t, plain, "Logs")
			} else if w >= 74 {
				require.Contains(t, plain, "↑↓ Move")
				require.Contains(t, plain, "Enter Edit")
				require.Contains(t, strings.Join(strings.Fields(plain), " "), "r Run l Logs s Save")
			}
		}
	}
}

func TestShortcutReference(t *testing.T) {
	table := &testTable{text: "@reboot echo sample\n"}
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	m := sizedModel(editor)
	key := func(k string) {
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
		require.Nil(t, cmd)
	}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	key("?")
	for _, entry := range builtinThemes() {
		m.styles = newStyles(colorRenderer(), entry.palette)
		view := ansi.Strip(m.View())
		for _, label := range []string{"Navigation", "Job Management", "Crontab", "Appearance",
			"Delete job", "View logs", "Job environment", "Review changes", "Reload crontab",
			"Create backup", "Change theme", "Esc or ? Back", "PATH Manager"} {
			require.Contains(t, view, label)
		}
		require.NotContains(t, view, "▸")
		require.NotContains(t, view, "Scroll")
	}
	for _, k := range strings.Split("nrdelusibtq", "") {
		key(k)
		require.Equal(t, ViewHelp, m.CurrentView)
	}
	press(m, tea.KeyEnter, tea.KeySpace)
	require.False(t, editor.Dirty())
	require.Equal(t, ViewHelp, m.CurrentView)
	m.Update(tea.WindowSizeMsg{Width: 30, Height: 10})
	require.Contains(t, m.View(), "Scroll")
	for range 24 {
		key("j")
		_, body, visible := m.panel()
		require.True(t, visible)
		require.LessOrEqual(t, lipgloss.Width(body), 24)
	}
	require.Contains(t, m.View(), "Change theme")
	key("?")
	require.Equal(t, ViewList, m.CurrentView)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	key("?")
	require.Zero(t, m.helpOffset)
	press(m, tea.KeyEsc)
	key("d")
	require.Equal(t, ViewConfirm, m.CurrentView)
	require.False(t, editor.Dirty())
}
