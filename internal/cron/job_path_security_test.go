package cron

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func jobPathFixture(dir string, stopped bool) string {
	native := exportStart + dir + exportEnd + `task \%date%first%second`
	prefix := ""
	if stopped {
		prefix = paused
	}
	return jobPathHeader(previewJobID, native) + "\n" + metadata + previewJobID + " Example\n" + prefix + "@daily " + native + "\n"
}

func TestJobPathSaveGuards(t *testing.T) {
	for _, tc := range []struct {
		change       string
		duringBackup bool
		want         string
	}{
		{"permissions", false, "world-writable"},
		{"permissions", true, "world-writable"},
		{"symlink", false, "job PATH changed"},
		{"symlink", true, "job PATH changed"},
		{"external", true, "changed externally"},
	} {
		name := tc.change + "/before"
		if tc.duringBackup {
			name = tc.change + "/during"
		}
		t.Run(name, func(t *testing.T) {
			first, second := t.TempDir(), t.TempDir()
			link := filepath.Join(t.TempDir(), "job tools")
			require.NoError(t, os.Symlink(first, link))
			original := jobPathFixture(link, true)
			f := &fakeBackend{text: original}
			change := func() {
				switch tc.change {
				case "permissions":
					require.NoError(t, os.Chmod(first, 0777))
				case "symlink":
					require.NoError(t, os.Remove(link))
					require.NoError(t, os.Symlink(second, link))
				case "external":
					f.text += "# outside edit\n"
				}
			}
			e, err := Open(f, func(text string) error {
				if tc.duringBackup {
					change()
				}
				return f.backup(text)
			})
			require.NoError(t, err)
			require.NoError(t, e.Toggle(previewJobID))
			require.Empty(t, e.PathChanges())
			require.Equal(t, Resumed, e.Changes()[0].Kind)
			if !tc.duringBackup {
				change()
			}
			require.ErrorContains(t, e.Save(), tc.want)
			require.True(t, e.Dirty())
			require.Zero(t, f.installs)
			if tc.duringBackup {
				require.Equal(t, []string{original}, f.backups)
			} else {
				require.Empty(t, f.backups)
			}
		})
	}
}

func TestUnsafeJobPathRecovery(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Chmod(dir, 0777))
	f := &fakeBackend{text: jobPathFixture(dir, false)}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	require.ErrorContains(t, e.Put(previewJobID, "Example", "new task", "@daily"), "world-writable")
	require.False(t, e.Dirty())
	require.NoError(t, e.Toggle(previewJobID))
	require.NoError(t, e.Save())
	require.Equal(t, jobPathFixture(dir, true), f.text)
	require.ErrorContains(t, e.Toggle(previewJobID), "world-writable")
	require.False(t, e.Dirty())
	require.NoError(t, e.Put("", "Unrelated", "example", "@reboot"))
	require.NoError(t, e.Save())
	require.True(t, strings.HasPrefix(f.text, jobPathFixture(dir, true)))
	require.NoError(t, e.StageJobPathReset(previewJobID))
	require.NoError(t, e.Save())
	require.NotContains(t, f.text, dir)
	require.Contains(t, f.text, paused+`@daily task \%date%first%second`)
}

func TestJobPathSnapshotsFollowDraft(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "missing")
	f := &fakeBackend{text: jobPathFixture(dir, false)}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	require.NoError(t, e.Put(previewJobID, "Example", e.Jobs()[0].Command, "@weekly"))
	require.NotEmpty(t, e.Changes()[0].PathConcerns)
	require.Empty(t, e.PathChanges())
	require.NoError(t, os.Mkdir(dir, 0700))
	require.ErrorContains(t, e.Save(), "job PATH changed")
	require.Empty(t, f.backups)
	require.NoError(t, e.StageJobPathReset(previewJobID))
	require.Empty(t, e.Changes()[0].PathConcerns)
	require.NoError(t, e.Save())
	require.NoError(t, e.Reload())
	require.Empty(t, e.Jobs()[0].CustomPath)
	require.Equal(t, previewJobID, e.Jobs()[0].ID)
}

func TestJobPathFailedSaveKeepsDraft(t *testing.T) {
	original := jobPathFixture("/bin", true)
	f := &fakeBackend{text: original, backupErr: errors.New("backup unavailable")}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	require.NoError(t, e.Toggle(previewJobID))
	require.ErrorIs(t, e.Save(), f.backupErr)
	require.Zero(t, f.installs)
	f.backupErr = nil
	f.installErr = errors.New("install unavailable")
	require.ErrorIs(t, e.Save(), f.installErr)
	require.Equal(t, original, f.text)
	require.Equal(t, jobPathFixture("/bin", false), e.content())
	require.Equal(t, Resumed, e.Changes()[0].Kind)
	f.installErr = nil
	require.NoError(t, e.Save())
	require.Equal(t, []string{original, original, original}, f.backups)
	require.False(t, e.Dirty())
	require.NoError(t, e.Reload())
	require.Equal(t, previewJobID, e.Jobs()[0].ID)
	require.Equal(t, "/bin", e.Jobs()[0].CustomPath)
}

func TestJobPathBindingGuards(t *testing.T) {
	raw := nativeFixture("task")
	f := &fakeBackend{text: raw}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	_, withoutMarker, _ := strings.Cut(raw, "\n")
	require.ErrorContains(t, e.checkJobPathBindings(withoutMarker), "detach")
	f.text = raw + raw
	require.NoError(t, e.Reload())
	require.NoError(t, e.Delete(e.Jobs()[1].ID))
	require.ErrorContains(t, e.Save(), "attach")
	require.Empty(t, f.backups)
	require.Zero(t, f.installs)
}

func TestJobPathPortableLength(t *testing.T) {
	for _, ending := range []string{"", "\n", "\r\n"} {
		limit := 998 - len(strings.TrimSuffix(ending, "\n"))
		require.NoError(t, checkJobPathLength(strings.Repeat("x", limit)+ending))
		require.Error(t, checkJobPathLength(strings.Repeat("x", limit+1)+ending))
	}
}

func FuzzJobPathRecognition(f *testing.F) {
	for _, dir := range []string{"/bin", "/my tools:/usr/bin", "/tmp/%input", "/bin'", "/bin::/usr/bin", "/bin/../bin", "/$HOME"} {
		f.Add(dir, "echo test%input")
	}
	f.Fuzz(func(t *testing.T, dir, command string) {
		if strings.ContainsAny(dir+command, "\r\n\x00") {
			return
		}
		native := exportStart + dir + exportEnd + command
		rest := "\n" + metadata + previewJobID + " Example\n@daily " + native + "\n"
		raw := jobPathHeader(previewJobID, native) + rest
		e := Editor{entries: parseDocument(raw)}
		e.checkpoint(raw)
		require.Equal(t, raw, e.content())
		j := e.Jobs()[0]
		require.Equal(t, native, j.NativeCommand())
		if j.CustomPath != "" {
			require.NotContains(t, j.CustomPath, "%")
			require.NotContains(t, j.CustomPath, "'")
			// Pausing and undoing the pause use only the original snapshot.
			if len(paused+"@daily "+native+"\n") < 1000 {
				require.NoError(t, e.Toggle(j.ID))
				require.NoError(t, e.Toggle(j.ID))
				require.Equal(t, raw, e.content())
			}
			require.NoError(t, e.StageJobPathReset(j.ID))
			require.Equal(t, metadata+previewJobID+" Example\n@daily "+j.Command+"\n", e.content())
		} else {
			require.True(t, j.PathMismatch)
			require.Error(t, e.StageJobPathReset(j.ID))
			require.Equal(t, raw, e.content())
		}
	})
}
