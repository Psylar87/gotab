package logger

import (
	"os/exec"
	"testing"

	"github.com/Psylar87/gotab/internal/config"
	"github.com/stretchr/testify/require"
)

func TestFailedRunKeepsStderr(t *testing.T) {
	old := config.LogPath
	config.LogPath = t.TempDir()
	t.Cleanup(func() { config.LogPath = old })
	_, err := NewJobLogger("test", "echo diagnostic >&2; exit 7").Run()
	var exit *exec.ExitError
	require.ErrorAs(t, err, &exit)
	require.Equal(t, 7, exit.ExitCode())
	content, err := ReadLog("test")
	require.NoError(t, err)
	require.Contains(t, content, "diagnostic")
}
