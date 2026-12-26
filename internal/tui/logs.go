package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/Psylar87/gotab/internal/logger"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type logPanel struct {
	id, name     string
	data         logger.Log
	header, rows []string
	offset, page int
}

func formatDuration(d time.Duration) string {
	switch {
	case d < time.Millisecond:
		return "<1 ms"
	case d < time.Second:
		return fmt.Sprintf("%.2f ms", float64(d)/float64(time.Millisecond))
	case d < time.Minute:
		return fmt.Sprintf("%.2f s", d.Seconds())
	default:
		return d.Round(time.Second).String()
	}
}

func (p *logPanel) status(s *styles) string {
	switch {
	case p.data.Running:
		return s.info.Render("Running")
	case !p.data.Available:
		return ""
	case p.data.Run == nil:
		return s.secondary.Render("Unknown")
	case p.data.Run.Success:
		return s.success.Render("✓ Success")
	default:
		return s.failure.Render("✗ Failed")
	}
}

func (p *logPanel) details(s *styles, w int) []string {
	run := p.data.Run
	if run == nil {
		return nil
	}
	var lines []string
	add := func(label, value string) {
		for _, part := range strings.Split(ansi.Hardwrap(terminalText(value), w-11, true), "\n") {
			lines = append(lines, s.secondary.Render(fitToWidth(label, 11))+part)
			label = ""
		}
	}
	stamp := run.Started.Local()
	layout := "Jan 2, 2006 at 3:04:05 PM MST"
	if w < 45 {
		layout = "2006-01-02 15:04:05 MST"
	}
	add("Executed", stamp.Format(layout))
	add("Duration", formatDuration(run.Duration))
	if code, ok := run.ExitCode(); ok {
		add("Exit code", fmt.Sprint(code))
	} else if run.Error != "" {
		add("Error", run.Error)
	}
	return lines
}

// Rebuild cached lines on open, resize or theme change. Sanitize before styling.
func (m *Model) layoutLogs() {
	p, s := &m.logs, m.styles
	w, h := m.contentAreaSize()
	if w < 24 || h < 6 {
		return
	}
	atEnd := p.offset > 0 && p.offset+p.page == len(p.rows)
	status := p.status(s)
	name := fitToWidth(terminalText(p.name), w-lipgloss.Width(status)-1)
	p.header = []string{s.name.Render(name) + " " + status}
	rule := s.border.Render(strings.Repeat("─", w))
	details := p.details(s, w)
	p.rows = nil
	if h >= len(details)+8 {
		if len(details) > 0 {
			p.header = append(p.header, "")
			p.header = append(p.header, details...)
		}
		p.header = append(p.header, rule)
	} else {
		// Keep at least three output rows accessible in short terminals.
		p.rows = append(p.rows, details...)
	}
	addStream := func(title, stream string) {
		if stream == "" {
			return
		}
		if len(p.rows) > 0 {
			p.rows = append(p.rows, "")
		}
		p.rows = append(p.rows, title)
		for _, line := range strings.Split(strings.TrimSuffix(stream, "\n"), "\n") {
			text := terminalText(strings.ReplaceAll(strings.TrimSuffix(line, "\r"), "\t", "    "))
			p.rows = append(p.rows, strings.Split(ansi.Hardwrap(text, w, true), "\n")...)
		}
	}
	addStream(s.info.Bold(true).Render("Standard Output"), p.data.Stdout)
	addStream(s.failure.Bold(true).Render("Standard Error"), p.data.Stderr)
	if p.data.Stdout == "" && p.data.Stderr == "" {
		message := "No output was produced."
		switch {
		case p.data.Running:
			message = "Waiting for output…"
		case !p.data.Available:
			message = "No logs available"
		case p.data.Run == nil:
			message = "No output available."
		}
		p.rows = append(p.rows, s.secondary.Render(message))
	}
	p.page = h - len(p.header) - 2
	if atEnd {
		p.offset = len(p.rows)
	}
	p.clamp()
}

func (p *logPanel) clamp() {
	p.offset = max(0, min(p.offset, len(p.rows)-p.page))
}

func (p *logPanel) scroll(key string) {
	switch key {
	case "up", "k":
		p.offset--
	case "down", "j":
		p.offset++
	case "pgup":
		p.offset -= p.page
	case "pgdown":
		p.offset += p.page
	case "home":
		p.offset = 0
	case "end":
		p.offset = len(p.rows)
	}
	p.clamp()
}

func (p *logPanel) render(s *styles, w int) string {
	end := min(p.offset+p.page, len(p.rows))
	lines := append([]string{}, p.header...)
	lines = append(lines, p.rows[p.offset:end]...)
	help := s.key.Render("Esc") + s.secondary.Render(" Back")
	if len(p.rows) > p.page {
		scroll := s.key.Render("↑↓") + s.secondary.Render(" Scroll")
		if w >= 60 {
			scroll += "   " + s.key.Render("PgUp/PgDn") + s.secondary.Render(" Page") +
				"   " + s.key.Render("Home/End") + s.secondary.Render(" Jump")
		}
		help = scroll + "   " + help
		position := fmt.Sprintf("%d–%d/%d", p.offset+1, end, len(p.rows))
		if gap := w - lipgloss.Width(help) - len([]rune(position)); gap >= 2 {
			help += strings.Repeat(" ", gap) + s.secondary.Render(position)
		}
	}
	lines = append(lines, s.border.Render(strings.Repeat("─", w)), help)
	return strings.Join(lines, "\n")
}
