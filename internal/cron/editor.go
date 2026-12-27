package cron

import (
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

var ErrExternalChange = errors.New("crontab changed externally; reload before saving")

// Editor stages changes in memory. Only Save installs a new crontab.
type Editor struct {
	backend       Backend
	backup        func(string) error
	base          string
	original      map[string]entry
	order         []string
	entries       []entry
	originalPaths []PathScope
	zones         zonePolicy
}

func Open(backend Backend, backup func(string) error) (*Editor, error) {
	e := &Editor{backend: backend, backup: backup, zones: hostPolicy()}
	if err := e.Reload(); err != nil {
		return nil, err
	}
	return e, nil
}

func (e *Editor) Reload() error {
	text, err := e.backend.Read()
	if err != nil {
		return fmt.Errorf("read crontab: %w", err)
	}
	e.entries = parseDocument(text)
	e.checkpoint(text)
	return nil
}

func (e *Editor) Jobs() []*CronJob {
	var jobs []*CronJob
	zone := e.zones.resolve("")
	for _, line := range e.entries {
		if line.job != nil {
			job := *line.job
			job.Zone = zone
			jobs = append(jobs, &job)
		} else if key, value, ok := declaration(line.raw); ok && key == "CRON_TZ" {
			zone = e.zones.resolve(value)
		}
	}
	return jobs
}

// AppendZone includes declarations after the last job, where Put appends.
func (e *Editor) AppendZone() ScheduleZone {
	for i := len(e.entries) - 1; i >= 0; i-- {
		line := e.entries[i]
		if line.job == nil {
			if key, value, ok := declaration(line.raw); ok && key == "CRON_TZ" {
				return e.zones.resolve(value)
			}
		}
	}
	return e.zones.resolve("")
}

func (e *Editor) find(id string) (int, error) {
	for i, line := range e.entries {
		if line.job != nil && line.job.ID == id {
			return i, nil
		}
	}
	return -1, errors.New("job no longer exists")
}

func (e *Editor) Put(id, name, command, schedule string) error {
	for _, value := range []string{name, command, schedule} {
		if strings.ContainsAny(value, "\r\n\x00") {
			return errors.New("job fields must be single lines")
		}
	}
	name = strings.TrimSpace(name)
	schedule = strings.TrimSpace(schedule)
	if name == "" || strings.TrimSpace(command) == "" {
		return errors.New("name and command are required")
	}
	if err := ValidateSchedule(schedule); err != nil {
		return err
	}
	job := NewJob(name, command, schedule)
	if id == "" {
		job.ID = uuid.NewString()
		line := entry{job: job, separator: " ", ending: "\n", managed: true}
		line.render()
		e.entries = append(e.entries, line)
		return nil
	}
	i, err := e.find(id)
	if err != nil {
		return err
	}
	old := e.entries[i].job
	if old.Name == name && old.Command == command && old.Schedule == schedule {
		return nil
	}
	job.ID, job.Stopped = id, old.Stopped
	job.CustomPath, job.PathMismatch = old.CustomPath, old.PathMismatch
	if job.CustomPath != "" && strings.HasPrefix(strings.TrimLeft(command, " \t"), "-") {
		return errors.New("cannot prefix a possible cron command option")
	}
	return e.replace(i, job)
}

func (e *Editor) Toggle(id string) error {
	i, err := e.find(id)
	if err != nil {
		return err
	}
	job := *e.entries[i].job
	job.Stopped = !job.Stopped
	return e.replace(i, &job)
}

func (e *Editor) Delete(id string) error {
	i, err := e.find(id)
	if err != nil {
		return err
	}
	e.entries = append(e.entries[:i], e.entries[i+1:]...)
	return nil
}

func (e *Editor) content() string {
	var b strings.Builder
	for i, line := range e.entries {
		if i > 0 && !strings.HasSuffix(e.entries[i-1].raw, "\n") {
			b.WriteByte('\n')
		}
		b.WriteString(line.raw)
	}
	return b.String()
}

func (e *Editor) Dirty() bool { return e.content() != e.base }

// CheckExternal compares the installed text with the last load or save.
// A value receiver snapshots the baseline before a background read starts.
// Neither the draft nor the installed table is changed by this check.
func (e Editor) CheckExternal() error {
	current, err := e.backend.Read()
	if err != nil {
		return fmt.Errorf("check crontab: %w", err)
	}
	if current != e.base {
		return ErrExternalChange
	}
	return nil
}

func (e *Editor) Backup() error {
	text, err := e.backend.Read()
	if err != nil {
		return fmt.Errorf("read crontab: %w", err)
	}
	return e.backup(text)
}

func (e *Editor) Save() error {
	if err := e.CheckExternal(); err != nil {
		return err
	}
	text := e.content()
	if text == e.base {
		return nil
	}
	if err := e.checkJobPathBindings(text); err != nil {
		return err
	}
	if err := e.validatePaths(); err != nil {
		return err
	}
	if err := e.backup(e.base); err != nil {
		return fmt.Errorf("backup failed: %w", err)
	}
	if err := e.validatePaths(); err != nil {
		return err
	}
	// Creating the snapshot may take time. Narrow the race before crontab -;
	// native crontab does not provide an atomic compare-and-install.
	if err := e.CheckExternal(); err != nil {
		return err
	}
	if err := e.backend.Install(text); err != nil {
		return fmt.Errorf("install crontab: %w", err)
	}
	e.checkpoint(text)
	return nil
}
