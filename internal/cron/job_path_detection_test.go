package cron

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func nativeFixture(command string) string {
	native := "export PATH='/bin'; " + command
	return jobPathHeader(previewJobID, native) + "\r\n" + metadata + previewJobID + "  Example  \r\n  @reboot\t" + native + "\r\n"
}

func TestDetectPathEditReloadAndRestore(t *testing.T) {
	const before = "PATH=/usr/bin\n@daily first\n"
	const after = "PATH=/other\n@weekly last"
	const command = `export PATH='/manual'; backup && notify || echo failed%input`
	original := before + nativeFixture(command) + after
	f := &fakeBackend{text: original}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	job := e.Jobs()[1]
	require.Equal(t, command, job.Command)
	require.Equal(t, "/bin", job.CustomPath)
	require.False(t, job.PathMismatch)
	require.Equal(t, 6, e.PathScopes()[1].Line)
	require.Equal(t, []string{e.Jobs()[0].ID}, e.PathScopes()[0].JobIDs)
	preview, err := e.PreviewJobPath(job.ID, []string{"/usr/bin"})
	require.NoError(t, err)
	require.Contains(t, preview.Raw, "export PATH='/usr/bin'; "+command)
	require.NotContains(t, preview.Raw, "export PATH='/bin';")
	require.NoError(t, e.Toggle(job.ID))
	require.Equal(t, Paused, e.Changes()[0].Kind)
	require.Equal(t, strings.Replace(original, "  @reboot", paused+"  @reboot", 1), e.content())
	require.NoError(t, e.Save())
	require.NoError(t, e.Reload())
	require.True(t, e.Jobs()[1].Stopped)
	require.Equal(t, "/bin", e.Jobs()[1].CustomPath)
	require.NoError(t, e.Toggle(job.ID))
	require.Equal(t, original, e.content())
	require.NoError(t, e.Put(job.ID, "Rename", command+" new", "*/5 * * * *"))
	require.NoError(t, e.Save())
	require.NoError(t, e.Reload())
	edited := e.Jobs()[1]
	require.Equal(t, job.ID, edited.ID)
	require.Equal(t, command+" new", edited.Command)
	require.Equal(t, "/bin", edited.CustomPath)
	require.Equal(t, "Rename", edited.Name)
	require.Equal(t, "*/5 * * * *", edited.Schedule)
	require.NoError(t, e.StageJobPathReset(job.ID))
	require.Equal(t, Modified, e.Changes()[0].Kind)
	require.Equal(t, []string{e.Jobs()[0].ID, job.ID}, e.PathScopes()[0].JobIDs)
	require.NoError(t, e.Save())
	require.Equal(t, before+metadata+job.ID+" Rename\r\n  */5 * * * *\t"+command+" new\r\n"+after, f.text)
	require.NoError(t, e.Reload())
	require.Empty(t, e.Jobs()[1].CustomPath)
	require.Equal(t, job.ID, e.Jobs()[1].ID)
}

func TestUnverifiedJobPathStaysLiteral(t *testing.T) {
	valid := nativeFixture("task")
	for _, text := range []string{
		strings.Replace(valid, "task", "task --manual", 1),
		strings.Replace(valid, "v1", "v2", 1),
		"# gotab-path: orphan\n" + valid,
		"SHELL=/bin/fish\n" + valid,
		"unknown syntax\n" + valid,
		"\u00a0# ambiguous whitespace\n" + valid,
		valid + valid,
	} {
		f := &fakeBackend{text: text}
		e, err := Open(f, f.backup)
		require.NoError(t, err)
		for _, job := range e.Jobs() {
			require.True(t, job.PathMismatch, text)
			require.Empty(t, job.CustomPath)
			require.Contains(t, job.Command, "export PATH='/bin'; task")
			require.Error(t, e.StageJobPathReset(job.ID))
			_, err = e.PreviewJobPath(job.ID, []string{"/bin"})
			require.Error(t, err)
		}
		require.NoError(t, e.Put("", "New", "other", "@daily"))
		require.NoError(t, e.Save())
		require.True(t, strings.HasPrefix(f.text, text))
	}
}

func TestManualExportAndOrphanMarker(t *testing.T) {
	header, rest, _ := strings.Cut(nativeFixture("task"), "\n")
	f := &fakeBackend{text: header + "\n@daily separator\n" + rest}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	j := e.Jobs()[1]
	require.False(t, j.PathMismatch)
	require.Empty(t, j.CustomPath)
	require.Equal(t, "export PATH='/bin'; task", j.Command)
	require.Error(t, e.StageJobPathReset(j.ID))
	require.NoError(t, e.Delete(e.Jobs()[0].ID))
	require.ErrorContains(t, e.Save(), "attach PATH metadata")
	require.Empty(t, f.backups)
	require.Zero(t, f.installs)
}

func TestCustomPathSurvivesGlobalSaveAndDelete(t *testing.T) {
	raw := nativeFixture("task")
	f := &fakeBackend{text: "PATH=/bin\n" + raw + "@daily other\n"}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	stageDirs(t, e, 0, "/usr/bin")
	require.NoError(t, e.Save())
	require.Equal(t, "PATH=/usr/bin\n"+raw+"@daily other\n", f.text)
	require.NoError(t, e.Reload())
	require.Equal(t, "/bin", e.Jobs()[0].CustomPath)
	require.Error(t, e.Put(previewJobID, "Example", strings.Repeat("x", 990), "@daily"))
	require.False(t, e.Dirty())
	require.NoError(t, e.Delete(previewJobID))
	require.NoError(t, e.Save())
	require.Equal(t, "PATH=/usr/bin\n@daily other\n", f.text)
}
