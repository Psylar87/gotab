package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func isolatedHome(t *testing.T) string {
	t.Helper()
	data, backups, logs := DataPath, BackupPath, LogPath
	t.Cleanup(func() { DataPath, BackupPath, LogPath = data, backups, logs })
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("GOTAB_HOME", "")
	return filepath.Join(home, ".gotab")
}

func TestLegacyDirectories(t *testing.T) {
	root := isolatedHome(t)
	for _, child := range []string{"backups", "logs"} {
		dir := filepath.Join(root, child)
		require.NoError(t, os.MkdirAll(dir, 0700))
		require.NoError(t, os.Chmod(dir, 0755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "sample"), []byte("preserve\n"), 0600))
	}
	require.NoError(t, os.Chmod(root, 0755))
	for range 2 {
		require.NoError(t, EnsureDirs())
		for _, dir := range []string{root, BackupPath, LogPath} {
			info, err := os.Lstat(dir)
			require.NoError(t, err)
			require.Equal(t, os.FileMode(0700), info.Mode().Perm())
			if dir != root {
				path := filepath.Join(dir, "sample")
				content, err := os.ReadFile(path)
				require.NoError(t, err)
				require.Equal(t, "preserve\n", string(content))
				info, err := os.Stat(path)
				require.NoError(t, err)
				require.Equal(t, os.FileMode(0600), info.Mode().Perm())
			}
		}
	}
}

func TestPrivateDirectories(t *testing.T) {
	isolatedHome(t)
	t.Setenv("HOME", "")
	t.Setenv("GOTAB_HOME", "")
	require.ErrorContains(t, EnsureDirs(), "GOTAB_HOME")
	root := filepath.Join(t.TempDir(), "private")
	t.Setenv("GOTAB_HOME", root)
	require.NoError(t, EnsureDirs())
	for _, dir := range []string{root, BackupPath, LogPath} {
		require.NoError(t, os.Chmod(dir, 0755))
		require.ErrorContains(t, EnsureDirs(), "private directory")
		requireMode(t, dir, 0755)
		require.NoError(t, os.Chmod(dir, 0700))
	}
	require.NoError(t, os.Remove(LogPath))
	require.NoError(t, os.Symlink(BackupPath, LogPath))
	require.ErrorContains(t, EnsureDirs(), "private directory")
}

func requireMode(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	info, err := os.Lstat(path)
	require.NoError(t, err)
	require.Equal(t, mode, info.Mode().Perm())
}

func TestMixedDirectories(t *testing.T) {
	root := isolatedHome(t)
	require.NoError(t, EnsureDirs())
	for _, path := range []string{root, BackupPath, LogPath} {
		requireMode(t, path, 0700)
	}
	other := filepath.Join(root, "unrelated")
	require.NoError(t, os.Mkdir(other, 0700))
	require.NoError(t, os.Chmod(other, 0755))
	require.NoError(t, os.Chmod(LogPath, 0777))
	require.Error(t, CheckDir(LogPath))
	requireMode(t, LogPath, 0777)
	require.NoError(t, EnsureDirs())
	requireMode(t, LogPath, 0700)
	requireMode(t, other, 0755)

	require.NoError(t, os.Chmod(LogPath, 0500))
	require.ErrorContains(t, EnsureDirs(), "mode 0500, need 0700")
	requireMode(t, LogPath, 0500)
	require.NoError(t, os.Chmod(LogPath, 0700))
	_, err := ownedDir(root, os.Geteuid()+1)
	require.ErrorContains(t, err, "owned by the current user")
}

func TestUnsafeDefaultPaths(t *testing.T) {
	for _, child := range []string{".", "logs", "backups"} {
		t.Run(child, func(t *testing.T) {
			root := isolatedHome(t)
			path := filepath.Join(root, child)
			require.NoError(t, os.MkdirAll(filepath.Dir(path), 0700))
			target := t.TempDir()
			require.NoError(t, os.Chmod(target, 0755))
			require.NoError(t, os.Symlink(target, path))
			require.ErrorContains(t, EnsureDirs(), "symbolic link")
			requireMode(t, target, 0755)
			require.NoError(t, os.Remove(path))
			require.NoError(t, os.WriteFile(path, []byte("sample"), 0600))
			require.ErrorContains(t, EnsureDirs(), "not a directory")
			requireMode(t, path, 0600)
		})
	}
}

func TestExplicitHomeAndHints(t *testing.T) {
	root := isolatedHome(t)
	for _, path := range []string{root, root + "'s data", root + "\n\x1b\u009b\u202e"} {
		t.Setenv("GOTAB_HOME", path)
		require.NoError(t, os.Mkdir(path, 0700))
		require.NoError(t, os.Chmod(path, 0755))
		err := EnsureDirs()
		require.ErrorContains(t, err, "mode 0755, need 0700")
		requireMode(t, path, 0755)
	}
	require.ErrorContains(t, permissionError(root+"'s data", 0755), `chmod 700 '`+root+`'\''s data'`)
	msg := EnsureDirs().Error()
	for _, unsafe := range []string{"chmod", "\n", "\x1b", "\u009b", "\u202e"} {
		require.NotContains(t, msg, unsafe)
	}
}

type readOnlyDir struct{ *os.File }

func (readOnlyDir) Chmod(os.FileMode) error { return os.ErrPermission }

func TestRepairFailureAndReplacement(t *testing.T) {
	path := isolatedHome(t)
	require.NoError(t, os.Mkdir(path, 0700))
	require.NoError(t, os.Chmod(path, 0755))
	dir, err := os.Open(path)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, dir.Close()) })
	info, err := dir.Stat()
	require.NoError(t, err)
	err = secureDir(readOnlyDir{dir}, info)
	require.ErrorIs(t, err, os.ErrPermission)
	require.ErrorContains(t, err, "GOTAB_HOME")
	requireMode(t, path, 0755)

	require.NoError(t, os.Rename(path, path+".old"))
	require.NoError(t, os.Mkdir(path, 0700))
	require.NoError(t, os.Chmod(path, 0755))
	replacement, err := os.Lstat(path)
	require.NoError(t, err)
	require.ErrorContains(t, secureDir(dir, replacement), "changed")
	requireMode(t, path+".old", 0755)
	require.ErrorContains(t, secureDir(dir, info), "changed")
	requireMode(t, path, 0755)
}
