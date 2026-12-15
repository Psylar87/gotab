package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func fitToWidth(value string, width int) string {
	trimmed := truncateToWidth(value, width)
	if width <= 0 {
		return ""
	}
	return trimmed + strings.Repeat(" ", max(0, width-lipgloss.Width(trimmed)))
}

func truncateToWidth(value string, width int) string {
	if width <= 0 {
		return ""
	}

	if lipgloss.Width(value) <= width {
		return value
	}

	if width <= 3 {
		return strings.Repeat(".", width)
	}

	maxTextWidth := width - 3
	var b strings.Builder
	for _, r := range value {
		next := b.String() + string(r)
		if lipgloss.Width(next) > maxTextWidth {
			break
		}
		b.WriteRune(r)
	}

	trimmed := strings.TrimRight(b.String(), " ")
	return trimmed + "..."
}

func wrapSegments(segments []string, separator string, width int) []string {
	if width <= 0 {
		return nil
	}

	if len(segments) == 0 {
		return []string{""}
	}

	lines := make([]string, 0, len(segments))
	current := ""

	for _, segment := range segments {
		if current == "" {
			current = segment
			continue
		}

		candidate := current + separator + segment
		if lipgloss.Width(candidate) <= width {
			current = candidate
			continue
		}

		lines = append(lines, truncateToWidth(current, width))
		current = segment
	}

	if current != "" {
		lines = append(lines, truncateToWidth(current, width))
	}

	return lines
}
