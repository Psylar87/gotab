package logger

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/Psylar87/gotab/internal/config"
	"github.com/stretchr/testify/require"
)

func privateLogs(t *testing.T) {
	t.Helper()
	old := config.LogPath
	config.LogPath = t.TempDir()
	t.Cleanup(func() { config.LogPath = old })
	require.NoError(t, os.Chmod(config.LogPath, 0700))
}

func TestFailedRunKeepsStderr(t *testing.T) {
	privateLogs(t)
	_, err := NewJobLogger("test", "echo diagnostic >&2; exit 7").Run()
	var exit *exec.ExitError
	require.ErrorAs(t, err, &exit)
	require.Equal(t, 7, exit.ExitCode())
	content, err := ReadLog("test")
	require.NoError(t, err)
	require.Contains(t, content, "diagnostic")
}

func TestUnsafeLogsAreNeverReadOrTruncated(t *testing.T) {
	for _, kind := range []string{"symlink", "hardlink", "public"} {
		t.Run(kind, func(t *testing.T) {
			privateLogs(t)
			job := NewJobLogger("test", "true")
			require.NoError(t, os.WriteFile(job.LogPath(), []byte("previous"), 0600))
			path := filepath.Join(config.LogPath, "test.stderr.log")
			target := filepath.Join(config.LogPath, "target")
			require.NoError(t, os.WriteFile(target, []byte("private"), 0600))
			switch kind {
			case "symlink":
				require.NoError(t, os.Symlink(target, path))
			case "hardlink":
				require.NoError(t, os.Link(target, path))
			case "public":
				require.NoError(t, os.Rename(target, path))
				target = path
				require.NoError(t, os.Chmod(path, 0644))
			}
			_, err := job.Run()
			require.Error(t, err)
			_, err = ReadLog("test")
			require.Error(t, err)
			for file, want := range map[string]string{target: "private", job.LogPath(): "previous"} {
				data, err := os.ReadFile(file)
				require.NoError(t, err)
				require.Equal(t, want, string(data))
			}
		})
	}
}

func TestManualRunLockAndTail(t *testing.T) {
	privateLogs(t)
	job := NewJobLogger("test", "echo fresh")
	f, err := openLog("test", "stdout", os.O_CREATE|os.O_WRONLY)
	require.NoError(t, err)
	require.NoError(t, syscall.Flock(int(f.Fd()), syscall.LOCK_EX))
	_, err = f.WriteString("old" + strings.Repeat("x", maxLogBytes) + "tail")
	require.NoError(t, err)
	_, err = job.Run()
	require.ErrorContains(t, err, "already in progress")
	require.NoError(t, f.Close())
	data, err := ReadLog("test")
	require.NoError(t, err)
	require.Contains(t, data, "earlier output omitted")
	require.Contains(t, data, "tail")
	require.NotContains(t, data, "old")
	_, err = job.Run()
	require.NoError(t, err)
	data, err = ReadLog("test")
	require.NoError(t, err)
	require.Contains(t, data, "fresh")
	require.NotContains(t, data, "tail")
}
