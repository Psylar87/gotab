package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const formHelpText = "↑/↓: Change field | Enter: Save | Esc: Cancel"

func (m *Model) renderAddForm() string {
	return m.renderJobForm("Add New Job")
}

func (m *Model) renderEditForm() string {
	return m.renderJobForm("Edit Job")
}

func (m *Model) renderJobForm(title string) string {
	var b strings.Builder

	b.WriteString(StyleTitle.Render(title) + "\n\n")
	b.WriteString(renderFormLine("Name:", m.FormName, m.FormField == 0) + "\n")
	b.WriteString(renderFormLine("Command:", m.FormCommand, m.FormField == 1) + "\n")
	b.WriteString(renderFormLine("Schedule (cron):", m.FormSchedule, m.FormField == 2) + "\n")

	if m.FormError != "" {
		b.WriteString("\n" + StyleFormError.Render(m.FormError))
	}

	b.WriteString("\n\n")
	b.WriteString(StyleHelp.Render(formHelpText))

	return b.String()
}

func renderFormLine(label, value string, active bool) string {
	baseFill := lipgloss.NewStyle().Background(lipgloss.Color(mochaBase))
	prefix := baseFill.Render("  ")
	fieldStyle := StyleFormField
	if active {
		prefix = StyleInfo.Render("▸ ")
		fieldStyle = StyleFormField.Bold(true)
	}

	return prefix + fieldStyle.Render(label) + baseFill.Render(" ") + StyleFormValue.Render(value)
}
