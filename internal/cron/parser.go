package cron

import (
	"fmt"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

var parser = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)

func normalizeSchedule(schedule string) string {
	return expandShortcut(strings.TrimSpace(schedule))
}

func ValidateSchedule(schedule string) error {
	schedule = strings.TrimSpace(schedule)
	if schedule == "" {
		return fmt.Errorf("schedule cannot be empty")
	}

	schedule = normalizeSchedule(schedule)

	_, err := parser.Parse(schedule)
	if err != nil {
		return fmt.Errorf("invalid cron schedule: %w", err)
	}
	return nil
}

func HumanReadable(schedule string) string {
	schedule = normalizeSchedule(schedule)

	parts := strings.Fields(schedule)
	if len(parts) == 1 {
		return strings.ToUpper(schedule)
	}

	spec, err := parser.Parse(schedule)
	if err != nil {
		return "Invalid schedule"
	}

	now := time.Now()
	next := spec.Next(now)
	return next.Format("Mon, 02 Jan 2006 15:04:05 MST")
}

func NextRun(schedule string) (time.Time, error) {
	schedule = normalizeSchedule(schedule)

	spec, err := parser.Parse(schedule)
	if err != nil {
		return time.Time{}, err
	}

	return spec.Next(time.Now()), nil
}

func expandShortcut(schedule string) string {
	schedule = strings.TrimSpace(schedule)

	switch strings.ToLower(schedule) {
	case "@yearly", "@annually":
		return "0 0 1 1 *"
	case "@monthly":
		return "0 0 1 * *"
	case "@weekly":
		return "0 0 * * 0"
	case "@daily", "@midnight":
		return "0 0 * * *"
	case "@hourly":
		return "0 * * * *"
	default:
		return schedule
	}
}

func ToCrontabFormat(job *CronJob) string {
	return fmt.Sprintf("%s %s", job.Schedule, job.Command)
}
