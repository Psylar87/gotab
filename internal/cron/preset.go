package cron

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Frequency int

const (
	Daily Frequency = iota
	Hourly
	Weekly
	Monthly
	Reboot
	Custom
)

type Preset struct {
	Frequency                       Frequency
	Hour, Minute, Weekday, MonthDay int
}

// Recognize only schedules that can be represented exactly by the controls.
func ParsePreset(schedule string) Preset {
	custom := Preset{Frequency: Custom, Hour: 2, Weekday: 1, MonthDay: 1}
	if strings.TrimSpace(schedule) == "@reboot" {
		custom.Frequency = Reboot
		return custom
	}
	fields := strings.Fields(normalizeSchedule(schedule))
	if len(fields) != 5 || fields[3] != "*" {
		return custom
	}
	p := custom
	var err error
	p.Minute, err = strconv.Atoi(fields[0])
	if err != nil || p.Minute < 0 || p.Minute > 59 {
		return custom
	}
	if fields[1] == "*" && fields[2] == "*" && fields[4] == "*" {
		p.Frequency = Hourly
		return p
	}
	p.Hour, err = strconv.Atoi(fields[1])
	if err != nil || p.Hour < 0 || p.Hour > 23 {
		return custom
	}
	switch {
	case fields[2] == "*" && fields[4] == "*":
		p.Frequency = Daily
	case fields[2] == "*":
		p.Frequency = Weekly
		p.Weekday, err = strconv.Atoi(fields[4])
		if err != nil || p.Weekday < 0 || p.Weekday > 7 {
			return custom
		}
		p.Weekday %= 7
	case fields[4] == "*":
		p.Frequency = Monthly
		p.MonthDay, err = strconv.Atoi(fields[2])
		if err != nil || p.MonthDay < 1 || p.MonthDay > 31 {
			return custom
		}
	}
	return p
}

func (p Preset) Expression() string {
	switch p.Frequency {
	case Daily:
		return fmt.Sprintf("%d %d * * *", p.Minute, p.Hour)
	case Hourly:
		return fmt.Sprintf("%d * * * *", p.Minute)
	case Weekly:
		return fmt.Sprintf("%d %d * * %d", p.Minute, p.Hour, p.Weekday)
	case Monthly:
		return fmt.Sprintf("%d %d %d * *", p.Minute, p.Hour, p.MonthDay)
	case Reboot:
		return "@reboot"
	}
	return ""
}

func (p Preset) description() string {
	clock := time.Date(2000, 1, 1, p.Hour, p.Minute, 0, 0, time.UTC).Format("3:04 PM")
	switch p.Frequency {
	case Daily:
		return "Runs every day at " + clock
	case Hourly:
		return fmt.Sprintf("Runs every hour at minute %02d", p.Minute)
	case Weekly:
		return fmt.Sprintf("Runs every %s at %s", time.Weekday(p.Weekday), clock)
	case Monthly:
		return fmt.Sprintf("Runs on day %d of each month at %s", p.MonthDay, clock)
	case Reboot:
		return "Runs at system startup"
	}
	return ""
}
