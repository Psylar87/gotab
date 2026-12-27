package tui

import (
	"slices"
	"strings"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/Psylar87/gotab/internal/pathlist"
	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type field int

const (
	name field = iota
	command
	expression
	frequency
	weekday
	monthDay
	hour
	minute
	jobPath
)

type jobForm struct {
	inputs   [3]textinput.Model
	initial  [3]string
	active   field
	preset   cron.Preset
	original *cron.CronJob
	zone     cron.ScheduleZone
	problem  string
	digit    string
	path     *pathlist.Result
}

func (m *Model) beginForm(job *cron.CronJob) {
	m.CurrentView = ViewAdd
	f := jobForm{original: job}
	for i := range f.inputs {
		input := textinput.New()
		input.Prompt = ""
		input.Cursor.SetMode(cursor.CursorStatic)
		input.TextStyle = m.styles.text
		f.inputs[i] = input
	}
	if job == nil {
		f.preset = cron.Preset{Hour: m.settings.Hour, Minute: m.settings.Minute, Weekday: 1, MonthDay: 1}
		switch m.settings.Frequency {
		case "hourly":
			f.preset.Frequency = cron.Hourly
		case "weekly":
			f.preset.Frequency = cron.Weekly
		case "monthly":
			f.preset.Frequency = cron.Monthly
		case "reboot":
			f.preset.Frequency = cron.Reboot
		case "custom":
			f.preset.Frequency = cron.Custom
		}
		f.zone = m.editor.AppendZone()
	} else {
		f.zone = job.Zone
		m.CurrentView = ViewEdit
		f.inputs[name].SetValue(job.Name)
		f.inputs[command].SetValue(job.Command)
		f.preset = cron.ParsePreset(job.Schedule)
		f.inputs[expression].SetValue(job.Schedule)
		for i := range f.inputs {
			f.initial[i] = f.inputs[i].Value()
		}
	}
	m.form = f
	m.resizeForm()
	m.form.focus(name)
}

func (m *Model) resizeForm() {
	w, _ := m.contentAreaSize()
	for i := range m.form.inputs {
		in := &m.form.inputs[i]
		in.Width = max(1, w-formIndent-1)
		in.SetCursor(in.Position())
	}
}

func (f *jobForm) fields() []field {
	fields := []field{name, command, jobPath, frequency}
	switch f.preset.Frequency {
	case cron.Custom:
		return append(fields, expression)
	case cron.Reboot:
		return fields
	case cron.Weekly:
		fields = append(fields, weekday)
	case cron.Monthly:
		fields = append(fields, monthDay)
	case cron.Hourly:
		return append(fields, minute)
	}
	return append(fields, hour, minute)
}

func (f *jobForm) focus(next field) {
	f.digit = ""
	f.active = next
	for i := range f.inputs {
		if field(i) == next {
			f.inputs[i].Focus()
		} else {
			f.inputs[i].Blur()
		}
	}
}

// Text inputs sanitize tabs for display. An untouched field must retain the
// original bytes, especially whitespace inside quoted commands.
func (f *jobForm) value(id field) string {
	value := f.inputs[id].Value()
	if f.original != nil && f.initial[id] == value {
		switch id {
		case name:
			return f.original.Name
		case command:
			return f.original.Command
		case expression:
			return f.original.Schedule
		}
	}
	return value
}

func (f *jobForm) schedule() string {
	if f.preset.Frequency == cron.Custom {
		return strings.TrimSpace(f.value(expression))
	}
	text := f.preset.Expression()
	// Preserve shortcuts and original spacing on edits unrelated to time.
	if f.original != nil && cron.ParsePreset(f.original.Schedule).Expression() == text {
		return f.original.Schedule
	}
	return text
}

func (f *jobForm) adjust(key string) {
	step := 0
	switch key {
	case "up", "left":
		step = -1
	case "down", "right", " ":
		step = 1
	}
	p := &f.preset
	var value *int
	low, high := 0, 59
	switch f.active {
	case frequency:
		count := int(cron.Custom) + 1
		p.Frequency = cron.Frequency((int(p.Frequency) + step + count) % count)
		return
	case weekday:
		value, high = &p.Weekday, 6
	case monthDay:
		value, low, high = &p.MonthDay, 1, 31
	case hour:
		value, high = &p.Hour, 23
	case minute:
		value = &p.Minute
	}
	if step != 0 {
		f.digit = ""
		size := high - low + 1
		*value = low + (*value-low+step+size)%size
	} else if len(key) == 1 && key[0] >= '0' && key[0] <= '9' {
		n := int(key[0] - '0')
		if f.digit != "" {
			n += int(f.digit[0]-'0') * 10
			f.digit = ""
		} else if n*10 <= high {
			f.digit = key
		}
		if n >= low && n <= high {
			*value = n
		}
	}
}

func (m *Model) updateForm(msg tea.Msg) tea.Cmd {
	f := &m.form
	if k, ok := msg.(tea.KeyMsg); ok {
		f.problem = ""
		switch key := k.String(); key {
		case "esc", "ctrl+c":
			m.CurrentView = ViewList
			return nil
		case "tab", "shift+tab":
			fields := f.fields()
			delta := 1
			if key == "shift+tab" {
				delta = -1
			}
			f.focus(fields[(slices.Index(fields, f.active)+delta+len(fields))%len(fields)])
			return nil
		case "enter":
			if f.active == jobPath {
				return m.openJobPaths()
			}
			if f.preset.Frequency == cron.Custom && f.schedule() == "" {
				f.focus(expression)
				f.problem = "Enter a cron expression or shortcut"
				return nil
			}
			id := ""
			if f.original != nil {
				id = f.original.ID
			}
			var err error
			if f.path == nil {
				err = m.editor.Put(id, f.value(name), f.value(command), f.schedule())
			} else if m.external.changed {
				f.problem = "Crontab changed externally. Reload before staging."
				return nil
			} else {
				err = m.editor.PutWithPath(id, f.value(name), f.value(command), f.schedule(), *f.path)
			}
			if err != nil {
				f.problem = err.Error()
				return nil
			}
			m.ReloadJobs()
			if id == "" {
				m.SelectedIndex = len(m.Jobs) - 1
			}
			m.CurrentView = ViewList
			return nil
		default:
			if f.active == jobPath {
				if key == "right" || key == " " {
					return m.openJobPaths()
				}
				return nil
			}
			// Allow typing directly into a blank Custom schedule. Space
			// still cycles frequencies; existing expressions need Tab.
			if f.active == frequency && f.preset.Frequency == cron.Custom &&
				f.inputs[expression].Value() == "" && k.Type == tea.KeyRunes && key != " " && !k.Alt {
				f.focus(expression)
			}
			if f.active >= frequency {
				f.adjust(key)
				return nil
			}
			if strings.ContainsAny(string(k.Runes), "\r\n") {
				f.problem = "Paste a single line"
				return nil
			}
		}
	}
	if f.active < frequency {
		var cmd tea.Cmd
		f.inputs[f.active], cmd = f.inputs[f.active].Update(msg)
		return cmd
	}
	return nil
}
