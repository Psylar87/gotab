package cron

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPathScopes(t *testing.T) {
	const text = "  # PATH=/ignored\r\n" +
		"@daily PATH=/inline example\r\n" +
		" PATH \t= '/My Tools::/bin:$PATH' \r\n" +
		"MAILTO=\"\"\n" +
		"# gotab: 550e8400-e29b-41d4-a716-446655440001 Backup\r\n" +
		"# gotab-paused: @daily backup\r\n" +
		"@unsupported opaque\n" +
		"PATH=\"unterminated\n" +
		"@reboot echo PATH=/inline\n" +
		"PATH=\n" +
		"@daily example\n" +
		"PATH=/next\n" +
		"PATH=/next"
	f := &fakeBackend{text: text}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	jobs := e.Jobs()
	require.Len(t, jobs, 4)
	require.True(t, jobs[1].Stopped)
	scopes := e.PathScopes()
	require.Equal(t, []PathScope{
		{JobIDs: []string{jobs[0].ID}},
		{Line: 3, Value: "/My Tools::/bin:$PATH", JobIDs: []string{jobs[1].ID, jobs[2].ID}, UnknownLines: []int{7, 8}},
		{Line: 10, JobIDs: []string{jobs[3].ID}},
		{Line: 12, Value: "/next"},
		{Line: 13, Value: "/next"},
	}, scopes)
	require.Equal(t, "/usr/bin:/bin", scopes[0].DraftValue())
	require.Empty(t, scopes[2].DraftValue())
	for _, scope := range scopes {
		for _, id := range scope.JobIDs {
			env, err := e.Environment(id)
			require.NoError(t, err)
			value, declared := env["PATH"]
			require.Equal(t, scope.Line != 0, declared)
			require.Equal(t, scope.Value, value)
		}
	}
	require.Equal(t, text, e.content())
	require.False(t, e.Dirty())
	require.Empty(t, e.Changes())
	require.NoError(t, e.Save())
	require.Empty(t, f.backups)
	require.Zero(t, f.installs)
}

func TestPathScopeDefaultsAndReload(t *testing.T) {
	f := &fakeBackend{}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	for _, text := range []string{"", "# PATH=/ignored\n\npath=/lowercase\n", "SHELL=/bin/sh"} {
		f.text = text
		require.NoError(t, e.Reload())
		require.Equal(t, []PathScope{{}}, e.PathScopes())
		require.Equal(t, "/usr/bin:/bin", e.PathScopes()[0].DraftValue())
		require.Equal(t, text, e.content())
	}
	f.text = "# note\r\n\t\r\nSHELL=/bin/sh\nPATH=\"/bin:/tools # literal\""
	require.NoError(t, e.Reload())
	require.Equal(t, []PathScope{{Line: 4, Value: "/bin:/tools # literal"}}, e.PathScopes())
	require.Equal(t, "/bin:/tools # literal", e.PathScopes()[0].DraftValue())
	require.False(t, e.Dirty())
}

func TestPathScopesFollowDraft(t *testing.T) {
	f := &fakeBackend{text: "@daily example\nPATH=/last"}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	id := e.Jobs()[0].ID
	before := e.PathScopes()
	require.NoError(t, e.Toggle(id))
	require.Equal(t, 3, e.PathScopes()[1].Line)
	require.NoError(t, e.Put("", "New", "example", "@daily"))
	newID := e.Jobs()[1].ID
	require.Equal(t, []string{newID}, e.PathScopes()[1].JobIDs)
	require.NoError(t, e.Delete(id))
	require.Equal(t, []PathScope{{Line: 1, Value: "/last", JobIDs: []string{newID}}}, e.PathScopes())
	require.Equal(t, []PathScope{{JobIDs: []string{id}}, {Line: 2, Value: "/last"}}, before)
	require.Zero(t, f.installs)
}
