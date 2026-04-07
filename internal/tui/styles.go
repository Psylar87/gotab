package tui

import (
	"github.com/charmbracelet/lipgloss"
)

const (
	mochaBase     = "#1e1e2e"
	mochaSurface2 = "#585b70"
	mochaText     = "#cdd6f4"
	mochaSubtext1 = "#bac2de"
	mochaSapphire = "#74c7ec"
	mochaGreen    = "#a6e3a1"
	mochaYellow   = "#f9e2af"
	mochaRed      = "#f38ba8"
)

var (
	StyleTitle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(mochaSapphire)).
			Background(lipgloss.Color(mochaBase)).
			Bold(true).
			Padding(0, 1)

	StyleSubtitle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(mochaSubtext1)).
			Background(lipgloss.Color(mochaBase))

	StyleError = lipgloss.NewStyle().
			Foreground(lipgloss.Color(mochaRed)).
			Background(lipgloss.Color(mochaBase))

	StyleSuccess = lipgloss.NewStyle().
			Foreground(lipgloss.Color(mochaGreen)).
			Background(lipgloss.Color(mochaBase))

	StyleInfo = lipgloss.NewStyle().
			Foreground(lipgloss.Color(mochaSapphire)).
			Background(lipgloss.Color(mochaBase))

	StyleHelp = lipgloss.NewStyle().
			Foreground(lipgloss.Color(mochaSubtext1)).
			Background(lipgloss.Color(mochaBase))

	StyleBorder = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color(mochaSapphire)).
			BorderBackground(lipgloss.Color(mochaBase)).
			Background(lipgloss.Color(mochaBase))

	StyleFormField = lipgloss.NewStyle().
			Foreground(lipgloss.Color(mochaText)).
			Background(lipgloss.Color(mochaBase))

	StyleFormValue = lipgloss.NewStyle().
			Foreground(lipgloss.Color(mochaSapphire)).
			Background(lipgloss.Color(mochaBase))

	StyleFormError = lipgloss.NewStyle().
			Foreground(lipgloss.Color(mochaRed)).
			Background(lipgloss.Color(mochaBase))

	StyleLogText = lipgloss.NewStyle().
			Foreground(lipgloss.Color(mochaText)).
			Background(lipgloss.Color(mochaBase))
)
