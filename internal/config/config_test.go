package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrivateDirectories(t *testing.T) {
	data, backups, logs := DataPath, BackupPath, LogPath
	t.Cleanup(func() { DataPath, BackupPath, LogPath = data, backups, logs })
	t.Setenv("HOME", "")
	t.Setenv("GOTAB_HOME", "")
	require.ErrorContains(t, EnsureDirs(), "GOTAB_HOME")
	root := filepath.Join(t.TempDir(), "private")
	t.Setenv("GOTAB_HOME", root)
	require.NoError(t, EnsureDirs())
	for _, dir := range []string{root, BackupPath, LogPath} {
		require.NoError(t, os.Chmod(dir, 0755))
		require.ErrorContains(t, EnsureDirs(), "private directory")
		require.NoError(t, os.Chmod(dir, 0700))
	}
	require.NoError(t, os.Remove(LogPath))
	require.NoError(t, os.Symlink(BackupPath, LogPath))
	require.ErrorContains(t, EnsureDirs(), "private directory")
}
