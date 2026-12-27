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

func press(m *Model, keys ...tea.KeyType) {
	for _, key := range keys {
		m.Update(tea.KeyMsg{Type: key})
	}
}

func TestScheduleBuilder(t *testing.T) {
	table := &testTable{}
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	m := NewModel(editor)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	for _, text := range []string{"Database Backup", "/usr/local/bin/backup.sh"} {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text), Paste: true})
		press(m, tea.KeyTab)
	}
	view := m.View()
	require.Contains(t, view, "╭─ New Job")
	require.Contains(t, view, "◉ Daily")
	require.Contains(t, view, "Runs every day at 2:00 AM")
	require.Equal(t, 80, lipgloss.Width(view))
	require.Equal(t, 24, lipgloss.Height(view))
	press(m, tea.KeyTab, tea.KeyDown, tea.KeyDown, tea.KeyTab, tea.KeyDown, tea.KeyTab, tea.KeyDown)
	require.Contains(t, m.View(), "Runs every Tuesday at 3:00 AM")
	press(m, tea.KeyEnter)
	require.Len(t, m.Jobs, 1)
	require.Equal(t, "0 3 * * 2", m.Jobs[0].Schedule)
	require.Equal(t, "/usr/local/bin/backup.sh", m.Jobs[0].Command)
	require.Empty(t, table.text)
	require.Contains(t, m.View(), "Unsaved changes")
}

func TestEditKeepsOriginalExpression(t *testing.T) {
	for _, schedule := range []string{"@daily", "@reboot", "*/5  1-6 * * 1-5", "0 2 * * *", "0 0 * * 7", "15\t8 * * MON-FRI"} {
		table := &testTable{text: schedule + " echo 'a\tb'  \n"}
		editor, err := cron.Open(table, func(string) error { return nil })
		require.NoError(t, err)
		m := sizedModel(editor)
		press(m, tea.KeyEnter, tea.KeyEnter)
		require.False(t, editor.Dirty(), schedule)
	}
}

func TestNewRebootAndCustomSchedules(t *testing.T) {
	table := &testTable{}
	editor, err := cron.Open(table, func(string) error { t.Fatal("unexpected backup"); return nil })
	require.NoError(t, err)
	m := sizedModel(editor)
	m.beginForm(nil)
	m.form.inputs[name].SetValue("Startup")
	m.form.inputs[command].SetValue("echo ready")
	press(m, tea.KeyTab, tea.KeyTab, tea.KeyTab, tea.KeyLeft, tea.KeyLeft)
	require.Equal(t, []field{name, command, jobPath, frequency}, m.form.fields())
	require.Contains(t, ansi.Strip(m.View()), "◉ Reboot")
	require.Contains(t, m.View(), "when cron restarts")
	require.Equal(t, "@reboot", m.form.schedule())
	press(m, tea.KeyEnter)
	require.Equal(t, "@reboot", m.Jobs[0].Schedule)
	press(m, tea.KeyEnter)
	require.Equal(t, cron.Reboot, m.form.preset.Frequency)
	press(m, tea.KeyEsc)

	m.beginForm(nil)
	m.form.inputs[name].SetValue("Second")
	m.form.inputs[command].SetValue("echo second")
	press(m, tea.KeyTab, tea.KeyTab, tea.KeyTab, tea.KeyLeft)
	require.Empty(t, m.form.schedule())
	for _, label := range []string{"Tab Edit expression", "Enter a cron expression", "*/15 * * * *", "@reboot"} {
		require.Contains(t, ansi.Strip(m.View()), label)
	}
	press(m, tea.KeyEnter)
	require.Equal(t, expression, m.form.active)
	require.Equal(t, ViewAdd, m.CurrentView)
	require.Len(t, m.Jobs, 1)
	press(m, tea.KeyShiftTab)
	for _, ch := range "@reboot" {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{ch}})
	}
	require.Equal(t, expression, m.form.active)
	require.Equal(t, "@reboot", m.form.schedule())
	press(m, tea.KeyShiftTab, tea.KeyRight, tea.KeyLeft, tea.KeyTab)
	require.Equal(t, "@reboot", m.form.schedule())
	press(m, tea.KeyEnter)
	require.Equal(t, "@reboot", m.Jobs[1].Schedule)
	require.Empty(t, table.text)
}

func TestStartupAndCustomFormSizes(t *testing.T) {
	editor, err := cron.Open(&testTable{}, func(string) error { return nil })
	require.NoError(t, err)
	m := sizedModel(editor)
	m.beginForm(nil)
	for _, theme := range builtinThemes() {
		m.styles = newStyles(colorRenderer(), theme.palette)
		m.applyTheme(theme.palette)
		for _, size := range [][2]int{{80, 24}, {30, 15}, {40, 24}, {37, 18}, {150, 45}} {
			m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			for _, freq := range []cron.Frequency{cron.Reboot, cron.Custom} {
				m.form.preset.Frequency = freq
				m.form.focus(frequency)
				if freq == cron.Custom {
					press(m, tea.KeyTab)
				}
				_, body, visible := m.panel()
				require.True(t, visible)
				require.LessOrEqual(t, lipgloss.Width(body), size[0]-6)
				require.LessOrEqual(t, lipgloss.Height(body), size[1])
				require.Contains(t, ansi.Strip(body), "Enter Save")
				if size[0] >= 80 {
					row := ansi.Strip(m.scheduleRows(66, 20)[0])
					require.Contains(t, row, "Daily")
					require.Contains(t, row, "Custom")
				}
			}
		}
	}
}

func TestFormPreviewUsesDraftPosition(t *testing.T) {
	t.Setenv("GOTAB_CRON_TZ", "1")
	const original = "CRON_TZ=Asia/Tokyo\n@daily echo test\nCRON_TZ=UTC\n"
	table := &testTable{text: original}
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	m := sizedModel(editor)
	press(m, tea.KeyEnter)
	view := func() string { return ansi.Strip(m.View()) }
	require.Contains(t, view(), "Asia/Tokyo (JST)")
	press(m, tea.KeyEsc, tea.KeySpace, tea.KeyEnter)
	require.Contains(t, view(), "Paused")
	press(m, tea.KeyEsc)
	m.beginForm(nil)
	require.Contains(t, view(), "UTC")
	require.NotContains(t, view(), "Asia/Tokyo")
	m.form.inputs[name].SetValue("Example")
	m.form.inputs[command].SetValue("echo hello")
	press(m, tea.KeyTab, tea.KeyTab, tea.KeyTab, tea.KeyLeft, tea.KeyTab)
	require.Contains(t, view(), "▸ Expression")
	m.form.inputs[expression].SetValue("0 5 * *")
	require.Contains(t, view(), "! expected five cron fields")
	require.NotContains(t, view(), "Next run")
	press(m, tea.KeyEnter)
	require.Equal(t, ViewAdd, m.CurrentView)
	require.Len(t, m.Jobs, 1)
	press(m, tea.KeyEnd)
	m.form.inputs[expression].SetValue("@reboot")
	require.Contains(t, view(), "At startup")
	require.Contains(t, view(), "Not time-based")
	press(m, tea.KeyEnter)
	require.Equal(t, "UTC", m.Jobs[1].Zone.Location.String())
	require.Equal(t, original, table.text)
}

func TestFormLayoutAndFocus(t *testing.T) {
	const commandText = "echo 長い a-very-long-command-that-will-scroll-past-the-right-edge-of-the-form"
	table := &testTable{text: "30 9 * * 1 " + commandText + "\n"}
	editor, err := cron.Open(table, func(string) error { return nil })
	require.NoError(t, err)
	m := sizedModel(editor)
	press(m, tea.KeyEnter, tea.KeyTab)
	press(m, tea.KeyEnd)
	position := m.form.inputs[command].Position()
	for _, size := range [][2]int{{80, 24}, {40, 24}, {30, 15}, {37, 18}, {150, 45}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for _, entry := range builtinThemes() {
			m.styles = newStyles(colorRenderer(), entry.palette)
			m.applyTheme(entry.palette)
			_, body, visible := m.panel()
			require.True(t, visible, size)
			require.LessOrEqual(t, lipgloss.Width(body), size[0]-6, size)
			plain := ansi.Strip(body)
			require.Contains(t, plain, "▸ Command")
			require.Contains(t, plain, "form")
			require.Contains(t, plain, "◉ Weekly")
			require.Contains(t, plain, "Enter Save")
			if size[1] >= 24 {
				require.Contains(t, plain, "Job Details")
				require.Contains(t, plain, "Preview")
				require.Contains(t, plain, "○ Custom")
			}
			require.Equal(t, position, m.form.inputs[command].Position())
		}
	}
	press(m, tea.KeyHome)
	require.Contains(t, ansi.Strip(m.View()), "echo 長い")
	press(m, tea.KeyTab, tea.KeyTab)
	require.Contains(t, ansi.Strip(m.View()), "←→ Frequency")
	press(m, tea.KeyRight)
	require.Contains(t, ansi.Strip(m.View()), "◉ Monthly")
	press(m, tea.KeyTab, tea.KeyTab)
	require.Contains(t, ansi.Strip(m.View()), "▸ Time (hr)")
	press(m, tea.KeyTab)
	require.Contains(t, ansi.Strip(m.View()), "▸ Time (min)")
	press(m, tea.KeyEnter)
	require.Equal(t, commandText, m.Jobs[0].Command)
	require.Equal(t, "30 9 1 * *", m.Jobs[0].Schedule)
}

func TestFormClockAndFooter(t *testing.T) {
	editor, err := cron.Open(&testTable{text: "30 9 * * 1 echo sample\n"}, func(string) error { return nil })
	require.NoError(t, err)
	m := sizedModel(editor)
	m.styles = newStyles(colorRenderer(), mocha())
	press(m, tea.KeyEnter)
	w, h := m.contentAreaSize()
	require.Equal(t, 66, w)
	for _, id := range m.form.fields() {
		m.form.focus(id)
		rows := m.scheduleRows(w, h)
		clock := rows[len(rows)-1]
		require.True(t, strings.HasSuffix(ansi.Strip(clock), "09:30"))
		active := m.styles.selection.Bold(true).Underline(true)
		require.Equal(t, id == hour, strings.Contains(clock, active.Render("09")))
		require.Equal(t, id == minute, strings.Contains(clock, active.Render("30")))
		for width := 24; width <= w; width++ {
			footer := ansi.Strip(m.formKeys(width))
			require.Equal(t, width, lipgloss.Width(footer))
			if id == jobPath {
				if width < 34 {
					require.Contains(t, footer, "Enter PATH")
				} else {
					require.Contains(t, footer, "Enter Manage")
				}
			} else {
				require.Contains(t, footer, "Enter Save")
			}
			require.Equal(t, footer, strings.TrimSpace(footer))
		}
	}
	require.Equal(t, "a   b    c", spreadShortcuts(10, []string{"a", "b", "c"}))
}
