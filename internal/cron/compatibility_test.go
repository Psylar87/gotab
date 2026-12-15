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
	for _, s := range []string{"", "@daily echo hi", "# disabled\r\n", "0\t0 * * 7\tprintf '\\%s'  \r\n", "*/0 * * * * bad\n", "@reboot x\n# end"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		e := Editor{entries: parseDocument(text)}
		if e.content() != text {
			t.Fatal("round trip changed document")
		}
	})
}
