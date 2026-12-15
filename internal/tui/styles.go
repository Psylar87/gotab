package tui

import "github.com/charmbracelet/lipgloss"

const (
	mochaBase = "#1e1e2e"
	mochaText = "#cdd6f4"
)

var (
	baseStyle      = lipgloss.NewStyle().Background(lipgloss.Color(mochaBase))
	StyleFormField = baseStyle.Foreground(lipgloss.Color(mochaText))
	StyleFormValue = StyleFormField
	StyleError     = baseStyle.Foreground(lipgloss.Color("#f38ba8"))
	StyleSuccess   = baseStyle.Foreground(lipgloss.Color("#a6e3a1"))
	StyleInfo      = baseStyle.Foreground(lipgloss.Color("#74c7ec"))
	StyleHelp      = baseStyle.Foreground(lipgloss.Color("#bac2de"))
	styleBorder    = baseStyle.Foreground(lipgloss.Color("#7f849c"))
	stylePaused    = baseStyle.Foreground(lipgloss.Color("#f9e2af"))
	styleName      = baseStyle.Foreground(lipgloss.Color("#b4befe")).Bold(true)
	styleKey       = baseStyle.Foreground(lipgloss.Color("#cba6f7")).Bold(true)
	stylePending   = baseStyle.Foreground(lipgloss.Color("#fab387"))
)
