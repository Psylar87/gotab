package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func privateDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.Chmod(dir, 0700))
	return dir
}

func TestPreferenceRoundTrip(t *testing.T) {
	dir := privateDir(t)
	path := filepath.Join(dir, preferencesFile)
	id, err := LoadTheme(dir)
	require.NoError(t, err)
	require.Empty(t, id)
	require.NoFileExists(t, path)
	require.NoError(t, SaveTheme(dir, "nord"))
	requireMode(t, path, 0600)
	id, err = LoadTheme(dir)
	require.NoError(t, err)
	require.Equal(t, "nord", id)

	// Simulate an edit after startup, including a number too large for float64.
	const extra = `"other":{"items":[true,null,12345678901234567890]}`
	require.NoError(t, os.WriteFile(path, []byte(`{`+extra+`}`), 0600))
	require.NoError(t, os.Chmod(path, 0644))
	require.NoError(t, SaveTheme(dir, "terminal-native"))
	requireMode(t, path, 0600)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(data), extra)
	require.Contains(t, string(data), `"theme":"terminal-native"`)
	require.NoError(t, os.Chmod(path, 0444))
	id, err = LoadTheme(dir)
	require.NoError(t, err)
	require.Equal(t, "terminal-native", id)
	requireMode(t, path, 0400)
	require.ErrorContains(t, SaveTheme(dir, "dracula"), "read-only")
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, data, after)
}

func TestInvalidPreferencesPreserved(t *testing.T) {
	for _, text := range []string{"", "{", "null", "[]", `{"theme":false}`, `{"theme":null}`,
		`{"theme":""}`, `{"theme":"` + strings.Repeat("x", maxPreferences) + `"}`} {
		dir := privateDir(t)
		path := filepath.Join(dir, preferencesFile)
		require.NoError(t, os.WriteFile(path, []byte(text), 0600))
		_, err := LoadTheme(dir)
		require.Error(t, err)
		require.Error(t, SaveTheme(dir, "nord"))
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, text, string(data))
	}
}

func TestUnsafePreferences(t *testing.T) {
	dir := privateDir(t)
	path := filepath.Join(dir, preferencesFile)
	target := filepath.Join(dir, "other")
	require.NoError(t, os.WriteFile(target, []byte("{}"), 0600))
	require.NoError(t, os.Chmod(target, 0644))
	for _, link := range []func(string, string) error{os.Symlink, os.Link} {
		require.NoError(t, link(target, path))
		_, err := LoadTheme(dir)
		require.Error(t, err)
		require.Error(t, SaveTheme(dir, "nord"))
		requireMode(t, target, 0644)
		require.NoError(t, os.Remove(path))
	}
	require.NoError(t, unix.Mkfifo(path, 0600))
	_, err := LoadTheme(dir)
	require.Error(t, err)
	require.NoError(t, os.Remove(path))
	root, err := preferenceDir(dir)
	require.NoError(t, err)
	defer func() { require.NoError(t, root.Close()) }()
	var info unix.Stat_t
	require.NoError(t, unix.Fstatat(int(root.Fd()), "other", &info, unix.AT_SYMLINK_NOFOLLOW))
	require.ErrorContains(t, checkPreferences(info, os.Geteuid()+1), "owned")
	require.NoError(t, os.Chmod(dir, 0755))
	require.Error(t, SaveTheme(dir, "nord"))
	require.NoFileExists(t, path)
}

func TestAbortedPreferenceReplace(t *testing.T) {
	dir := privateDir(t)
	require.NoError(t, SaveTheme(dir, "nord"))
	root, err := preferenceDir(dir)
	require.NoError(t, err)
	defer func() { require.NoError(t, root.Close()) }()
	p, err := readPreferences(int(root.Fd()))
	require.NoError(t, err)
	require.NoError(t, SaveTheme(dir, "dracula"))
	require.ErrorContains(t, replacePreferences(root, p.original, []byte("{}")), "changed")
	id, err := LoadTheme(dir)
	require.NoError(t, err)
	require.Equal(t, "dracula", id)
	files, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, files, 1)
}
