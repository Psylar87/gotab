package tui

import "github.com/charmbracelet/lipgloss"

const (
	statusColWidth   = 7
	nameColWidth     = 23
	scheduleColWidth = 27
	nextRunColWidth  = 16
	tableRowWidth    = 1 + 1 + statusColWidth + 1 + nameColWidth + 1 + scheduleColWidth + 1 + nextRunColWidth
)

func (m *Model) View() string {
	var body string

	switch m.CurrentView {
	case ViewAdd:
		body = m.renderAddForm()
	case ViewEdit:
		body = m.renderEditForm()
	case ViewLogs:
		body = m.renderLogs()
	case ViewConfirm:
		body = m.renderConfirm()
	default:
		body = m.renderList()
	}

	panel := StyleBorder.Padding(1, 2).Render(body)
	if m.Width <= 0 || m.Height <= 0 {
		return lipgloss.NewStyle().Background(lipgloss.Color(mochaBase)).Render(panel)
	}

	return lipgloss.Place(
		m.Width,
		m.Height,
		lipgloss.Center,
		lipgloss.Center,
		panel,
		lipgloss.WithWhitespaceChars(" "),
		lipgloss.WithWhitespaceForeground(lipgloss.Color(mochaBase)),
		lipgloss.WithWhitespaceBackground(lipgloss.Color(mochaBase)),
	)
}
