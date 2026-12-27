package cron

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// ScheduleZone is preview-only. It never changes the process environment
// or the text installed by the editor.
type ScheduleZone struct {
	Location *time.Location
	Display  *time.Location
	Note     string
}

type zonePolicy struct {
	system  *time.Location
	display *time.Location
	cronTZ  bool
	assumed bool
}

func hostPolicy() zonePolicy {
	p := zonePolicy{system: SystemLocation()}
	if enabled, err := strconv.ParseBool(os.Getenv("GOTAB_CRON_TZ")); err == nil {
		p.cronTZ = enabled
	} else if runtime.GOOS == "linux" {
		// Debian's classic cron does not implement Cronie's CRON_TZ.
		// A launcher name alone cannot identify the running daemon.
		p.cronTZ = executable("/usr/sbin/crond") && !executable("/usr/sbin/cron")
		p.assumed = true
	}
	return p
}

// SystemLocation reads the current OS zone independently of user preferences.
func SystemLocation() *time.Location {
	// time.Local can be overridden by the terminal's TZ. Prefer the OS file.
	const localtime = "/etc/localtime"
	if target, err := filepath.EvalSymlinks(localtime); err == nil {
		if _, name, ok := strings.Cut(target, "/zoneinfo/"); ok {
			if loc, err := time.LoadLocation(name); err == nil {
				return loc
			}
		}
	}
	if data, err := os.ReadFile(localtime); err == nil {
		if loc, err := time.LoadLocationFromTZData("System", data); err == nil {
			return loc
		}
	}
	return time.Local
}

func (e *Editor) SetDisplayZone(loc *time.Location) { e.zones.display = loc }

func (e *Editor) RefreshSystemZone(loc *time.Location) bool {
	if reflect.DeepEqual(loc, e.zones.system) {
		return false
	}
	e.zones.system = loc
	return true
}

func (p zonePolicy) resolve(name string) ScheduleZone {
	zone := ScheduleZone{Location: p.system, Display: p.display}
	if name == "" {
		return zone
	}
	if !p.cronTZ {
		zone.Note = "CRON_TZ ignored in preview; using system time"
		return zone
	}
	zone.Display = nil
	loc, err := time.LoadLocation(name)
	if err != nil || name == "Local" {
		zone.Location = nil
		zone.Note = "Invalid CRON_TZ; check the IANA zone name"
		return zone
	}
	zone.Location = loc
	if p.assumed {
		zone.Note = "Preview assumes cron supports CRON_TZ"
	}
	return zone
}

// NextRunAt uses wall-clock matches in the scheduling zone. Upcoming times
// keep that location so callers can display the abbreviation at execution.
func (j CronJob) NextRunAt(now time.Time) (time.Time, error) {
	if j.Stopped || j.Schedule == "@reboot" || j.Zone.Location == nil {
		return time.Time{}, nil
	}
	spec, err := parseSchedule(j.Schedule)
	if err != nil {
		return time.Time{}, err
	}
	return spec.Next(now.In(j.Zone.Location)), nil
}
