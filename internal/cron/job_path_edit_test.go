package cron

import (
	"os"
	"strings"
	"testing"

	"github.com/Psylar87/gotab/internal/pathlist"
	"github.com/stretchr/testify/require"
)

func TestPutWithPathRoundTrip(t *testing.T) {
	const original = "PATH=/bin\n  @daily\tbackup  %input\r\nPATH=/other\n@weekly last"
	f := &fakeBackend{text: original}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	j := e.Jobs()[0]
	custom, err := pathlist.Check([]string{"/usr/bin", "/bin"})
	require.NoError(t, err)
	put := func(result pathlist.Result) {
		t.Helper()
		require.NoError(t, e.PutWithPath(j.ID, j.Name, j.Command, j.Schedule, result))
	}
	put(custom)
	require.Empty(t, e.PathChanges())
	require.Empty(t, e.PathScopes()[0].JobIDs)
	require.NoError(t, e.Toggle(j.ID))
	require.NoError(t, e.Toggle(j.ID))
	require.Contains(t, e.content(), jobPathMarker)
	put(pathlist.Result{})
	require.Equal(t, original, e.content())
	require.Empty(t, e.Changes())
	put(custom)
	require.NoError(t, e.Toggle(j.ID))
	require.NoError(t, e.Save())
	require.Equal(t, []string{original}, f.backups)
	require.NoError(t, e.Reload())
	require.True(t, e.Jobs()[0].Stopped)
	require.Equal(t, j.ID, e.Jobs()[0].ID)
	require.Equal(t, j.Command, e.Jobs()[0].Command)
	require.Equal(t, custom.Value, e.Jobs()[0].CustomPath)
	next, err := pathlist.Check([]string{"/bin"})
	require.NoError(t, err)
	require.NoError(t, e.PutWithPath(j.ID, "Changed", "export PATH='/manual'; task%input", "@reboot", next))
	require.Equal(t, 1, strings.Count(e.content(), jobPathMarker))
	require.Contains(t, e.content(), paused+"  @reboot\texport PATH='/bin'; export PATH='/manual'; task%input\r\nPATH=/other")
	require.NoError(t, e.Save())
	require.NoError(t, e.Reload())
	require.NoError(t, e.PutWithPath(j.ID, "Changed", e.Jobs()[0].Command, "@reboot", pathlist.Result{}))
	require.NotContains(t, e.content(), jobPathMarker)
	require.Contains(t, e.content(), "export PATH='/manual'; task%input")
}

func TestPutWithPathAtomic(t *testing.T) {
	f := &fakeBackend{text: "@daily task\n"}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	dir := t.TempDir()
	require.NoError(t, os.Chmod(dir, 0700))
	reviewed, err := pathlist.Check([]string{dir})
	require.NoError(t, err)
	require.NoError(t, os.Chmod(dir, 0755))
	for _, id := range []string{"", e.Jobs()[0].ID} {
		require.ErrorContains(t, e.PutWithPath(id, "Changed", "new", "@daily", reviewed), "PATH changed")
		require.Error(t, e.PutWithPath(id, "Changed", "new", "bad", reviewed))
		require.Error(t, e.PutWithPath(id, "Changed", "-n new", "@daily", reviewed))
		require.Equal(t, f.text, e.content())
		require.Empty(t, e.Changes())
	}
	reviewed, err = pathlist.Check([]string{dir})
	require.NoError(t, err)
	require.NoError(t, e.PutWithPath("", "Added", "example", "@daily", reviewed))
	id := e.Jobs()[1].ID
	require.NoError(t, e.Toggle(id))
	require.NoError(t, os.Chmod(dir, 0777))
	require.ErrorContains(t, e.Save(), "world-writable")
	require.Empty(t, f.backups)
	require.Zero(t, f.installs)
}
