package cron

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestJobPathContext(t *testing.T) {
	const text = "@daily first\nSHELL='/bin/zsh'\nPATH=\n" +
		"# gotab: 550e8400-e29b-41d4-a716-446655440001 Example\n# gotab-paused: @daily second\n" +
		"SHELL=/bin/fish\nPATH=/tools/:$PATH"
	f := &fakeBackend{text: text}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	jobs := e.Jobs()
	first, err := e.JobPathContext(jobs[0].ID)
	require.NoError(t, err)
	require.Equal(t, "/bin/sh", first.Shell)
	require.Zero(t, first.Inherited.Line)
	require.Equal(t, assumedPath, first.Inherited.DraftValue())
	second, err := e.JobPathContext(jobs[1].ID)
	require.NoError(t, err)
	require.Equal(t, "/bin/zsh", second.Shell)
	require.Equal(t, 3, second.Inherited.Line)
	require.Empty(t, second.Inherited.DraftValue())
	next, err := e.JobPathContext("")
	require.NoError(t, err)
	require.Equal(t, 7, next.Inherited.Line)
	require.Equal(t, "/tools/:$PATH", next.Inherited.DraftValue())
	require.Error(t, next.CheckShell())
	_, err = e.JobPathContext("missing")
	require.Error(t, err)
	require.False(t, e.Dirty())
	require.Zero(t, f.installs)

	f.text = "@daily first\nSHELL='broken\nPATH=/bin\n@daily second\n"
	require.NoError(t, e.Reload())
	_, err = e.JobPathContext(e.Jobs()[0].ID)
	require.NoError(t, err)
	_, err = e.JobPathContext(e.Jobs()[1].ID)
	require.ErrorContains(t, err, "line 2")
}

func TestCustomCommandPreservation(t *testing.T) {
	ctx := JobPathContext{Shell: "/bin/sh"}
	const prefix = "export PATH='/bin'; "
	for _, command := range []string{
		`printf '\%s' "$(date +\%F)"%first%second`, `cat%input`, `echo '\\%'`,
		`PATH=/elsewhere run && notify || fallback`, "export PATH='/bin'; echo x  ",
		`(one | two) && three; four # comment`, strings.Repeat("x", 998-len(prefix)),
	} {
		native, result, err := ctx.CustomCommand(command, []string{"/bin"})
		require.NoError(t, err)
		require.Equal(t, prefix+command, native)
		require.Equal(t, "/bin", result.Value)
	}
	for _, shell := range []string{"", "sh", "/tmp/sh", "/bin/csh", "/bin/bash -c", "$SHELL"} {
		_, _, err := (JobPathContext{Shell: shell}).CustomCommand("example", []string{"/bin"})
		require.ErrorContains(t, err, "requires")
	}
	for _, command := range []string{"", " \t", "x\ry", "x\ny", "x\x00", " -n run", strings.Repeat("界", 330)} {
		_, _, err := ctx.CustomCommand(command, []string{"/bin"})
		require.Error(t, err)
	}
	for _, dirs := range [][]string{nil, {""}, {"/bin", "/tools%input"}, {"/bin'foobar"}, {"."}, {"/$HOME"}} {
		native, _, err := ctx.CustomCommand("example", dirs)
		require.Error(t, err)
		require.Empty(t, native)
	}
}

// Only these fixed fixtures run in shells. No user commands, inherited shell
// environment, installed crontab or startup files from the user's home.
func TestJobPathShellSemantics(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "test tools")
	require.NoError(t, os.Mkdir(dir, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "probe"), []byte("#!/bin/sh\nprintf '%s' \"$PATH\"\n"), 0700))
	for _, shell := range []string{"/bin/sh", "/bin/bash", "/bin/dash", "/bin/zsh"} {
		t.Run(filepath.Base(shell), func(t *testing.T) {
			if _, err := os.Stat(shell); os.IsNotExist(err) && shell != "/bin/sh" {
				t.Skip("optional shell unavailable")
			}
			ctx := JobPathContext{Shell: shell}
			const fixture = `probe && (probe) | /bin/cat; false || probe; PATH=/bin; printf '%s' "$PATH"; exit 7`
			native, _, err := ctx.CustomCommand(fixture, []string{dir})
			require.NoError(t, err)
			args := []string{"-c", native}
			if shell == "/bin/zsh" {
				args = append([]string{"-f"}, args...) // Skip user startup files.
			}
			cmd := exec.Command(shell, args...)
			cmd.Dir = home
			cmd.Env = []string{"HOME=" + home, "ZDOTDIR=" + home, "PATH=/bin"}
			out, err := cmd.CombinedOutput()
			var status *exec.ExitError
			require.ErrorAs(t, err, &status)
			require.Equal(t, 7, status.ExitCode(), string(out))
			require.Equal(t, strings.Repeat(dir, 3)+"/bin", string(out))
		})
	}
}
