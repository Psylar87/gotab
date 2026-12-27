package tui

import (
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func TestPathImport(t *testing.T) {
	m, root := pathFixture(t, false)
	p := m.paths
	require.NoError(t, os.Symlink("first", root+"/added"))
	require.NoError(t, os.Symlink("My Tools", root+"/alias"))
	value := strings.Join([]string{root + "/added", root + "/My Tools", root + "/alias", root + "/future", root + "/future/"}, ":")
	t.Setenv("PATH", value)
	pathKeysTest(t, m, "i", tea.KeySpace, tea.KeyEnter)
	require.Equal(t, pathImport, p.screen)
	require.Zero(t, p.imports.count)
	require.Contains(t, m.View(), "Already added")
	require.Contains(t, m.View(), "Duplicate")
	pathKeysTest(t, m, "j", "j", tea.KeySpace, "j", tea.KeySpace, "j", tea.KeySpace)
	require.Equal(t, 1, p.imports.count)
	pathKeysTest(t, m, "k", "k", "k", tea.KeySpace, tea.KeyEnter)
	require.Equal(t, pathImportReview, p.screen)
	require.Equal(t, p.original, p.draft)
	require.Contains(t, m.View(), "Directory does not exist")
	pathKeysTest(t, m, tea.KeyEsc)
	require.Equal(t, 2, p.imports.count)
	pathKeysTest(t, m, tea.KeySpace, tea.KeySpace, tea.KeyEnter, tea.KeyEnter)
	require.Equal(t, pathList, p.screen)
	require.Equal(t, p.original.Value+":"+root+"/My Tools:"+root+"/future", p.draft.Value)
	require.Equal(t, 2, p.index)
	require.Equal(t, value, os.Getenv("PATH"))
	require.NoDirExists(t, root+"/future")
	pathKeysTest(t, m, "i")
	require.Zero(t, p.imports.count)
	for _, row := range p.imports.options {
		require.NotZero(t, row.DuplicateOf)
	}
}

func TestPathImportInvalid(t *testing.T) {
	m, root := pathFixture(t, true)
	require.NoError(t, os.Chmod(root+"/first", 0777))
	t.Setenv("PATH", ":.:~/bin:$HOME:/$(cmd):/bad\n\x1b[2J:"+root+"/first:"+root+"/second:")
	pathKeysTest(t, m, "i")
	require.Len(t, m.paths.imports.options, 9)
	for i, row := range m.paths.imports.options {
		if i != 7 {
			require.Error(t, row.Err)
			require.Equal(t, i != 6, row.Invalid)
		}
		pathKeysTest(t, m, tea.KeySpace, "j")
	}
	require.Equal(t, 1, m.paths.imports.count)
	require.NotContains(t, m.View(), "\x1b[2J")
	pathKeysTest(t, m, tea.KeyEsc)
	require.Empty(t, m.paths.draft.Value)
	t.Setenv("PATH", "")
	pathKeysTest(t, m, "i", tea.KeySpace)
	require.Contains(t, m.View(), "(empty)")
	require.Zero(t, m.paths.imports.count)
}

func TestPathImportRevalidate(t *testing.T) {
	m, root := pathFixture(t, true)
	dir := root + "/first"
	t.Setenv("PATH", dir)
	_, scan := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("i")})
	pathKeysTest(t, m, tea.KeyEsc)
	m.Update(scan())
	require.Empty(t, m.paths.imports.options)
	pathKeysTest(t, m, "i", tea.KeySpace, tea.KeyEnter)
	require.NoError(t, os.Chmod(dir, 0770))
	pathKeysTest(t, m, tea.KeyEnter)
	require.Equal(t, pathImportReview, m.paths.screen)
	require.Contains(t, m.View(), "Group-writable")
	require.NoError(t, os.Chmod(dir, 0777))
	pathKeysTest(t, m, tea.KeyEnter)
	require.Equal(t, pathImport, m.paths.screen)
	require.Contains(t, m.paths.problem, "world-writable")
	require.Empty(t, m.paths.draft.Value)
}

func TestPathImportDetails(t *testing.T) {
	m, root := pathFixture(t, true)
	t.Setenv("PATH", root+"/future:"+root+"/first")
	pathKeysTest(t, m, "i")
	s := newStyles(colorRenderer(), mocha())
	body := m.paths.renderImport(s, 72, 20)
	plain := ansi.Strip(body)
	require.Contains(t, plain, "Selected directories are added to the end of cron's PATH.")
	require.Contains(t, plain, "Directory Details\n\n")
	require.Contains(t, body, s.warning.Render("! Missing"))
	_, reason := importStatus(m.paths.imports.options[0], 0)
	require.Contains(t, body, s.warning.Render(truncateToWidth(reason, 56)))
	pathKeysTest(t, m, "j")
	require.Contains(t, m.paths.renderImport(s, 72, 20), s.success.Render("✓ Accessible"))
}

func TestPathImportScreens(t *testing.T) {
	m, root := pathFixture(t, true)
	t.Setenv("PATH", strings.Repeat(root+"/missing:", 20)+root+"/first")
	pathKeysTest(t, m, "i", tea.KeySpace)
	for _, screen := range []pathScreen{pathImport, pathImportReview} {
		require.Equal(t, screen, m.paths.screen)
		for _, theme := range builtinThemes() {
			m.styles = newStyles(colorRenderer(), theme.palette)
			for _, size := range [][2]int{{30, 10}, {41, 16}, {42, 20}, {50, 20}, {80, 24}, {140, 40}} {
				m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				_, body, ok := m.panel()
				require.True(t, ok, body)
				require.LessOrEqual(t, lipgloss.Width(body), size[0]-6, body)
				require.Contains(t, ansi.Strip(body), "Esc Back")
			}
		}
		pathKeysTest(t, m, tea.KeyEnter)
	}
}
