package cron

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const previewJobID = "550e8400-e29b-41d4-a716-446655440001"

func FuzzRestoreJobPath(f *testing.F) {
	for _, command := range []string{"example", "printf '\\%s'%input", "export PATH='/manual'; run", "x\n@daily y", "", "echo x  "} {
		f.Add(command)
	}
	f.Fuzz(func(t *testing.T, command string) {
		const prefix = "\n" + metadata + previewJobID + " Example\n@daily "
		native := exportStart + "/bin" + exportEnd + command
		raw := jobPathHeader(previewJobID, native) + prefix + native + "\n"
		restored, value, ok := restoreJobPath(raw)
		if strings.TrimSpace(command) == "" || strings.ContainsAny(command, "\r\n\x00") || strings.HasPrefix(strings.TrimLeft(command, " \t"), "-") {
			require.False(t, ok)
			require.Equal(t, raw, restored)
			return
		}
		require.True(t, ok)
		require.Equal(t, "/bin", value)
		require.Equal(t, prefix[1:]+command+"\n", restored)
	})
}

func TestNativeJobPathPreview(t *testing.T) {
	const command = `export PATH='/manual'; backup && notify || printf '\%s'%first%second  `
	const surrounding = "# keep\nPATH=/legacy::$PATH\n@daily earlier\n"
	const later = "PATH=/other\n@weekly later"
	for _, test := range []struct {
		schedule, ending string
		stopped          bool
	}{
		{"@reboot", "\n", false},
		{"*/5\t8-17  * * MON-FRI", "\r\n", true},
		{"@monthly", "", false},
	} {
		t.Run(test.schedule, func(t *testing.T) {
			nl := "\n"
			if test.ending == "\r\n" {
				nl = test.ending
			}
			meta := metadata + previewJobID + "  Example  " + nl
			prefix := "  " + test.schedule + "\t  "
			if test.stopped {
				prefix = paused + prefix
			}
			original := meta + prefix + command + test.ending
			tail := later
			if test.ending == "" {
				tail = ""
			}
			text := surrounding + original + tail
			f := &fakeBackend{text: text}
			e, err := Open(f, f.backup)
			require.NoError(t, err)
			preview, err := e.PreviewJobPath(previewJobID, []string{"/usr/bin", "/bin"})
			require.NoError(t, err)
			native := "export PATH='/usr/bin:/bin'; " + command
			require.Equal(t, jobPathHeader(previewJobID, native)+nl+meta+prefix+native+test.ending, preview.Raw)
			require.True(t, strings.HasPrefix(preview.Raw, "# gotab-path: v1 "))
			restored, value, ok := restoreJobPath(preview.Raw)
			require.True(t, ok)
			require.Equal(t, original, restored)
			require.Equal(t, "/usr/bin:/bin", value)
			// The editor separates the override without changing native execution.
			roundTrip := Editor{entries: parseDocument(surrounding + preview.Raw + tail)}
			job := roundTrip.Jobs()[1]
			require.Equal(t, previewJobID, job.ID)
			require.Equal(t, test.stopped, job.Stopped)
			require.Equal(t, test.schedule, job.Schedule)
			require.Equal(t, command, job.Command)
			require.Equal(t, "/usr/bin:/bin", job.CustomPath)
			require.Equal(t, native, job.NativeCommand())
			require.Equal(t, surrounding+preview.Raw+tail, roundTrip.content())
			require.Equal(t, text, e.content())
			require.False(t, e.Dirty())
			require.Empty(t, f.backups)
			require.Zero(t, f.installs)
		})
	}
}

func TestPreviewPathKeepsIDs(t *testing.T) {
	f := &fakeBackend{text: "@daily example\n@daily example\n"}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	require.NoError(t, e.Put("", "New", "new-command", "@reboot"))
	dir := t.TempDir() + "/my tools"
	require.NoError(t, os.Mkdir(dir, 0700))
	before := e.content()
	for i, j := range e.Jobs() {
		preview, err := e.PreviewJobPath(j.ID, []string{dir})
		require.NoError(t, err)
		require.Contains(t, preview.Raw, "export PATH='"+dir+"'; "+j.Command)
		restored, value, ok := restoreJobPath(preview.Raw)
		require.True(t, ok)
		require.Equal(t, dir, value)
		require.Contains(t, restored, metadata+j.ID+" ")
		require.Equal(t, j.Command, parseDocument(restored)[0].job.Command)
		if i == 0 {
			reloaded := Editor{entries: parseDocument(preview.Raw + "@daily example\n")}
			require.Equal(t, e.Jobs()[1].ID, reloaded.Jobs()[1].ID)
		}
	}
	require.Equal(t, before, e.content())
	require.Len(t, e.Changes(), 1)
	require.Zero(t, f.installs)
}

func TestRestoreRejectsStaleJobPath(t *testing.T) {
	const command = "export PATH='/bin'; example"
	const rest = "\n" + metadata + previewJobID + " Example\n@daily "
	valid := jobPathHeader(previewJobID, command) + rest + command
	for _, raw := range []string{
		"# gotab-path: v1" + rest + command,
		strings.Replace(valid, "v1", "v2", 1),
		strings.Replace(valid, previewJobID, strings.Repeat("a", 36), 1),
		strings.Replace(valid, "/bin", "/usr/bin", 1),
		valid + " --manual", valid + "\n@daily another",
		strings.TrimPrefix(rest, "\n") + command,
	} {
		unchanged, _, ok := restoreJobPath(raw)
		require.False(t, ok)
		require.Equal(t, raw, unchanged)
	}
	for _, bad := range []string{"example", "export PATH=''; example", "export PATH='/bin:%'; example", "export PATH='/bin'; ", "export PATH='/bin'; -n cmd"} {
		raw := jobPathHeader(previewJobID, bad) + rest + bad
		unchanged, _, ok := restoreJobPath(raw)
		require.False(t, ok)
		require.Equal(t, raw, unchanged)
	}
}

func TestPreviewRejectsAmbiguousJobPath(t *testing.T) {
	const job = metadata + previewJobID + " Example\n@daily example\n"
	for _, text := range []string{
		"# gotab-path: invalid\n" + job, job + job, "SHELL=/bin/fish\n" + job,
		"unknown directive\n" + job, metadata + previewJobID + " Example\n@daily " + strings.Repeat("a", 975) + "\n",
	} {
		f := &fakeBackend{text: text}
		e, err := Open(f, f.backup)
		require.NoError(t, err)
		for _, j := range e.Jobs() {
			_, err = e.PreviewJobPath(j.ID, []string{"/bin"})
			require.Error(t, err)
		}
		require.False(t, e.Dirty())
		require.Zero(t, f.installs)
	}
}
