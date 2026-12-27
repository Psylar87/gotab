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

func TestDisableWhatsNewPreservesConfig(t *testing.T) {
	dir := privateDir(t)
	path := filepath.Join(dir, preferencesFile)
	for _, text := range []string{
		"[appearance]\r\n  show_whats_new  = true # keep\r\n[other]\r\nshow_whats_new=true",
		`appearance={theme="nord",show_whats_new=true,font=2}`,
		`appearance.show_whats_new=true`,
	} {
		require.NoError(t, os.WriteFile(path, []byte(text), 0600))
		require.NoError(t, DisableWhatsNew(dir))
		got, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, strings.Replace(text, "true", "false", 1), string(got))
	}
	require.NoError(t, os.WriteFile(path, []byte("[appearance]\ntheme='nord'\n"), 0600))
	require.NoError(t, DisableWhatsNew(dir))
	require.NoError(t, SaveTheme(dir, "dracula"))
	settings, err := Load(dir)
	require.NoError(t, err)
	require.False(t, settings.ShowWhatsNew)
	require.Equal(t, "dracula", settings.Theme)
}

func TestPreferenceRoundTrip(t *testing.T) {
	dir := privateDir(t)
	path := filepath.Join(dir, preferencesFile)
	settings, err := Load(dir)
	require.NoError(t, err)
	require.Equal(t, Defaults(), settings)
	requireMode(t, path, 0600)
	initial, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, defaultDocument, initial)
	require.NoError(t, SaveTheme(dir, "nord"))
	requireMode(t, path, 0600)
	settings, err = Load(dir)
	require.NoError(t, err)
	require.Equal(t, "nord", settings.Theme)

	// Simulate an edit after startup, including a number too large for float64.
	const extra = "[other]\nitems = [true, 9007199254740993] # untouched\n"
	require.NoError(t, os.WriteFile(path, []byte(extra), 0600))
	require.NoError(t, os.Chmod(path, 0644))
	require.NoError(t, SaveTheme(dir, "terminal-native"))
	requireMode(t, path, 0600)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(data), extra)
	require.Contains(t, string(data), `theme = "terminal-native"`)
	require.NoError(t, os.Chmod(path, 0444))
	settings, err = Load(dir)
	require.NoError(t, err)
	require.Equal(t, "terminal-native", settings.Theme)
	requireMode(t, path, 0400)
	require.ErrorContains(t, SaveTheme(dir, "dracula"), "read-only")
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, data, after)
}

func TestInvalidPreferencesPreserved(t *testing.T) {
	for _, text := range []string{"{", "null", "[]", `appearance.theme=false`, `appearance.theme=""`,
		`appearance.theme="` + strings.Repeat("x", maxPreferences) + `"`, `scheduling.default_time="24:00"`, `editor.external_check_interval=0`, `scheduling.timezone="Invalid/Zone"`, `appearance=42`, "x=1\nx=2"} {
		dir := privateDir(t)
		path := filepath.Join(dir, preferencesFile)
		require.NoError(t, os.WriteFile(path, []byte(text), 0600))
		_, err := Load(dir)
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
		_, err := Load(dir)
		require.Error(t, err)
		require.Error(t, SaveTheme(dir, "nord"))
		requireMode(t, target, 0644)
		require.NoError(t, os.Remove(path))
	}
	require.NoError(t, unix.Mkfifo(path, 0600))
	_, err := Load(dir)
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
	settings, err := Load(dir)
	require.NoError(t, err)
	require.Equal(t, "dracula", settings.Theme)
	files, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, files, 1)
}

func TestPreferencesIgnoreJSON(t *testing.T) {
	dir := privateDir(t)
	path := filepath.Join(dir, "config.json")
	const old = `{"theme":"nord","other":null}`
	require.NoError(t, os.WriteFile(path, []byte(old), 0600))
	require.NoError(t, os.Chmod(path, 0400))
	s, err := Load(dir)
	require.NoError(t, err)
	require.Equal(t, Defaults(), s)
	require.NoError(t, SaveTheme(dir, "dracula"))
	s, err = Load(dir)
	require.NoError(t, err)
	require.Equal(t, "dracula", s.Theme)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, old, string(data))
	requireMode(t, path, 0400)
}

func TestInvalidJSONDoesNotBlockThemeSave(t *testing.T) {
	dir := privateDir(t)
	path := filepath.Join(dir, "config.json")
	require.NoError(t, os.WriteFile(path, []byte("{"), 0600))
	require.NoError(t, SaveTheme(dir, "nord"))
	s, err := Load(dir)
	require.NoError(t, err)
	require.Equal(t, "nord", s.Theme)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "{", string(data))
}

func TestThemeTokenPreservation(t *testing.T) {
	for _, text := range []string{
		"# theme = 'ignore'\r\n[appearance] # preferences\r\n  theme  = 'nord' # kept\r\n[other]\r\ntheme='blue'",
		"appearance.theme=\"nord\"",
		`appearance={font=2,theme="nord"}`,
		"note='''\n[appearance]\ntheme = \"fake\"\n'''\n['appearance']\n\"theme\" = '''nord'''",
		"[appearance]\n# extra\nfoo=1", "[appearance]", "appearance = {}", "appearance.font=2", "",
	} {
		out, err := updateTheme([]byte(text), "dracula")
		require.NoError(t, err, text)
		if strings.Contains(text, "nord") {
			require.Equal(t, strings.Replace(text, "nord", "dracula", 1), string(out))
		}
		s, err := decodeSettings(out)
		require.NoError(t, err)
		require.Equal(t, "dracula", s.Theme)
	}
}

func TestPartialSettings(t *testing.T) {
	s, err := decodeSettings([]byte("appearance.theme='nord'\nscheduling.default_frequency='never'\neditor.external_check_interval=86401"))
	require.ErrorContains(t, err, "default_frequency")
	want := Defaults()
	want.Theme = "nord"
	require.Equal(t, want, s)
}

func FuzzThemeEdit(f *testing.F) {
	for _, seed := range []string{string(defaultDocument), "\xef\xbb\xbfappearance.theme='nord'", "[appearance]\n", "appearance={theme='nord'}", "x = '''[appearance]'''"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > maxPreferences {
			return
		}
		out, err := updateTheme([]byte(input), "dracula")
		if err != nil {
			return
		}
		before, err := decodeSettings([]byte(input))
		require.NoError(t, err)
		before.Theme = "dracula"
		after, err := decodeSettings(out)
		require.NoError(t, err)
		require.Equal(t, before, after)
	})
}
