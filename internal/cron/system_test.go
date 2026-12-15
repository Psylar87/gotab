package cron

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSystemBackend(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("TABLE", filepath.Join(dir, "table"))
	const script = `#!/bin/sh
case "$1" in
  -l)
    if [ -n "$READ_ERROR" ]; then
      echo "$READ_ERROR" >&2
      exit 1
    fi
    /bin/cat "$TABLE";;
  -) /bin/cat > "$TABLE";;
  *) exit 2;;
esac
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "crontab"), []byte(script), 0700))
	s := System{}
	t.Setenv("READ_ERROR", "crontab: no crontab for test")
	text, err := s.Read()
	require.NoError(t, err)
	require.Empty(t, text)
	t.Setenv("READ_ERROR", "permission denied")
	_, err = s.Read()
	require.ErrorContains(t, err, "permission denied")
	t.Setenv("READ_ERROR", "")
	const table = "# test\n@daily echo ok\n"
	require.NoError(t, s.Install(table))
	text, err = s.Read()
	require.NoError(t, err)
	require.Equal(t, table, text)
}
