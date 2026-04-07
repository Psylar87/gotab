package tui

import (
	"fmt"
	"strings"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/charmbracelet/lipgloss"
)

func (m *Model) renderList() string {
	var b strings.Builder
	var table strings.Builder

	helpText := "↑/↓ Navigate | n New | Enter Edit | Space Pause/Resume | d Delete | r Run | i Import | s Save | b Backup | l Logs | q Quit"
	contentWidth := lipgloss.Width(helpText)
	if contentWidth < tableRowWidth {
		contentWidth = tableRowWidth
	}

	b.WriteString(StyleTitle.Render("gotab") + "\n")
	b.WriteString(StyleSubtitle.Render("Manage your cron jobs") + "\n\n")

	if len(m.Jobs) == 0 {
		b.WriteString(StyleInfo.Render("No jobs yet. Press 'n' to add one, or 'i' to import from crontab.") + "\n")
		return b.String()
	}

	headerFG := lipgloss.Color(mochaSubtext1)
	headerBG := lipgloss.Color(mochaBase)
	indicatorCell := lipgloss.NewStyle().Foreground(headerFG).Background(headerBG).Render(" ")
	sep := lipgloss.NewStyle().Background(headerBG).Render(" ")
	statusCell := lipgloss.NewStyle().Foreground(headerFG).Background(headerBG).Render(fmt.Sprintf("%-*s", statusColWidth, "STATUS"))
	nameCell := lipgloss.NewStyle().Foreground(headerFG).Background(headerBG).Render(fmt.Sprintf("%-*s", nameColWidth, "NAME"))
	scheduleCell := lipgloss.NewStyle().Foreground(headerFG).Background(headerBG).Render(fmt.Sprintf("%-*s", scheduleColWidth, "SCHEDULE"))
	nextRunCell := lipgloss.NewStyle().Foreground(headerFG).Background(headerBG).Render(fmt.Sprintf("%-*s", nextRunColWidth, "NEXT RUN"))
	header := indicatorCell + sep + statusCell + sep + nameCell + sep + scheduleCell + sep + nextRunCell

	table.WriteString(header + "\n")

	for i, job := range m.Jobs {
		m.renderJobLine(&table, job, i == m.SelectedIndex)
	}

	centeredTable := lipgloss.PlaceHorizontal(
		contentWidth,
		lipgloss.Center,
		table.String(),
		lipgloss.WithWhitespaceChars(" "),
		lipgloss.WithWhitespaceForeground(lipgloss.Color(mochaBase)),
		lipgloss.WithWhitespaceBackground(lipgloss.Color(mochaBase)),
	)
	b.WriteString(centeredTable)

	if m.ErrMsg != "" {
		b.WriteString("\n" + StyleError.Render("Error: "+m.ErrMsg))
		m.ErrMsg = ""
	}
	if m.InfoMsg != "" {
		b.WriteString("\n" + StyleSuccess.Render(m.InfoMsg))
		m.InfoMsg = ""
	}

	b.WriteString("\n\n")
	b.WriteString(StyleHelp.Render(helpText))

	return b.String()
}

func (m *Model) renderJobLine(b *strings.Builder, job *cron.CronJob, selected bool) {
	statusRaw := "ACTIVE "
	if job.Stopped {
		statusRaw = "PAUSED "
	}

	name := fmt.Sprintf("%-*s", nameColWidth, job.Name)
	schedule := fmt.Sprintf("%-*s", scheduleColWidth, job.Schedule)

	nextRun, err := cron.NextRun(job.Schedule)
	nextRunStr := fmt.Sprintf("%-*s", nextRunColWidth, "N/A")
	if err == nil {
		nextRunStr = fmt.Sprintf("%-*s", nextRunColWidth, nextRun.Format("Mon Jan 2 15:04"))
	}

	rowBG := lipgloss.Color(mochaBase)
	rowFG := lipgloss.Color(mochaText)
	indicator := " "
	if selected {
		rowBG = lipgloss.Color(mochaSurface2)
		indicator = "▌"
	}

	indicatorCell := lipgloss.NewStyle().Foreground(lipgloss.Color(mochaSapphire)).Background(rowBG).Render(indicator)
	sep := lipgloss.NewStyle().Background(rowBG).Render(" ")

	statusStyle := lipgloss.NewStyle().Background(rowBG)
	if job.Stopped {
		statusStyle = statusStyle.Foreground(lipgloss.Color(mochaYellow))
	} else {
		statusStyle = statusStyle.Foreground(lipgloss.Color(mochaGreen))
	}
	statusCell := statusStyle.Render(fmt.Sprintf("%-*s", statusColWidth, statusRaw))

	textCellStyle := lipgloss.NewStyle().Foreground(rowFG).Background(rowBG)
	nameCell := textCellStyle.Render(name)
	scheduleCell := textCellStyle.Render(schedule)
	nextRunCell := textCellStyle.Render(nextRunStr)

	line := indicatorCell + sep + statusCell + sep + nameCell + sep + scheduleCell + sep + nextRunCell
	b.WriteString(line + "\n")
}
