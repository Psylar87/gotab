package cron

import "testing"

func TestPresetSchedules(t *testing.T) {
	for _, tc := range []struct {
		input, want, description string
	}{
		{"0 2 * * *", "0 2 * * *", "Runs every day at 2:00 AM"},
		{"@daily", "0 0 * * *", "Runs every day at 12:00 AM"},
		{"15 * * * *", "15 * * * *", "Runs every hour at minute 15"},
		{"5 12 * * 3", "5 12 * * 3", "Runs every Wednesday at 12:05 PM"},
		{"50 23 31 * *", "50 23 31 * *", "Runs on day 31 of each month at 11:50 PM"},
		{"@reboot", "@reboot", "Runs at system startup"},
		{"0 0,10 * * *", "", "Runs every day at 12:00 AM and 10:00 AM"},
		{"30 8,17 * * MON-FRI", "", "Runs on weekdays at 8:30 AM and 5:30 PM"},
		{"*/15 * * * *", "", "Runs every 15 minutes"},
		{"*/17 * * * *", "", "*/17 * * * *"},
		{"0 9 * * 0,6", "", "Runs on weekends at 9:00 AM"},
	} {
		if got := ParsePreset(tc.input).Expression(); got != tc.want {
			t.Errorf("%s: got expression %q", tc.input, got)
		}
		if got := HumanReadable(tc.input); got != tc.description {
			t.Errorf("%s: got description %q", tc.input, got)
		}
	}
	for _, expr := range []string{"*/5 * * * *", "0 8 * * 1-5", "0 1 1 * 3", "@yearly"} {
		if ParsePreset(expr).Frequency != Custom {
			t.Errorf("%s must stay custom", expr)
		}
	}
}
