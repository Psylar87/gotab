package cron

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func pathEditor(t *testing.T, text string) *Editor {
	t.Helper()
	f := &fakeBackend{text: text}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.Equal(t, text, f.text)
		require.Zero(t, f.installs)
		require.Empty(t, f.backups)
	})
	return e
}

func proposedDocument(edit PathEdit) *Editor {
	return &Editor{entries: edit.entries}
}

func TestProposeLeadingPath(t *testing.T) {
	root := t.TempDir()
	for _, text := range []string{"", "# comment", "SHELL=/bin/sh\n@daily example\n", "@daily first\r\nPATH=/other\r\n@daily second"} {
		e := pathEditor(t, text)
		scope := e.PathScopes()[0]
		edit, err := e.ProposePath(scope, strings.Split(scope.DraftValue(), ":"))
		require.NoError(t, err)
		require.Equal(t, text, proposedDocument(edit).content())
		edit, err = e.ProposePath(scope, []string{root})
		require.NoError(t, err)
		ending := "\n"
		if strings.Contains(text, "\r\n") {
			ending = "\r\n"
		}
		proposed := proposedDocument(edit)
		require.Equal(t, "PATH="+root+ending+text, proposed.content())
		require.Equal(t, scope.JobIDs, proposed.PathScopes()[0].JobIDs)
		reset, err := proposed.ProposePathReset(proposed.PathScopes()[0])
		require.NoError(t, err)
		require.Equal(t, text, proposedDocument(reset).content())
		require.False(t, e.Dirty())
	}
}

func TestProposePathPreservesDocument(t *testing.T) {
	const before = "# heading\r\nPATH=/old::/unsafe\r\n# gotab: 550e8400-e29b-41d4-a716-446655440001 Example\r\n# gotab-paused: @daily example\r\n"
	const after = "MAILTO=\"\"\n@daily second\nPATH=/old::/unsafe\n@daily third"
	const original = " \tPATH \t=  '/My Tools:$PATH' \t\r\n"
	e := pathEditor(t, before+original+after)
	jobs := e.Jobs()
	require.NoError(t, e.Toggle(jobs[2].ID))
	staged := e.content()
	scope := e.PathScopes()[1]
	root := t.TempDir()
	dir := root + "/My Tools"
	require.NoError(t, os.Mkdir(dir, 0700))
	edit, err := e.ProposePath(scope, []string{dir, root + "/future"})
	require.NoError(t, err)
	require.NotEmpty(t, edit.Result.Entries[1].Warnings)
	require.NoDirExists(t, root+"/future")
	proposed := proposedDocument(edit)
	replacement := " \tPATH \t=  '" + dir + ":" + root + "/future' \t\r\n"
	require.Equal(t, strings.Replace(staged, original, replacement, 1), proposed.content())
	for i, job := range jobs {
		env, err := proposed.Environment(job.ID)
		require.NoError(t, err)
		if i == 1 {
			require.Equal(t, edit.Result.Value, env["PATH"])
		} else {
			require.Equal(t, "/old::/unsafe", env["PATH"])
		}
	}
	require.Equal(t, staged, e.content())
	require.Len(t, e.Changes(), 1)
}

func TestProposePathFormatting(t *testing.T) {
	root := t.TempDir()
	for _, pair := range [][2]string{
		{"PATH=", "PATH=" + root},
		{"PATH= \t\n", "PATH= \t" + root + "\n"},
		{"PATH=\"\" \r\n", "PATH=\"" + root + "\" \r\n"},
		{"PATH = /old \t", "PATH = " + root + " \t"},
		{"PATH='" + root + "/'", "PATH='" + root + "/'"},
	} {
		e := pathEditor(t, pair[0])
		dir := root
		if strings.HasSuffix(pair[0], "/'") {
			dir += "/"
		}
		edit, err := e.ProposePath(e.PathScopes()[0], []string{dir})
		require.NoError(t, err)
		require.Equal(t, pair[1], proposedDocument(edit).content())
		require.False(t, e.Dirty())
	}
}

func TestProposePathRejectsUnsafeOrStaleEdits(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.Chmod(root, 0777))
	e := pathEditor(t, "PATH=/old\n@daily example")
	scope := e.PathScopes()[0]
	for _, dirs := range [][]string{nil, {""}, {"."}, {"/foo:/bar"}, {"/foo\n@daily injected"}, {root}} {
		edit, err := e.ProposePath(scope, dirs)
		require.Error(t, err)
		require.Empty(t, edit)
	}
	require.False(t, e.Dirty())
	require.NoError(t, e.Put("", "new", "example", "@daily"))
	_, err := e.ProposePath(scope, []string{"/"})
	require.ErrorContains(t, err, "scope changed")
	_, err = e.ProposePathReset(scope)
	require.ErrorContains(t, err, "scope changed")
	e = pathEditor(t, "PATH=/old\n@unknown example\n")
	_, err = e.ProposePath(e.PathScopes()[0], []string{"/"})
	require.ErrorContains(t, err, "unrecognized line 2")
	e = pathEditor(t, "")
	_, err = e.ProposePath(e.PathScopes()[0], []string{t.TempDir() + "/" + strings.Repeat("a/", 510)})
	require.ErrorContains(t, err, "too long")
}

func TestProposePathReset(t *testing.T) {
	const text = "@daily first\nPATH=/second\n@daily second\nPATH=/third\n@daily third\n"
	e := pathEditor(t, text)
	scopes := e.PathScopes()
	_, err := e.ProposePathReset(scopes[0])
	require.ErrorContains(t, err, "no PATH")
	_, err = e.ProposePathReset(scopes[2])
	require.ErrorContains(t, err, "preceding PATH")
	edit, err := e.ProposePathReset(scopes[1])
	require.NoError(t, err)
	require.Equal(t, strings.Replace(text, "PATH=/second\n", "", 1), proposedDocument(edit).content())
	require.False(t, e.Dirty())
	e = pathEditor(t, "# gotab: 550e8400-e29b-41d4-a716-446655440001 Stray\nPATH=/bin\n@daily task\n")
	_, err = e.ProposePathReset(e.PathScopes()[0])
	require.ErrorContains(t, err, "header")
}

func TestStagePathRejectsInterveningJobEdit(t *testing.T) {
	e := pathEditor(t, "PATH=/bin\n@daily example\n")
	prepare := e.PreparePath(e.PathScopes()[0], []string{t.TempDir()}, false)
	require.NoError(t, e.Toggle(e.Jobs()[0].ID))
	edit, err := prepare()
	require.NoError(t, err)
	require.ErrorContains(t, e.StagePath(edit), "stale")
	require.True(t, e.Jobs()[0].Stopped)
	require.Equal(t, "/bin", e.PathScopes()[0].Value)
}
