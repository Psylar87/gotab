package cron

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

// Use the parser's expanded fields so ranges and lists are ordered and deduplicated.
func describeTimes(schedule string, spec *cron.SpecSchedule) string {
	fields := strings.Fields(schedule)
	days := "every day"
	switch {
	case fields[2] != "*" || fields[3] != "*":
		if fields[4] != "*" {
			return ""
		}
		day, err := strconv.Atoi(fields[2])
		if err != nil || day < 1 {
			return ""
		}
		var months []string
		for month := time.January; month <= time.December; month++ {
			if spec.Month&(1<<month) != 0 {
				months = append(months, fmt.Sprintf("%s %d", month, day))
			}
		}
		if len(months) == 0 || len(months) > 4 {
			return ""
		}
		days = "on " + joinList(months)
	case fields[4] == "*":
	case spec.Dow == 0b0111110:
		days = "on weekdays"
	case spec.Dow == 0b1000001:
		days = "on weekends"
	default:
		var names []string
		for d := range 7 {
			if spec.Dow&(1<<d) != 0 {
				names = append(names, time.Weekday(d).String())
			}
		}
		if len(names) == 0 {
			return ""
		}
		days = "on " + joinList(names)
	}
	if first, last, ok := strings.Cut(fields[1], "-"); ok && fields[0] == "0" {
		from, e1 := strconv.Atoi(first)
		to, e2 := strconv.Atoi(last)
		if e1 == nil && e2 == nil && from < to {
			return fmt.Sprintf("Runs hourly from %s through %s %s", clock(from, 0), clock(to, 0), days)
		}
	}
	if fields[1] == "*" {
		interval := "every minute"
		if fields[0] != "*" {
			step, err := strconv.Atoi(strings.TrimPrefix(fields[0], "*/"))
			if !strings.HasPrefix(fields[0], "*/") || err != nil || step < 1 || 60%step != 0 {
				return ""
			}
			if step > 1 {
				interval = fmt.Sprintf("every %d minutes", step)
			}
		}
		if days == "every day" {
			return "Runs " + interval
		}
		return "Runs " + interval + " " + days
	}
	var clocks []string
	for h := range 24 {
		if spec.Hour&(1<<h) == 0 {
			continue
		}
		for m := range 60 {
			if spec.Minute&(1<<m) != 0 {
				if len(clocks) == 6 {
					return ""
				}
				clocks = append(clocks, clock(h, m))
			}
		}
	}
	if len(clocks) == 0 {
		return ""
	}
	return "Runs " + days + " at " + joinList(clocks)
}

func clock(hour, minute int) string {
	return time.Date(2000, 1, 1, hour, minute, 0, 0, time.UTC).Format("3:04 PM")
}

func joinList(values []string) string {
	if len(values) == 1 {
		return values[0]
	}
	last := len(values) - 1
	return strings.Join(values[:last], ", ") + " and " + values[last]
}
