package cron

import (
	"testing"
)

func TestValidateSchedule(t *testing.T) {
	tests := []struct {
		name     string
		schedule string
		wantErr  bool
	}{
		{"valid every minute", "* * * * *", false},
		{"valid daily at midnight", "0 0 * * *", false},
		{"valid hourly", "0 * * * *", false},
		{"valid weekly", "0 0 * * 0", false},
		{"valid monthly", "0 0 1 * *", false},
		{"valid with step", "*/5 * * * *", false},
		{"valid with ranges", "0 9-17 * * 1-5", false},
		{"shortcut yearly", "@yearly", false},
		{"shortcut monthly", "@monthly", false},
		{"shortcut weekly", "@weekly", false},
		{"shortcut daily", "@daily", false},
		{"shortcut hourly", "@hourly", false},
		{"empty schedule", "", true},
		{"invalid schedule", "invalid", true},
		{"invalid too many fields", "* * * * * *", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSchedule(tt.schedule)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateSchedule() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestExpandShortcut(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"@yearly", "0 0 1 1 *"},
		{"@annually", "0 0 1 1 *"},
		{"@monthly", "0 0 1 * *"},
		{"@weekly", "0 0 * * 0"},
		{"@daily", "0 0 * * *"},
		{"@midnight", "0 0 * * *"},
		{"@hourly", "0 * * * *"},
		{"* * * * *", "* * * * *"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := expandShortcut(tt.input)
			if result != tt.expected {
				t.Errorf("expandShortcut(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestToCrontabFormat(t *testing.T) {
	job := &CronJob{
		Schedule: "0 * * * *",
		Command:  "/usr/bin/backup.sh",
	}

	expected := "0 * * * * /usr/bin/backup.sh"
	result := ToCrontabFormat(job)

	if result != expected {
		t.Errorf("ToCrontabFormat() = %q, want %q", result, expected)
	}
}
