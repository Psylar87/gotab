package cron

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestZoneScope(t *testing.T) {
	const text = `TZ=Asia/Tokyo
@daily one
CRON_TZ=America/New_York
@daily two
TZ=Europe/London
@daily three
CRON_TZ=Invalid/Zone
@daily four
CRON_TZ=""
@daily five
`
	f := &fakeBackend{text: text}
	e, err := Open(f, f.backup)
	require.NoError(t, err)
	e.zones = zonePolicy{system: time.UTC, cronTZ: true}
	jobs := e.Jobs()
	require.Len(t, jobs, 5)
	now := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	for i, want := range []string{"Jan 02 00:00 UTC", "Jan 01 00:00 EST", "Jan 01 00:00 EST", "", "Jan 02 00:00 UTC"} {
		next, err := jobs[i].NextRunAt(now)
		require.NoError(t, err)
		if want == "" {
			require.True(t, next.IsZero())
			require.Contains(t, jobs[i].Zone.Note, "Invalid CRON_TZ")
		} else {
			require.Equal(t, want, next.Format("Jan 02 15:04 MST"))
		}
	}
	e.zones.cronTZ = false
	for _, job := range e.Jobs() {
		require.Equal(t, time.UTC, job.Zone.Location)
	}
	require.Contains(t, e.Jobs()[1].Zone.Note, "ignored")
	require.False(t, e.Dirty())
	require.Equal(t, text, e.content())
}

func TestPreviewDST(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)
	j := CronJob{Zone: ScheduleZone{Location: loc}}
	for _, tc := range []struct{ expr, after, want string }{
		{"30 2 * * *", "2026-03-08T05:00:00Z", "2026-03-09T02:30:00-04:00"},
		{"30 1 * * *", "2026-11-01T04:00:00Z", "2026-11-01T01:30:00-04:00"},
		{"30 1 * * *", "2026-11-01T05:30:00Z", "2026-11-01T01:30:00-05:00"},
		{"0 9 * * *", "2026-03-07T14:00:00Z", "2026-03-08T09:00:00-04:00"},
	} {
		j.Schedule = tc.expr
		now, err := time.Parse(time.RFC3339, tc.after)
		require.NoError(t, err)
		next, err := j.NextRunAt(now)
		require.NoError(t, err)
		require.Equal(t, tc.want, next.Format(time.RFC3339))
	}
}
