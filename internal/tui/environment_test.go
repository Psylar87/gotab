package tui

import (
	"testing"

	"github.com/Psylar87/gotab/internal/cron"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func TestEnvironmentPanel(t *testing.T) {
	const text = `@daily first
SHELL=/bin/zsh
MAILTO=""
PATH=/opt/homebrew/bin:/usr/local/bin:/usr/bin
TOKEN="private example"
@hourly second
TOKEN=later
`
	table := &testTable{text: text}
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	m := NewModel(editor)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	key := func(s string) { m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}) }
	view := func() string { return ansi.Strip(m.View()) }
	key("e")
	require.Contains(t, view(), "Default*")
	require.Contains(t, view(), "/bin/sh")
	require.NotContains(t, view(), "Scroll")
	require.NotContains(t, view(), "TOKEN")
	press(m, tea.KeyEsc, tea.KeyDown)
	key("e")
	for _, want := range []string{"Job Environment", "second", "/bin/zsh", "Disabled (empty)", "/opt/homebrew/bin", "/usr/local/bin", "Declared", "TOKEN = (hidden)"} {
		require.Contains(t, view(), want)
	}
	require.NotContains(t, view(), "private example")
	key("v")
	require.Contains(t, view(), "private example")
	require.NotContains(t, view(), "later")
	press(m, tea.KeyEsc)
	require.Equal(t, ViewList, m.CurrentView)
	require.Equal(t, 1, m.SelectedIndex)
	key("e")
	require.NotContains(t, view(), "private example")
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 13})
	press(m, tea.KeyEnd)
	require.Contains(t, view(), "Scroll")
	require.Contains(t, view(), "Manual runs")
	require.Equal(t, 13, lipgloss.Height(m.View()))
	require.Equal(t, 40, lipgloss.Width(m.View()))
	press(m, tea.KeyHome)
	require.Contains(t, view(), "Environment variables")
	require.False(t, editor.Dirty())
	require.Equal(t, text, table.text)
}

func TestEnvironmentSourcesAndPathHint(t *testing.T) {
	p := environmentPanel{
		job: "example-tool", vars: map[string]string{"SHELL": "/bin/zsh"},
		local: cron.LocalEnvironment{Home: "/Users/example", BrewPrefix: "/opt/homebrew", MissingTool: "/opt/homebrew/bin/example-tool"},
	}
	s := newStyles(lipgloss.DefaultRenderer(), mocha())
	view := func() string { return ansi.Strip(p.render(s, 72, 32)) }
	for _, want := range []string{"Declared", "Detected", "Default*", "/Users/example", "/bin/zsh", "/opt/homebrew/bin/example-tool", "may be missing"} {
		require.Contains(t, view(), want)
	}
	require.NotContains(t, view(), "/bin/sh")
	require.NotContains(t, view(), "Scroll")
	p.vars["HOME"] = "/srv/jobs"
	p.vars["PATH"] = "/opt/homebrew/bin:/bin"
	p.local.MissingTool = ""
	p.local.BrewInPath = true
	require.NotContains(t, view(), "/Users/example")
	require.NotContains(t, view(), "may be missing")
	require.Contains(t, view(), "Includes Homebrew bin")
	p.local = cron.LocalEnvironment{}
	require.NotContains(t, view(), "Homebrew")
}
