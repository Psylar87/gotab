package cron

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEnvironmentFollowsDocumentOrder(t *testing.T) {
	const text = `@daily echo first
  SHELL = /bin/zsh
PATH="/opt/homebrew/bin:/usr/bin"
MAILTO = ""
NOTE='  a=b # literal  '
@hourly echo VAR=not-a-declaration
# SHELL=/bin/bash
export IGNORED=1
SHELL="unterminated
PATH=/usr/local/bin:$PATH
@daily echo third
MAILTO=ops@example.test
`
	f := &fakeBackend{text: strings.ReplaceAll(text, "\n", "\r\n")}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	jobs := e.Jobs()
	require.Len(t, jobs, 3)
	check := func(id string, want map[string]string) {
		t.Helper()
		got, err := e.Environment(id)
		require.NoError(t, err)
		require.Equal(t, want, got)
	}
	check(jobs[0].ID, map[string]string{})
	want := map[string]string{
		"SHELL": "/bin/zsh", "PATH": "/opt/homebrew/bin:/usr/bin",
		"MAILTO": "", "NOTE": "  a=b # literal  ",
	}
	check(jobs[1].ID, want)
	want["PATH"] = "/usr/local/bin:$PATH"
	check(jobs[2].ID, want)
	require.False(t, e.Dirty())
	require.NoError(t, e.Toggle(jobs[2].ID))
	check(jobs[2].ID, want)
	require.NoError(t, e.Put("", "New", "true", "@daily"))
	want["MAILTO"] = "ops@example.test"
	check(e.Jobs()[3].ID, want)
	require.Zero(t, f.installs)
	require.NoError(t, e.Reload())
	require.False(t, e.Dirty())
	_, err = e.Environment("missing")
	require.Error(t, err)
}

func TestEnvironmentPreservesDeclarationsOnSave(t *testing.T) {
	const original = "HOME = '/opt/team files'\nVAR=abc=123\n@daily /bin/run\nPATH=/bin\n"
	f := &fakeBackend{text: original}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	job := e.Jobs()[0]
	require.NoError(t, e.Put(job.ID, job.Name, job.Command, "@weekly"))
	require.NoError(t, e.Save())
	require.Equal(t, strings.Replace(original, "@daily", "@weekly", 1), f.text)
	f.text = "PATH=/usr/bin\n@weekly /bin/run\n"
	require.NoError(t, e.Reload())
	env, err := e.Environment(job.ID)
	require.NoError(t, err)
	require.Equal(t, map[string]string{"PATH": "/usr/bin"}, env)
}
