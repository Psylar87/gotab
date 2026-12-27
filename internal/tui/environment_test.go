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

func TestJobPathDisplayAndMismatch(t *testing.T) {
	table := &testTable{text: "PATH=/usr/bin\n@daily backup --weekly\n"}
	editor, err := cron.Open(table, func(string) error { t.Fatal("unexpected backup"); return nil })
	require.NoError(t, err)
	preview, err := editor.PreviewJobPath(editor.Jobs()[0].ID, []string{"/bin"})
	require.NoError(t, err)
	table.text = "PATH=/usr/bin\n" + preview.Raw
	require.NoError(t, editor.Reload())
	m := sizedModel(editor)
	require.Contains(t, m.View(), "Custom · 1 directory")
	handleKeyPress(m, "e")
	for _, s := range []string{"Job PATH", "Custom", "/bin", "/usr/bin", "Cron PATH", "Scheduled and manual runs", "● Active"} {
		require.Contains(t, ansi.Strip(m.View()), s)
	}
	press(m, tea.KeyEsc, tea.KeyEnter)
	require.Contains(t, m.View(), "Job PATH")
	require.Equal(t, "backup --weekly", m.form.value(command))
	press(m, tea.KeyEnter)
	require.False(t, editor.Dirty())
	press(m, tea.KeySpace)
	handleKeyPress(m, "u")
	require.Contains(t, m.View(), "Job PATH")
	require.Contains(t, m.View(), "/bin")
	table.text = strings.Replace(table.text, "--weekly", "--monthly", 1)
	require.NoError(t, editor.Reload())
	m = sizedModel(editor)
	require.Contains(t, m.View(), "⚠ Unverified")
	handleKeyPress(m, "e")
	require.Contains(t, m.View(), "Your original command is intact")
	press(m, tea.KeyEsc, tea.KeyEnter)
	require.Equal(t, "export PATH='/bin'; backup --monthly", m.form.value(command))
	require.Contains(t, m.View(), "Unverified PATH override")
	require.False(t, editor.Dirty())
}

func TestResumingJobShowsPathConcerns(t *testing.T) {
	table := &testTable{text: "@daily example\n"}
	editor, err := cron.Open(table, func(string) error { t.Fatal("unexpected backup"); return nil })
	require.NoError(t, err)
	id := editor.Jobs()[0].ID
	require.NoError(t, editor.Toggle(id))
	preview, err := editor.PreviewJobPath(id, []string{"/bin", "/bin"})
	require.NoError(t, err)
	table.text = preview.Raw
	require.NoError(t, editor.Reload())
	m := sizedModel(editor)
	press(m, tea.KeySpace)
	handleKeyPress(m, "u")
	view := ansi.Strip(m.View())
	require.Contains(t, view, "Duplicate of priority 1")
	require.Contains(t, view, "Paused → Active")
	require.Empty(t, m.pathChanges)
	require.Equal(t, preview.Raw, table.text)
}

func TestPathDetailsStayInPlace(t *testing.T) {
	table := &testTable{text: "@daily first\n@daily second\n@daily third\n"}
	editor, err := cron.Open(table, func(string) error { t.Fatal("unexpected backup"); return nil })
	require.NoError(t, err)
	for _, theme := range builtinThemes() {
		t.Run(theme.id, func(t *testing.T) {
			m := NewModel(editor)
			m.applyTheme(theme.palette)
			m.Jobs[1].CustomPath = "/usr/bin:/bin:/opt/example/bin"
			m.Jobs[2].PathMismatch = true
			m.Jobs[2].Stopped = true
			m.Jobs[2].Command = strings.Repeat("example ", 24)
			for _, size := range []tea.WindowSizeMsg{{Width: 30, Height: 13}, {Width: 40, Height: 16}, {Width: 80, Height: 24}, {Width: 128, Height: 40}} {
				m.Update(size)
				header := -1
				for i, state := range []string{"Inherited", "Custom", "⚠ Unverified"} {
					m.SelectedIndex = i
					view := ansi.Strip(m.View())
					require.Contains(t, view, state)
					if size.Width >= 80 {
						require.Contains(t, view, "e Inspect")
						if i == 1 {
							require.Contains(t, view, "Custom · 3 directories")
						}
					}
					before, _, ok := strings.Cut(view, "Cron Jobs")
					require.True(t, ok)
					if i == 0 {
						header = strings.Count(before, "\n")
					}
					require.Equal(t, header, strings.Count(before, "\n"))
					m.openEnvironment()
					require.Contains(t, m.View(), jobState(*m.GetSelectedJob()))
					require.Contains(t, m.View(), "Esc Back")
					require.Equal(t, size.Width, lipgloss.Width(m.View()))
					require.Equal(t, size.Height, lipgloss.Height(m.View()))
					m.updateEnvironment("esc")
				}
			}
		})
	}
}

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
	require.Contains(t, view(), "Environment Variables")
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
