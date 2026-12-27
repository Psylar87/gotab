package cron

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func stageDirs(t *testing.T, e *Editor, index int, dirs ...string) {
	t.Helper()
	edit, err := e.PreparePath(e.PathScopes()[index], dirs, false)()
	require.NoError(t, err)
	require.NoError(t, e.StagePath(edit))
}

func TestPathNetChangesAndSave(t *testing.T) {
	const text = "PATH='/bin'\r\n@daily first\r\nPATH='/bin'\r\n@daily second\r\nPATH=/old::$PATH"
	f := &fakeBackend{text: text}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	dir := t.TempDir()
	stageDirs(t, e, 1, dir)
	stageDirs(t, e, 1, "/bin")
	require.Empty(t, e.PathChanges())
	require.False(t, e.Dirty())
	stageDirs(t, e, 1, dir)
	stageDirs(t, e, 1, "/bin", dir)
	require.NoError(t, e.Toggle(e.Jobs()[0].ID))
	changes := e.PathChanges()
	require.Len(t, changes, 1)
	require.Equal(t, Modified, changes[0].Kind)
	require.Equal(t, 3, changes[0].Before.Line)
	require.Equal(t, 4, changes[0].After.Line)
	require.Equal(t, "/bin:"+dir, changes[0].After.Value)
	require.Len(t, e.Changes(), 1)
	require.NoError(t, e.Save())
	require.Equal(t, []string{text}, f.backups)
	require.Equal(t, 1, f.installs)
	require.Contains(t, f.text, "PATH='/bin:"+dir+"'\r\n@daily second\r\nPATH=/old::$PATH")
	require.Empty(t, e.PathChanges())
	require.Empty(t, e.Changes())
	require.NoError(t, os.Chmod(dir, 0777))
	require.NoError(t, e.Toggle(e.Jobs()[0].ID))
	require.NoError(t, e.Save()) // untouched declarations are no longer managed
}

func TestPathAddResetAndReload(t *testing.T) {
	const text = "@daily first\nPATH=/bin\n@daily second\n"
	f := &fakeBackend{text: text}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	stageDirs(t, e, 0, t.TempDir())
	require.Len(t, e.PathChanges(), 1)
	require.Equal(t, Added, e.PathChanges()[0].Kind)
	reset, err := e.ProposePathReset(e.PathScopes()[0])
	require.NoError(t, err)
	require.NoError(t, e.StagePath(reset))
	require.Empty(t, e.PathChanges())
	require.False(t, e.Dirty())
	reset, err = e.ProposePathReset(e.PathScopes()[1])
	require.NoError(t, err)
	require.NoError(t, e.StagePath(reset))
	require.Equal(t, Deleted, e.PathChanges()[0].Kind)
	require.NoError(t, e.Save())
	require.Equal(t, strings.Replace(text, "PATH=/bin\n", "", 1), f.text)
	stageDirs(t, e, 0, t.TempDir())
	require.NoError(t, e.Reload())
	require.Empty(t, e.PathChanges())
	require.False(t, e.Dirty())
}

func TestPathSaveRevalidation(t *testing.T) {
	f := &fakeBackend{text: "@daily example\n"}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	dir := t.TempDir()
	stageDirs(t, e, 0, dir)
	require.NoError(t, os.Chmod(dir, 0770))
	require.ErrorContains(t, e.Save(), "checks changed")
	require.Empty(t, f.backups)
	require.Zero(t, f.installs)
	stageDirs(t, e, 0, dir) // acknowledge the updated permissions
	e.backup = func(text string) error {
		require.NoError(t, os.Chmod(dir, 0777))
		return f.backup(text)
	}
	require.ErrorContains(t, e.Save(), "world-writable")
	require.Len(t, f.backups, 1)
	require.Zero(t, f.installs)
	require.True(t, e.Dirty())
}

func TestPathSaveLinkReplacement(t *testing.T) {
	f := &fakeBackend{}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	link := t.TempDir() + "/alias"
	require.NoError(t, os.Symlink(t.TempDir(), link))
	stageDirs(t, e, 0, link)
	require.NoError(t, os.Remove(link))
	require.NoError(t, os.Symlink(t.TempDir(), link))
	require.ErrorContains(t, e.Save(), "checks changed")
	require.Zero(t, f.installs)
}

func TestPathSaveFailures(t *testing.T) {
	const text = "PATH=/bin\n@daily example\n"
	f := &fakeBackend{text: text}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	stageDirs(t, e, 0, t.TempDir())
	f.backupErr = errors.New("storage unavailable")
	require.ErrorContains(t, e.Save(), "backup failed")
	require.Zero(t, f.installs)
	f.backupErr = nil
	f.installErr = errors.New("rejected")
	require.ErrorContains(t, e.Save(), "install crontab")
	require.Equal(t, text, f.text)
	f.installErr = nil
	e.backup = func(string) error { f.text = "# external\n"; return nil }
	require.ErrorIs(t, e.Save(), ErrExternalChange)
	require.Equal(t, "# external\n", f.text)
	require.Equal(t, 1, f.installs)
	require.Len(t, e.PathChanges(), 1)
}
