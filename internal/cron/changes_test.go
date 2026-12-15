package cron

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChangesTrackNetEdits(t *testing.T) {
	const original = "  0\t2 * * *   echo  hello  \r\n@daily same\n@daily same\n# end"
	f := &fakeBackend{text: original}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	jobs := e.Jobs()
	first := jobs[0]
	require.NoError(t, e.Put(first.ID, "renamed", "echo new", "@hourly"))
	require.NoError(t, e.Toggle(first.ID))
	require.NoError(t, e.Toggle(jobs[1].ID))
	require.NoError(t, e.Delete(jobs[2].ID))
	require.NoError(t, e.Put("", "new", "echo new", "@daily"))
	newID := e.Jobs()[2].ID
	require.NoError(t, e.Toggle(newID))
	changes := e.Changes()
	require.Len(t, changes, 4)
	require.Equal(t, Modified, changes[0].Kind)
	require.Equal(t, first.Command, changes[0].Before.Command)
	require.True(t, changes[0].After.Stopped)
	require.Equal(t, Paused, changes[1].Kind)
	require.Equal(t, Deleted, changes[2].Kind)
	require.Equal(t, jobs[2].ID, changes[2].Before.ID)
	require.Equal(t, Added, changes[3].Kind)
	require.True(t, changes[3].After.Stopped)
	require.NoError(t, e.Delete(newID))
	require.Len(t, e.Changes(), 3)
	require.NoError(t, e.Reload())
	require.Empty(t, e.Changes())
	require.Equal(t, original, e.content())
}

func TestRevertedEditsRestoreOriginalBytes(t *testing.T) {
	f := &fakeBackend{text: "  0\t2 * * *   echo  hello  \r\n# end"}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	job := e.Jobs()[0]
	require.NoError(t, e.Put(job.ID, "name", "true", "@monthly"))
	require.NoError(t, e.Toggle(job.ID))
	require.NoError(t, e.Put(job.ID, job.Name, job.Command, job.Schedule))
	require.Equal(t, Paused, e.Changes()[0].Kind)
	require.NoError(t, e.Toggle(job.ID))
	require.Empty(t, e.Changes())
	require.False(t, e.Dirty())
	require.NoError(t, e.Save())
	require.Zero(t, f.installs)
}

func TestChangeCheckpointOnSuccessfulSaveOnly(t *testing.T) {
	f := &fakeBackend{text: "@daily test", installErr: errors.New("denied")}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	job := e.Jobs()[0]
	require.NoError(t, e.Toggle(job.ID))
	require.NoError(t, e.Put("", "new", "echo new", "@weekly"))
	require.Error(t, e.Save())
	require.Len(t, e.Changes(), 2)
	f.installErr = nil
	require.NoError(t, e.Save())
	require.Empty(t, e.Changes())
	require.NoError(t, e.Toggle(job.ID))
	require.Equal(t, Resumed, e.Changes()[0].Kind)
	require.NoError(t, e.Toggle(job.ID))
	require.NoError(t, e.Delete(e.Jobs()[1].ID))
	require.Len(t, e.Changes(), 1)
	require.Equal(t, Deleted, e.Changes()[0].Kind)
	require.Equal(t, byte('\n'), e.content()[len(e.content())-1])
}
