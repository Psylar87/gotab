package logger

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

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
	require.Equal(t, "diagnostic\n", content.Stderr)
	require.NotNil(t, content.Run)
	code, ok := content.Run.ExitCode()
	require.True(t, ok)
	require.Equal(t, 7, code)
	require.False(t, content.Run.Success)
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
	partial, err := ReadLog("test")
	require.NoError(t, err)
	require.True(t, partial.Running)
	require.Nil(t, partial.Run)
	require.NoError(t, f.Close())
	data, err := ReadLog("test")
	require.NoError(t, err)
	require.Contains(t, data.Stdout, "earlier output omitted")
	require.Contains(t, data.Stdout, "tail")
	require.NotContains(t, data.Stdout, "old")
	_, err = job.Run()
	require.NoError(t, err)
	data, err = ReadLog("test")
	require.NoError(t, err)
	require.Equal(t, "fresh\n", data.Stdout)
	require.NotNil(t, data.Run)
	require.True(t, data.Run.Success)
}

func TestLogStreamsAndMetadata(t *testing.T) {
	privateLogs(t)
	missing, err := ReadLog("test")
	require.NoError(t, err)
	require.False(t, missing.Available)
	for _, tc := range []struct {
		command, stdout, stderr string
	}{
		{"printf 'hello 終'; printf warning >&2", "hello 終", "warning"},
		{"true", "", ""},
		{"printf '\\n=== Job Execution ===\\nTime: example\\n' >&2", "", "\n=== Job Execution ===\nTime: example\n"},
	} {
		_, err := NewJobLogger("test", tc.command).Run()
		require.NoError(t, err)
		got, err := ReadLog("test")
		require.NoError(t, err)
		require.True(t, got.Available)
		require.NotNil(t, got.Run)
		require.True(t, got.Run.Success)
		require.False(t, got.Run.Started.IsZero())
		require.Equal(t, tc.stdout, got.Stdout)
		require.Equal(t, tc.stderr, got.Stderr)
		for _, stream := range []string{"run", "stderr", "stdout"} {
			info, err := os.Stat(filepath.Join(config.LogPath, "test."+stream+".log"))
			require.NoError(t, err)
			require.Equal(t, os.FileMode(0600), info.Mode().Perm())
		}
	}
	t.Setenv("PATH", t.TempDir())
	_, err = NewJobLogger("test", "true").Run()
	require.Error(t, err)
	got, err := ReadLog("test")
	require.NoError(t, err)
	require.NotNil(t, got.Run)
	require.False(t, got.Run.Success)
	require.NotEmpty(t, got.Run.Error)
	_, ok := got.Run.ExitCode()
	require.False(t, ok)
}

func TestLegacyTrailer(t *testing.T) {
	privateLogs(t)
	path := filepath.Join(config.LogPath, "test.stderr.log")
	const trailer = "\n=== Job Execution ===\nTime: 2026-12-20T15:53:36-05:00\nDuration: 14.47975ms\nError: "
	for _, message := range []string{"<nil>", "exit status 7"} {
		raw := "warning\n" + trailer + message + "\n"
		require.NoError(t, os.WriteFile(path, []byte(raw), 0600))
		got, err := ReadLog("test")
		require.NoError(t, err)
		require.Equal(t, "warning\n", got.Stderr)
		require.NotNil(t, got.Run)
		require.Equal(t, message == "<nil>", got.Run.Success)
		require.Equal(t, 14479750*time.Nanosecond, got.Run.Duration)
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, raw, string(data))
	}
	for _, raw := range []string{trailer, trailer + "<nil>\nmore\n", "unexpected output"} {
		require.NoError(t, os.WriteFile(path, []byte(raw), 0600))
		got, err := ReadLog("test")
		require.NoError(t, err)
		require.Nil(t, got.Run)
		require.Equal(t, raw, got.Stderr)
	}
}

func TestResultsRequireMatchingStreams(t *testing.T) {
	privateLogs(t)
	job := NewJobLogger("test", "echo current")
	for _, stream := range []string{"stdout", "stderr", "run"} {
		_, err := job.Run()
		require.NoError(t, err)
		require.NoError(t, os.Remove(filepath.Join(config.LogPath, "test."+stream+".log")))
		got, err := ReadLog("test")
		require.NoError(t, err)
		require.Nil(t, got.Run)
	}
	_, err := job.Run()
	require.NoError(t, err)
	f, err := openLog("test", "stdout", os.O_WRONLY)
	require.NoError(t, err)
	require.NoError(t, syscall.Flock(int(f.Fd()), syscall.LOCK_EX))
	got, err := ReadLog("test")
	require.NoError(t, err)
	require.True(t, got.Running)
	require.Nil(t, got.Run)
	require.NoError(t, f.Close())

	old := time.Now().Add(-time.Hour)
	require.NoError(t, os.Chtimes(filepath.Join(config.LogPath, "test.run.log"), old, old))
	got, err = ReadLog("test")
	require.NoError(t, err)
	require.Nil(t, got.Run)
	require.Equal(t, "current\n", got.Stdout)
}

func TestInvalidRunDetails(t *testing.T) {
	privateLogs(t)
	path := filepath.Join(config.LogPath, "test.run.log")
	job := NewJobLogger("test", "echo previous")
	_, err := job.Run()
	require.NoError(t, err)
	for _, raw := range []string{"", "{", `{"started":"2026-12-20T12:00:00Z","success":true}`, strings.Repeat("x", maxLogBytes+1)} {
		require.NoError(t, os.WriteFile(path, []byte(raw), 0600))
		got, err := ReadLog("test")
		require.NoError(t, err)
		require.Nil(t, got.Run)
		require.Equal(t, "previous\n", got.Stdout)
	}
	require.NoError(t, os.Remove(path))
	require.NoError(t, os.Symlink(job.LogPath(), path))
	_, err = job.Run()
	require.Error(t, err)
	_, err = ReadLog("test")
	require.Error(t, err)
	data, err := os.ReadFile(job.LogPath())
	require.NoError(t, err)
	require.Equal(t, "previous\n", string(data))
}
