package cron

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/Psylar87/gotab/internal/pathlist"
	"github.com/stretchr/testify/require"
)

func TestCombinedPathEditsAndBackup(t *testing.T) {
	const original = "# keep\r\n  PATH = '/bin'  \r\n  @daily\tbackup\\%date%input  \r\n@hourly other\r\nPATH=/usr/bin\n@weekly last"
	for _, order := range []string{"global first", "job first"} {
		t.Run(order, func(t *testing.T) {
			f := &fakeBackend{text: original}
			e, err := Open(f, f.backup)
			require.NoError(t, err)
			jobs := e.Jobs()
			j := jobs[0]
			custom, err := pathlist.Check([]string{"/bin", "/usr/bin"})
			require.NoError(t, err)
			if order == "global first" {
				stageDirs(t, e, 0, "/usr/bin", "/bin")
			}
			require.NoError(t, e.PutWithPath(j.ID, j.Name, j.Command, j.Schedule, custom))
			if order == "job first" {
				stageDirs(t, e, 0, "/usr/bin", "/bin")
			}
			stageDirs(t, e, 1, "/bin")
			changes := e.PathChanges()
			require.Len(t, changes, 2)
			require.Equal(t, []string{jobs[1].ID}, changes[0].After.JobIDs)
			require.Equal(t, []string{jobs[2].ID}, changes[1].After.JobIDs)
			require.Equal(t, 5, changes[1].Before.Line)
			require.Equal(t, 7, changes[1].After.Line)
			require.Len(t, e.Changes(), 1)
			require.Equal(t, original, f.text)
			require.NoError(t, e.Save())
			require.Equal(t, []string{original}, f.backups)
			require.True(t, strings.HasPrefix(f.text, "# keep\r\n  PATH = '/usr/bin:/bin'  \r\n"))
			require.True(t, strings.HasSuffix(f.text, "  @daily\texport PATH='/bin:/usr/bin'; "+j.Command+"\r\n@hourly other\r\nPATH=/bin\n@weekly last"))
			require.NoError(t, e.Reload())
			require.Equal(t, custom.Value, e.Jobs()[0].CustomPath)
			ctx, err := e.JobPathContext(j.ID)
			require.NoError(t, err)
			require.Equal(t, "/usr/bin:/bin", ctx.Inherited.Value)
			require.NoError(t, e.PutWithPath(j.ID, j.Name, j.Command, j.Schedule, pathlist.Result{}))
			require.Equal(t, []string{j.ID, jobs[1].ID}, e.PathScopes()[0].JobIDs)
			require.NoError(t, e.Save())
			require.NoError(t, e.Reload())
			require.Equal(t, jobs, e.Jobs())
			// Simulate restoring the first backup outside the app.
			f.text = f.backups[0]
			require.ErrorIs(t, e.CheckExternal(), ErrExternalChange)
			require.NoError(t, e.Reload())
			require.Equal(t, original, e.content())
			require.Equal(t, jobs, e.Jobs())
		})
	}
}

func TestUndoJobPathKeepsOnlyScheduleEdit(t *testing.T) {
	const original = "  @daily\tbackup  \r\nPATH=/bin\n@hourly other\n"
	f := &fakeBackend{text: original}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	j := e.Jobs()[0]
	custom, err := pathlist.Check([]string{"/bin"})
	require.NoError(t, err)
	require.NoError(t, e.PutWithPath(j.ID, j.Name, j.Command, "@weekly", custom))
	require.NoError(t, e.PutWithPath(j.ID, j.Name, j.Command, "@weekly", pathlist.Result{}))
	require.Equal(t, strings.Replace(original, "@daily", "@weekly", 1), e.content())
	require.Equal(t, 2, e.PathScopes()[1].Line)
}

func TestPausedDuplicatePathRoundTrip(t *testing.T) {
	const line = "@daily backup\n"
	f := &fakeBackend{text: line + line}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	jobs := e.Jobs()
	first, second := jobs[0], jobs[1]
	require.NotEqual(t, first.ID, second.ID)
	require.NoError(t, e.Toggle(second.ID))
	custom, err := pathlist.Check([]string{"/bin"})
	require.NoError(t, err)
	require.NoError(t, e.PutWithPath(second.ID, second.Name, second.Command, second.Schedule, custom))
	require.NoError(t, e.Save())
	require.True(t, strings.HasPrefix(f.text, line+jobPathMarker))
	require.NoError(t, e.Reload())
	require.Equal(t, first, e.Jobs()[0])
	require.Equal(t, second.ID, e.Jobs()[1].ID)
	require.True(t, e.Jobs()[1].Stopped)
	require.Equal(t, "/bin", e.Jobs()[1].CustomPath)
	require.NoError(t, e.Toggle(second.ID))
	require.NoError(t, e.PutWithPath(second.ID, second.Name, second.Command, second.Schedule, pathlist.Result{}))
	require.NoError(t, e.Save())
	require.NoError(t, e.Reload())
	require.Equal(t, jobs, e.Jobs())
}

func TestSavedJobRunsWithoutGotab(t *testing.T) {
	// Only run this fixed fictional command, extracted from the fake backend.
	const command = `echo "$PATH" && echo done`
	f := &fakeBackend{text: "PATH=/bin\n"}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	custom, err := pathlist.Check([]string{"/usr/bin", "/bin"})
	require.NoError(t, err)
	require.NoError(t, e.PutWithPath("", "Example", command, "@reboot", custom))
	require.NoError(t, e.Save())
	_, native, ok := strings.Cut(f.text, "@reboot ")
	require.True(t, ok)
	native = strings.TrimSuffix(native, "\n")
	require.Equal(t, "export PATH='/usr/bin:/bin'; "+command, native)
	home := t.TempDir()
	cmd := exec.Command("/bin/sh", "-c", native)
	cmd.Dir = home
	cmd.Env = []string{"HOME=" + home, "PATH=/bin"}
	out, err := cmd.CombinedOutput()
	require.NoError(t, err)
	require.Equal(t, "/usr/bin:/bin\ndone\n", string(out))
}
