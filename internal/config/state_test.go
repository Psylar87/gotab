package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReleaseLaunches(t *testing.T) {
	dir := privateDir(t)
	path := filepath.Join(dir, stateFile)
	for _, build := range []string{"dev", "v0.3.0-rc1", "v1.2.3-snapshot-123", "v0.03.0", "v1.2", ""} {
		show, err := RecordLaunch(dir, build, true)
		require.NoError(t, err)
		require.False(t, show)
		require.NoFileExists(t, path)
	}
	for _, step := range []struct {
		build    string
		existing bool
		show     bool
	}{
		{"v0.3.0", false, false},
		{"v0.3.0", true, false},
		{"v0.3.1", true, true},
		{"v0.3.10", true, true},
		{"v0.3.9", true, false},
		{"v0.3.10", true, false},
		{"v1.0.0", true, true},
	} {
		show, err := RecordLaunch(dir, step.build, step.existing)
		require.NoError(t, err)
		require.Equal(t, step.show, show, step.build)
		requireMode(t, path, 0600)
	}
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "last_seen_version = \"1.0.0\"\n", string(data))
	require.NoFileExists(t, filepath.Join(dir, preferencesFile))
}

func TestLegacyReleaseLaunch(t *testing.T) {
	dir := isolatedHome(t)
	require.NoError(t, EnsureDirs())
	for _, want := range []bool{true, false} {
		existing, err := PrepareLaunchDirs()
		require.NoError(t, err)
		require.True(t, existing)
		show, err := RecordLaunch(dir, "v0.3.0", existing)
		require.NoError(t, err)
		require.Equal(t, want, show)
	}
}

func TestEmptyLaunchDirectory(t *testing.T) {
	isolatedHome(t)
	dir := privateDir(t)
	t.Setenv("GOTAB_HOME", dir)
	existing, err := PrepareLaunchDirs()
	require.NoError(t, err)
	require.False(t, existing)
	show, err := RecordLaunch(DataPath, "v0.3.0", existing)
	require.NoError(t, err)
	require.False(t, show)
	require.FileExists(t, filepath.Join(dir, stateFile))
}

func TestUnsafeReleaseState(t *testing.T) {
	const valid = `last_seen_version = "0.2.2"`
	for _, kind := range []string{"symlink", "hardlink", "readonly", "invalid", "future", "oversized"} {
		t.Run(kind, func(t *testing.T) {
			dir := privateDir(t)
			path := filepath.Join(dir, stateFile)
			data := valid
			switch kind {
			case "invalid":
				data = `last_seen_version = "broken"`
			case "future":
				data += "\nextra = true"
			case "oversized":
				data += strings.Repeat(" ", maxPreferences)
			}
			require.NoError(t, os.WriteFile(path, []byte(data), 0600))
			switch kind {
			case "symlink":
				require.NoError(t, os.Rename(path, path+".target"))
				require.NoError(t, os.Symlink(path+".target", path))
			case "hardlink":
				require.NoError(t, os.Link(path, path+".link"))
			case "readonly":
				require.NoError(t, os.Chmod(path, 0400))
			}
			show, err := RecordLaunch(dir, "v0.3.0", true)
			require.Error(t, err)
			require.False(t, show)
			got, err := os.ReadFile(path)
			require.NoError(t, err)
			require.Equal(t, data, string(got))
		})
	}
}
