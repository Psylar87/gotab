package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/Psylar87/gotab/internal/pathlist"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/require"
)

func pathFixture(t *testing.T, empty bool) (*Model, string) {
	t.Helper()
	root := t.TempDir()
	for _, name := range []string{"first", "second", "My Tools"} {
		require.NoError(t, os.Mkdir(filepath.Join(root, name), 0700))
	}
	const original = "PATH=/old::/preserve\n@daily echo sample\n"
	table := &testTable{text: original}
	editor, err := cron.Open(table, func(string) error {
		t.Fatal("unexpected backup")
		return nil
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		require.Equal(t, original, table.text)
		require.False(t, editor.Dirty())
	})
	m := sizedModel(editor)
	pathKeysTest(t, m, "p")
	require.Equal(t, ViewList, m.CurrentView)
	var dirs []string
	if !empty {
		dirs = []string{root + "/first", root + "/second"}
	}
	m.paths, err = newPathManager(root, dirs)
	require.NoError(t, err)
	pathKeysTest(t, m, "p")
	require.Equal(t, ViewPaths, m.CurrentView)
	return m, root
}

func pathKeysTest(t *testing.T, m *Model, keys ...any) {
	t.Helper()
	for _, key := range keys {
		var msg tea.KeyMsg
		switch k := key.(type) {
		case tea.KeyType:
			msg.Type = k
		case string:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k), Paste: len(k) > 1}
		default:
			t.Fatalf("unexpected key %v", key)
		}
		_, cmd := m.Update(msg)
		if cmd == nil {
			continue
		}
		require.NotNil(t, m.paths.pending)
		if !m.paths.pending.submit {
			// Fire the current debounce deterministically.
			_, cmd = m.Update(pathDebounce{m.paths.pending})
		}
		m.Update(cmd())
	}
}

func TestPathDraft(t *testing.T) {
	m, home := pathFixture(t, false)
	p := m.paths
	original := p.original.Value
	pathKeysTest(t, m, "a", "~/My Tools", tea.KeyEnter)
	require.Equal(t, original+":"+home+"/My Tools", p.draft.Value)
	require.Equal(t, 2, p.index)
	pathKeysTest(t, m, "K", "K", "K", "J")
	require.Equal(t, 1, p.index)
	require.Equal(t, home+"/My Tools", p.draft.Entries[1].Dir)
	pathKeysTest(t, m, tea.KeyEnter, tea.KeyCtrlU, "$HOME/first", tea.KeyEnter)
	require.Equal(t, pathReview, p.screen)
	require.Contains(t, ansi.Strip(m.View()), "Duplicate of priority 1")
	pathKeysTest(t, m, tea.KeyEsc)
	require.Equal(t, "$HOME/first", p.input.Value())
	pathKeysTest(t, m, tea.KeyEnter, tea.KeyEnter)
	require.Equal(t, 1, p.draft.Entries[1].DuplicateOf)
	pathKeysTest(t, m, "d", tea.KeyEsc)
	require.Len(t, p.draft.Entries, 3)
	pathKeysTest(t, m, "d", tea.KeyEnter)
	require.Equal(t, original, p.draft.Value)
	pathKeysTest(t, m, "K", "v")
	require.Equal(t, pathPreview, p.screen)
	require.Contains(t, m.View(), "PATH=")
	pathKeysTest(t, m, tea.KeyEsc, tea.KeyEsc)
	require.Equal(t, pathDiscard, p.screen)
	pathKeysTest(t, m, tea.KeyEsc)
	require.NotEqual(t, original, p.draft.Value)
	pathKeysTest(t, m, tea.KeyEsc, tea.KeyEnter)
	require.Equal(t, ViewList, m.CurrentView)
	require.Equal(t, original, p.draft.Value)
	pathKeysTest(t, m, "p", "s", "r", "q")
	require.Equal(t, ViewPaths, m.CurrentView)
}

func TestPathBatchAndUnsafeInput(t *testing.T) {
	m, home := pathFixture(t, true)
	p := m.paths
	pathKeysTest(t, m, "d", "J", tea.KeyEnter, "a")
	for _, bad := range []string{"~/first::/bin", "/bin\n@daily test", "/bin\t", "/$(cmd)", "./bin"} {
		pathKeysTest(t, m, tea.KeyCtrlU, bad)
		require.NotEmpty(t, p.problem)
		require.Empty(t, p.draft.Value)
	}
	require.NoError(t, os.Chmod(home+"/second", 0777))
	pathKeysTest(t, m, tea.KeyCtrlU, "~/first:~/second", tea.KeyEnter)
	require.Contains(t, p.problem, "world-writable")
	require.Empty(t, p.draft.Value)
	pathKeysTest(t, m, tea.KeyCtrlU, "${HOME}/first:~/future", tea.KeyEnter)
	require.Equal(t, pathReview, p.screen)
	require.Contains(t, m.View(), "Warnings")
	require.Empty(t, p.draft.Value)
	pathKeysTest(t, m, tea.KeyEnter)
	require.Equal(t, home+"/first:"+home+"/future", p.draft.Value)
	require.NoDirExists(t, home+"/future")
	pathKeysTest(t, m, "d", tea.KeyEnter, "d", tea.KeyEnter, "v")
	require.NotContains(t, m.View(), "PATH=")
	require.Empty(t, p.draft.Entries)
}

func TestPathStaleCheck(t *testing.T) {
	m, _ := pathFixture(t, true)
	pathKeysTest(t, m, "a", "~/first")
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	require.NotNil(t, cmd)
	pathKeysTest(t, m, tea.KeyEsc, "a", "~/second")
	m.Update(cmd())
	require.Equal(t, pathInput, m.paths.screen)
	require.Empty(t, m.paths.draft.Value)
	require.Contains(t, m.paths.candidate.Value, "/second")
}

func TestPathBatchReviewAndResize(t *testing.T) {
	m, home := pathFixture(t, true)
	pathKeysTest(t, m, "a", "~/first:~/My Tools", tea.KeyEnter)
	require.Equal(t, pathReview, m.paths.screen)
	require.Empty(t, m.paths.draft.Value)
	want := home + "/first:" + home + "/My Tools"
	require.Equal(t, want, m.paths.candidate.Value)
	require.Equal(t, "PATH="+want, strings.Join(pathWrap("PATH="+want, 24), ""))
	m.Update(tea.WindowSizeMsg{Width: 20, Height: 8})
	pathKeysTest(t, m, tea.KeyEnter)
	require.Empty(t, m.paths.draft.Value)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	pathKeysTest(t, m, tea.KeyEnter)
	require.Equal(t, want, m.paths.draft.Value)
	pathKeysTest(t, m, tea.KeyEnter, tea.KeyCtrlU, "~/first:~/second", tea.KeyEnter)
	require.Contains(t, m.paths.problem, "one directory")
	require.Equal(t, want, m.paths.draft.Value)
}

func TestPathListDetails(t *testing.T) {
	m, home := pathFixture(t, false)
	require.NoError(t, os.Chmod(home+"/first", 0775))
	dirs := []string{home + "/first", home + "/second", home + "/missing", home + "/second", home, home}
	p, err := newPathManager(home, dirs)
	require.NoError(t, err)
	body := ansi.Strip(p.renderList(m.styles, 72, 20))
	require.Contains(t, body, "Directories are searched from top to bottom.")
	require.Contains(t, body, "0775 (rwxrwxr-x)")
	require.Contains(t, body, "6 directories")
	require.Contains(t, strings.Join(strings.Fields(body), " "), "6 "+truncateToWidth(home, 45))
	require.Equal(t, 1, strings.Count(body, "1 of 6"))
	require.Equal(t, "Unavailable", pathPermissions(p.draft.Entries[2]))
	mode := uint32(03750)
	require.Equal(t, "3750 (rwxr-s--T)", pathPermissions(pathlist.Entry{Permissions: &mode}))

	entry := pathlist.Entry{Dir: "/tools/bin", Warnings: []pathlist.Warning{
		{Path: "/tools/bin", Reason: pathlist.GroupWritable},
		{Path: "/tools", Reason: pathlist.ForeignOwner},
	}}
	require.Equal(t, []string{"Group-writable directory", "Owned by another user: /tools"}, pathWarnings(entry))
	require.Equal(t, "1 directory · 2 warnings", pathSummary([]pathlist.Entry{entry}, 72))
	require.Equal(t, "2 directories · 1 warning", pathSummary([]pathlist.Entry{{}, {DuplicateOf: 1}}, 72))
	for w := 36; w <= 72; w++ {
		rows := pathFooter(m.styles, w, false)
		for _, row := range rows {
			require.Equal(t, w, lipgloss.Width(row))
		}
		if w >= 48 {
			for _, keys := range [][2]string{{"a Add", "v Preview"}, {"Enter Edit", "? Help"}, {"d Remove", "Esc Back"}} {
				left, _, ok := strings.Cut(ansi.Strip(rows[0]), keys[0])
				require.True(t, ok)
				right, _, ok := strings.Cut(ansi.Strip(rows[1]), keys[1])
				require.True(t, ok)
				require.Equal(t, lipgloss.Width(left), lipgloss.Width(right))
			}
		}
	}
}

func TestPathScreens(t *testing.T) {
	m, _ := pathFixture(t, false)
	pathKeysTest(t, m, "a", strings.Repeat("~/first:", 12)+"~/future", tea.KeyEnter)
	check := func() {
		t.Helper()
		for _, size := range [][2]int{{80, 24}, {42, 14}, {30, 10}, {140, 40}} {
			m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			_, body, visible := m.panel()
			require.True(t, visible, body)
			require.LessOrEqual(t, lipgloss.Width(body), size[0]-6, body)
			require.Contains(t, body, "Esc")
		}
	}
	for _, entry := range builtinThemes() {
		m.styles = newStyles(colorRenderer(), entry.palette)
		check()
	}
	m.styles.renderer.SetColorProfile(termenv.Ascii)
	check()
	pathKeysTest(t, m, tea.KeyEnter, "?", tea.KeyDown)
	check()
	pathKeysTest(t, m, "?", tea.KeyDown)
	check()
	require.Contains(t, m.View(), "Duplicate")
	pathKeysTest(t, m, "v", tea.KeyPgDown)
	check()
	pathKeysTest(t, m, tea.KeyEsc, "d")
	check()
	pathKeysTest(t, m, tea.KeyEsc, tea.KeyEnter)
	check()
	pathKeysTest(t, m, tea.KeyEsc, tea.KeyEsc)
	check()
	require.Equal(t, ansi.Strip(m.View()), m.View())
}
