package cron

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNativePreview(t *testing.T) {
	// Friday after business hours. All times fixed to avoid host TZ and clock dependencies.
	now := time.Date(2026, time.January, 2, 18, 0, 0, 0, time.UTC)
	for _, tc := range []struct{ schedule, next, description string }{
		{"0 0 * * 7", "Jan 04 00:00", "Runs every Sunday at 12:00 AM"},
		{"0 0 * * 5-7/2", "Jan 04 00:00", "Runs on Sunday and Friday at 12:00 AM"},
		{"0 0 * * 6,7", "Jan 03 00:00", "Runs on weekends at 12:00 AM"},
		{"0 9-17 * * MON-FRI", "Jan 05 09:00", "Runs hourly from 9:00 AM through 5:00 PM on weekdays"},
		{"0 0 1 FEB *", "Feb 01 00:00", "Runs on February 1 at 12:00 AM"},
		{"15,45 9-17/2 * jan,mar mon-fri", "Jan 05 09:15", ""},
	} {
		t.Run(tc.schedule, func(t *testing.T) {
			spec, err := parseSchedule(tc.schedule)
			require.NoError(t, err)
			require.Equal(t, tc.next, spec.Next(now).Format("Jan 02 15:04"))
			if tc.description != "" {
				require.Equal(t, tc.description, HumanReadable(tc.schedule))
			}
		})
	}
	for expr, field := range map[string]string{
		"1,,2 * * * *": "minute", "0 25 * * *": "hour", "0 0 32 * *": "day of month",
		"0 0 1 XYZ *": "month", "0 0 * * 8": "weekday", "0 0 * * 5-7/0": "weekday",
		"0 0 * * 7-1": "weekday", "0 0 * * 1,": "weekday", "*-3 * * * *": "minute",
	} {
		require.ErrorContains(t, ValidateSchedule(expr), field)
	}
}

func TestMixedDocumentSingleEdit(t *testing.T) {
	data, err := os.ReadFile("testdata/mixed.crontab")
	require.NoError(t, err)
	original := string(data)
	f := &fakeBackend{text: original}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	jobs := e.Jobs()
	require.Len(t, jobs, 6)
	require.Equal(t, "report.py", jobs[0].Name)
	require.Equal(t, "Cleanup", jobs[5].Name)
	require.True(t, jobs[5].Stopped)
	require.NotEqual(t, jobs[3].ID, jobs[4].ID)
	require.NoError(t, e.Reload())
	require.Equal(t, jobs, e.Jobs())
	require.NoError(t, e.Toggle(jobs[0].ID))
	require.NoError(t, e.Toggle(jobs[0].ID))
	require.False(t, e.Dirty())
	require.NoError(t, e.Put(jobs[0].ID, jobs[0].Name, jobs[0].Command, "30 9 * * 7"))
	require.NoError(t, e.Save())
	require.Equal(t, strings.Replace(original, "0 9 * * 7", "30 9 * * 7", 1), f.text)
	require.NoError(t, e.Reload())
	require.Equal(t, jobs[0].ID, e.Jobs()[0].ID)
	require.NoError(t, e.Delete(jobs[4].ID))
	require.NoError(t, e.Save())
	require.Equal(t, 1, strings.Count(f.text, "mail user%first line%second line"))
}

func TestDuplicateHeadersAndPause(t *testing.T) {
	const header = "# gotab: 550e8400-e29b-41d4-a716-446655440000 User name\r\n"
	const line = "  @daily\t  /usr/bin/node /opt/script.js  \r\n"
	f := &fakeBackend{text: header + line + header + line}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	jobs := e.Jobs()
	require.Len(t, jobs, 2)
	require.NotEqual(t, jobs[0].ID, jobs[1].ID)
	require.NoError(t, e.Reload())
	require.Equal(t, jobs, e.Jobs())
	require.NoError(t, e.Toggle(jobs[1].ID))
	require.NoError(t, e.Save())
	require.Equal(t, header+line+metadata+jobs[1].ID+" User name\r\n"+paused+line, f.text)
	require.NoError(t, e.Reload())
	require.True(t, e.Jobs()[1].Stopped)
	require.Equal(t, jobs[1].ID, e.Jobs()[1].ID)
}

func TestScriptLabels(t *testing.T) {
	for cmd, want := range map[string]string{
		`python3 "/opt/team files/report.py"`: "report.py",
		`node /opt/site/sync.js --quiet`:      "sync.js",
		`/bin/bash /opt/clean\ files.sh`:      "clean files.sh",
		`sh -c 'echo test'`:                   "sh",
		`docker exec db pg_dump`:              "docker",
		`/usr/local/bin/backup.sh&&echo ok`:   "backup.sh",
	} {
		require.Equal(t, want, executableName(cmd))
	}
}

func FuzzDocumentRoundTrip(f *testing.F) {
	mixed, err := os.ReadFile("testdata/mixed.crontab")
	require.NoError(f, err)
	f.Add(string(mixed))
	f.Add(nativeFixture("echo test"))
	f.Add("PATH=/a::/b\r\n@daily example\nPATH=\nPATH='/My Tools'")
	for _, s := range []string{"", "@daily echo hi", "# disabled\r\n", "0\t0 * * 7\tprintf '\\%s'  \r\n", "*/0 * * * * bad\n", "@reboot x\n# end"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		table := &fakeBackend{text: text}
		e, err := Open(table, table.backup)
		require.NoError(t, err)
		require.False(t, e.Dirty())
		scopes := e.PathScopes()
		require.NotEmpty(t, scopes)
		var ids []string
		for _, scope := range scopes {
			ids = append(ids, scope.JobIDs...)
		}
		jobs := e.Jobs()
		var inherited []string
		for _, job := range jobs {
			if job.CustomPath == "" {
				inherited = append(inherited, job.ID)
			}
		}
		require.Equal(t, inherited, ids)
		// Do not probe arbitrary filesystem paths from fuzz input. Exercise
		// custom PATH toggles with fixed directories in dedicated tests.
		if len(jobs) > 0 && jobs[len(jobs)-1].CustomPath == "" {
			id := jobs[len(jobs)-1].ID
			require.NoError(t, e.Toggle(id))
			require.Len(t, e.Changes(), 1)
			require.NoError(t, e.Toggle(id))
		}
		require.NoError(t, e.Put("", "temporary", "true", "@daily"))
		jobs = e.Jobs()
		newID := jobs[len(jobs)-1].ID
		last := &scopes[len(scopes)-1]
		last.JobIDs = append(last.JobIDs, newID)
		require.Equal(t, scopes, e.PathScopes())
		require.NoError(t, e.Delete(newID))
		require.Empty(t, e.Changes())
		require.Equal(t, text, e.content())
		require.NoError(t, e.Save())
		require.Zero(t, table.installs)
	})
}

const mixedBlock = "# nightly\r\nMAILTO=\"\"\n# @daily disabled\n@unknown opaque\n  0\t2 * * *  echo 同期  \r\n@daily duplicate\n"

func TestLargeDocumentSingleEdit(t *testing.T) {
	half := strings.Repeat(mixedBlock, 500)
	original := half + mixedBlock + half + "# no final newline"
	table := &fakeBackend{text: original}
	e, err := Open(table, table.backup)
	require.NoError(t, err)
	jobs := e.Jobs()
	require.Len(t, jobs, 2002)
	target := jobs[1000]
	require.NoError(t, e.Put(target.ID, target.Name, target.Command, "@weekly"))
	require.Len(t, e.Changes(), 1)
	require.NoError(t, e.Save())
	require.Equal(t, []string{original}, table.backups)
	require.Equal(t, half+strings.Replace(mixedBlock, "0\t2 * * *", "@weekly", 1)+half+"# no final newline", table.text)
	require.NoError(t, e.Reload())
	require.Equal(t, target.ID, e.Jobs()[1000].ID)
	require.Empty(t, e.Changes())
}

func BenchmarkLargeDocument(b *testing.B) {
	table := &fakeBackend{text: strings.Repeat(mixedBlock, 1000)}
	b.Run("Open", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := Open(table, table.backup); err != nil {
				b.Fatal(err)
			}
		}
	})
	e, err := Open(table, table.backup)
	require.NoError(b, err)
	require.NoError(b, e.Toggle(e.Jobs()[1000].ID))
	b.Run("Changes", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if len(e.Changes()) != 1 {
				b.Fatal("expected one pending job")
			}
		}
	})
}
