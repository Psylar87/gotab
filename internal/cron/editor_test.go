package cron

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type fakeBackend struct {
	text       string
	readErr    error
	installErr error
	backupErr  error
	backups    []string
	installs   int
}

func (f *fakeBackend) Read() (string, error) { return f.text, f.readErr }

func (f *fakeBackend) Install(text string) error {
	f.installs++
	if f.installErr == nil {
		f.text = text
	}
	return f.installErr
}

func (f *fakeBackend) backup(text string) error {
	f.backups = append(f.backups, text)
	return f.backupErr
}

func TestEditorPreservesDocument(t *testing.T) {
	const original = "# Production\nMAILTO=ops@example.com\n\n  0\t1 * * 1-5  echo 'a  b'  \n@reboot /bin/start\n@unknown opaque\n# disabled"
	f := &fakeBackend{text: original}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	jobs := e.Jobs()
	require.Len(t, jobs, 2)
	require.Equal(t, "echo 'a  b'  ", jobs[0].Command)
	require.Equal(t, "@reboot", jobs[1].Schedule)
	require.NoError(t, e.Put(jobs[0].ID, jobs[0].Name, jobs[0].Command, jobs[0].Schedule))
	require.NoError(t, e.Save())
	require.Zero(t, f.installs)

	require.NoError(t, e.Put("", "new job", "/bin/test", "@daily"))
	require.Equal(t, original, f.text)
	require.True(t, e.Dirty())
	require.NoError(t, e.Save())
	require.Equal(t, []string{original}, f.backups)
	require.Contains(t, f.text, original+"\n# gotab: ")
	require.False(t, e.Dirty())
	require.NoError(t, e.Reload())
	require.Len(t, e.Jobs(), 3)
	require.Equal(t, "new job", e.Jobs()[2].Name)
}

func TestEditorDistinctDuplicateJobs(t *testing.T) {
	const line = "* * * * * echo hello\n"
	f := &fakeBackend{text: line + line}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	jobs := e.Jobs()
	require.Len(t, jobs, 2)
	require.NoError(t, e.Toggle(jobs[1].ID))
	require.NoError(t, e.Delete(jobs[0].ID))
	require.NoError(t, e.Save())
	require.Contains(t, f.text, "\n# gotab-paused: "+line)
	require.NoError(t, e.Reload())
	require.Len(t, e.Jobs(), 1)
	require.True(t, e.Jobs()[0].Stopped)
	require.NoError(t, e.Toggle(jobs[1].ID))
	require.NoError(t, e.Save())
	require.Contains(t, f.text, "\n"+line)
}

func TestEditorFailureKeepsDraft(t *testing.T) {
	failure := errors.New("permission denied")
	f := &fakeBackend{readErr: failure}
	_, err := Open(f, f.backup)
	require.ErrorIs(t, err, failure)
	f.readErr = nil
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	require.NoError(t, e.Put("", "test", "true", "@hourly"))
	f.readErr = failure
	require.ErrorIs(t, e.Reload(), failure)
	require.ErrorIs(t, e.Save(), failure)
	f.readErr = nil
	f.text = "# concurrent edit\n"
	require.ErrorContains(t, e.Save(), "changed externally")
	require.Empty(t, f.backups)
	f.text = ""
	f.backupErr = failure
	require.ErrorIs(t, e.Save(), failure)
	require.Zero(t, f.installs)
	f.backupErr = nil
	f.installErr = failure
	require.ErrorIs(t, e.Save(), failure)
	require.True(t, e.Dirty())
	require.Len(t, e.Jobs(), 1)
	f.installErr = nil
	require.NoError(t, e.Save())
	require.Contains(t, f.text, "@hourly true\n")
}

func TestEditorRejectsInvalidEdit(t *testing.T) {
	f := &fakeBackend{text: "@daily echo ok\n"}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	job := e.Jobs()[0]
	require.Error(t, e.Put(job.ID, "test", "true\n@daily false", job.Schedule))
	require.Error(t, e.Put(job.ID, "test", "true", "@every 5m"))
	require.False(t, e.Dirty())
	require.Equal(t, job, e.Jobs()[0])
}

func TestExternalCheckProtectsDraft(t *testing.T) {
	f := &fakeBackend{text: "@daily original\n"}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	require.NoError(t, e.Put("", "new", "true", "@weekly"))
	draft := e.content()
	require.NoError(t, e.CheckExternal())
	for _, change := range []string{"# changed\n@daily original\n", ""} {
		f.text = change
		require.ErrorIs(t, e.CheckExternal(), ErrExternalChange)
		require.ErrorIs(t, e.Save(), ErrExternalChange)
		require.Equal(t, draft, e.content())
		require.Empty(t, f.backups)
		require.Zero(t, f.installs)
	}
	f.readErr = errors.New("access denied")
	require.ErrorIs(t, e.CheckExternal(), f.readErr)
	require.Equal(t, draft, e.content())
	f.readErr = nil
	require.NoError(t, e.Reload())
	require.Empty(t, e.Jobs())
	require.NoError(t, e.CheckExternal())
}

func TestSaveChecksAgainAfterBackup(t *testing.T) {
	f := &fakeBackend{text: "@daily original\n"}
	e, err := Open(f, func(text string) error {
		f.text = "@weekly other\n"
		return f.backup(text)
	})
	require.NoError(t, err)
	require.NoError(t, e.Delete(e.Jobs()[0].ID))
	require.ErrorIs(t, e.Save(), ErrExternalChange)
	require.Zero(t, f.installs)
	require.Equal(t, "@weekly other\n", f.text)
	require.Equal(t, []string{"@daily original\n"}, f.backups)
	require.True(t, e.Dirty())
}
