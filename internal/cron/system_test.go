package cron

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Psylar87/gotab/internal/config"
	"github.com/Psylar87/gotab/internal/storage"
	"github.com/stretchr/testify/require"
)

func fakeCrontab(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("TABLE", filepath.Join(dir, "table"))
	t.Setenv("READ_ERROR", "")
	t.Setenv("INSTALL_ERROR", "")
	const script = `#!/bin/sh
[ "$LC_ALL" = C ] || exit 3
case "$1" in
  -l)
    if [ -n "$READ_ERROR" ]; then
      echo "$READ_ERROR" >&2
      exit 1
    fi
    /bin/cat "$TABLE";;
  -)
    if [ -n "$INSTALL_ERROR" ]; then
      echo "$INSTALL_ERROR" >&2
      exit 1
    fi
    /bin/cat > "$TABLE";;
  *) exit 2;;
esac
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "crontab"), []byte(script), 0700))
	return filepath.Join(dir, "table")
}

func TestSystemBackend(t *testing.T) {
	fakeCrontab(t)
	s := System{}
	for _, message := range []string{"crontab: no crontab for test", "no crontab for test"} {
		t.Setenv("READ_ERROR", message)
		text, err := s.Read()
		require.NoError(t, err)
		require.Empty(t, text)
	}
	t.Setenv("READ_ERROR", "permission denied")
	_, err := s.Read()
	require.ErrorContains(t, err, "permission denied")
	t.Setenv("READ_ERROR", "")
	const table = "# test\n@daily echo ok\n"
	require.NoError(t, s.Install(table))
	text, err := s.Read()
	require.NoError(t, err)
	require.Equal(t, table, text)
}

func TestSystemSaveRecovery(t *testing.T) {
	path := fakeCrontab(t)
	const original = "# keep\r\n@daily echo original\n# no final newline"
	require.NoError(t, os.WriteFile(path, []byte(original), 0600))
	old := config.BackupPath
	t.Cleanup(func() { config.BackupPath = old })
	config.BackupPath = filepath.Join(t.TempDir(), "backups")
	e, err := Open(System{}, storage.BackupCrontab)
	require.NoError(t, err)
	job := e.Jobs()[0]
	require.NoError(t, e.Put(job.ID, job.Name, job.Command, "@weekly"))
	draft := e.Changes()
	checkOriginal := func() {
		t.Helper()
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, original, string(data))
		require.Equal(t, draft, e.Changes())
	}
	require.ErrorContains(t, e.Save(), "backup failed")
	checkOriginal()
	require.NoError(t, os.Mkdir(config.BackupPath, 0700))
	t.Setenv("INSTALL_ERROR", "invalid crontab")
	require.ErrorContains(t, e.Save(), "invalid crontab")
	checkOriginal()
	t.Setenv("INSTALL_ERROR", "")
	require.NoError(t, e.Save())
	require.Empty(t, e.Changes())
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "# keep\r\n@weekly echo original\n# no final newline", string(data))
	files, err := os.ReadDir(config.BackupPath)
	require.NoError(t, err)
	require.Len(t, files, 2)
	for _, file := range files {
		info, err := file.Info()
		require.NoError(t, err)
		require.Equal(t, os.FileMode(0600), info.Mode().Perm())
		data, err := os.ReadFile(filepath.Join(config.BackupPath, file.Name()))
		require.NoError(t, err)
		require.Equal(t, original, string(data))
	}
}
