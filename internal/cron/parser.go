package cron

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

var parser = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)

func normalizeSchedule(schedule string) string {
	return expandShortcut(strings.TrimSpace(schedule))
}

func ValidateSchedule(schedule string) error {
	if strings.ContainsAny(schedule, "\r\n\x00") {
		return fmt.Errorf("schedule must be a single line")
	}
	if strings.TrimSpace(schedule) == "@reboot" {
		return nil
	}
	_, err := parseSchedule(schedule)
	return err
}

func parseSchedule(schedule string) (*cron.SpecSchedule, error) {
	schedule = normalizeSchedule(schedule)
	if schedule == "" {
		return nil, fmt.Errorf("schedule cannot be empty")
	}
	fields := strings.Fields(schedule)
	if len(fields) != 5 || strings.ContainsAny(schedule, "=?\r\n") {
		return nil, fmt.Errorf("expected five cron fields or a native shortcut")
	}
	labels := [...]string{"minute", "hour", "day of month", "month", "weekday"}
	for i, field := range fields {
		for part := range strings.SplitSeq(field, ",") {
			base, step, hasStep := strings.Cut(part, "/")
			if base == "" || strings.ContainsAny(part, "+") || (strings.Contains(base, "*") && base != "*") {
				return nil, fmt.Errorf("invalid %s list or range: %s", labels[i], field)
			}
			if hasStep {
				n, err := strconv.Atoi(step)
				if err != nil || n <= 0 || (base != "*" && !strings.Contains(base, "-")) {
					return nil, fmt.Errorf("invalid %s step: use */N or a range with a positive step", labels[i])
				}
			}
		}
	}
	weekday, err := normalizeSunday(fields[4])
	if err != nil {
		return nil, err
	}
	fields[4] = weekday
	parsed, err := parser.Parse(strings.Join(fields, " "))
	if err != nil {
		for i, field := range fields {
			probe := []string{"*", "*", "*", "*", "*"}
			probe[i] = field
			if _, fieldErr := parser.Parse(strings.Join(probe, " ")); fieldErr != nil {
				return nil, fmt.Errorf("invalid %s %q: %w", labels[i], field, fieldErr)
			}
		}
		return nil, fmt.Errorf("invalid cron schedule: %w", err)
	}
	spec, ok := parsed.(*cron.SpecSchedule)
	if !ok {
		return nil, fmt.Errorf("unsupported cron schedule")
	}
	return spec, nil
}

// Native cron accepts Sunday as 0 or 7. robfig uses 0..6. Expand ranges
// ending in 7 before mapping Sunday, so e.g. 5-7/2 stays Friday and Sunday.
// Never write this preview representation back to the crontab.
func normalizeSunday(field string) (string, error) {
	if !strings.Contains(field, "7") {
		return field, nil
	}
	parts := strings.Split(field, ",")
	for i, part := range parts {
		base, stepText, hasStep := strings.Cut(part, "/")
		start, end, isRange := strings.Cut(base, "-")
		if !isRange {
			if n, err := strconv.Atoi(start); err == nil && n == 7 {
				parts[i] = "0"
			}
			continue
		}
		if n, err := strconv.Atoi(end); err != nil || n != 7 {
			continue
		}
		first, err := strconv.Atoi(start)
		if err != nil {
			first = -1
			for d := range 7 {
				if strings.EqualFold(start, time.Weekday(d).String()[:3]) {
					first = d
					break
				}
			}
		}
		if first < 0 || first > 7 {
			return "", fmt.Errorf("invalid weekday range %q", part)
		}
		step := 1
		if hasStep {
			step, err = strconv.Atoi(stepText)
			if err != nil || step < 1 {
				return "", fmt.Errorf("invalid weekday step %q", part)
			}
		}
		var days []string
		for d := first; d <= 7; d++ {
			if (d-first)%step == 0 {
				days = append(days, strconv.Itoa(d%7))
			}
		}
		parts[i] = strings.Join(days, ",")
	}
	return strings.Join(parts, ","), nil
}

func HumanReadable(schedule string) string {
	if strings.TrimSpace(schedule) == "@reboot" {
		return "Runs at system startup"
	}
	if p := ParsePreset(schedule); p.Frequency != Custom {
		return p.description()
	}
	spec, err := parseSchedule(schedule)
	if err != nil {
		return "Invalid schedule"
	}
	if text := describeTimes(normalizeSchedule(schedule), spec); text != "" {
		return text
	}
	return schedule
}

func NextRun(schedule string) (time.Time, error) {
	spec, err := parseSchedule(schedule)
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
