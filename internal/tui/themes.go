package tui

import "github.com/charmbracelet/lipgloss"

const defaultThemeID = "catppuccin-mocha"

type builtinTheme struct {
	id, label string
	palette   theme
}

// IDs are stable across display name changes. Return values so previews can
// never change another model's palette or the catalog itself.
func themeByID(id string) builtinTheme {
	for _, entry := range builtinThemes() {
		if entry.id == id {
			return entry
		}
	}
	return defaultTheme()
}

func defaultTheme() builtinTheme {
	return builtinTheme{defaultThemeID, "Catppuccin Mocha", mocha()}
}

func mocha() theme {
	return theme{
		// Automatic conversion picks 232 (nearly black) for Mocha.
		background: lipgloss.CompleteColor{TrueColor: "#1e1e2e", ANSI256: "235", ANSI: "0"},
		text:       "#cdd6f4", secondary: "#bac2de", border: "#7f849c",
		success: "#a6e3a1", failure: "#f38ba8", info: "#74c7ec", warning: "#f9e2af",
		accent: "#cba6f7", selection: "#74c7ec", pending: "#fab387", name: "#b4befe",
	}
}

// Palette sources and adaptations are listed in scripts/themes.txt.
func builtinThemes() []builtinTheme {
	return []builtinTheme{
		defaultTheme(),
		{"catppuccin-macchiato", "Catppuccin Macchiato", theme{
			background: lipgloss.CompleteColor{TrueColor: "#24273a", ANSI256: "235", ANSI: "0"},
			text:       "#cad3f5", secondary: "#b8c0e0", border: "#8087a2",
			success: "#a6da95", failure: "#ed8796", info: "#7dc4e4", warning: "#eed49f",
			accent: "#c6a0f6", selection: "#7dc4e4", pending: "#f5a97f", name: "#b7bdf8",
		}},
		{"catppuccin-frappe", "Catppuccin Frappé", theme{
			background: lipgloss.CompleteColor{TrueColor: "#303446", ANSI256: "236", ANSI: "0"},
			text:       "#c6d0f5", secondary: "#b5bfe2", border: "#838ba7",
			success: "#a6d189", failure: "#e78284", info: "#85c1dc", warning: "#e5c890",
			accent: "#ca9ee6", selection: "#85c1dc", pending: "#ef9f76", name: "#babbf1",
		}},
		{"catppuccin-latte", "Catppuccin Latte", theme{
			background: lipgloss.CompleteColor{TrueColor: "#eff1f5", ANSI256: "255", ANSI: "15"},
			text:       "#4c4f69", secondary: "#5c5f77", border: "#7c7f93",
			success: "#287224", failure: "#d20f39", info: "#07658c", warning: "#925800",
			accent: "#7627d8", selection: "#175aca", pending: "#a42b08", name: "#484bb6",
			// Automatic conversion to 161 falls below 4.5:1 on background 255.
			failure256: "125",
		}},
		{"tokyo-night", "Tokyo Night", theme{
			background: lipgloss.CompleteColor{TrueColor: "#1a1b26", ANSI256: "234", ANSI: "0"},
			text:       "#c0caf5", secondary: "#a9b1d6", border: "#787c99",
			success: "#9ece6a", failure: "#f7768e", info: "#7dcfff", warning: "#e0af68",
			accent: "#bb9af7", selection: "#7dcfff", pending: "#ff9e64", name: "#7aa2f7",
		}},
		{"dracula", "Dracula", theme{
			background: lipgloss.CompleteColor{TrueColor: "#282a36", ANSI256: "235", ANSI: "0"},
			text:       "#f8f8f2", secondary: "#d1cbe0", border: "#7787b7",
			success: "#50fa7b", failure: "#ff6767", info: "#8be9fd", warning: "#f1fa8c",
			accent: "#ff79c6", selection: "#8be9fd", pending: "#ffb86c", name: "#bd93f9",
		}},
		{"nord", "Nord", theme{
			background: lipgloss.CompleteColor{TrueColor: "#2e3440", ANSI256: "236", ANSI: "0"},
			text:       "#eceff4", secondary: "#d8dee9", border: "#81a1c1",
			success: "#a3be8c", failure: "#e0838b", info: "#8fbcbb", warning: "#ebcb8b",
			accent: "#c39abe", selection: "#88c0d0", pending: "#d68c75", name: "#96b8db",
		}},
		{"gruvbox-dark", "Gruvbox Dark", theme{
			background: lipgloss.CompleteColor{TrueColor: "#282828", ANSI256: "235", ANSI: "0"},
			text:       "#ebdbb2", secondary: "#d5c4a1", border: "#a89984",
			success: "#b8bb26", failure: "#fb5944", info: "#83a598", warning: "#fabd2f",
			accent: "#d3869b", selection: "#8ec07c", pending: "#fe8019", name: "#fabd2f",
		}},
		{"terminal-native", "Terminal Native", theme{
			// Leave text, labels, borders and all backgrounds to the terminal.
			success: "2", failure: "1", info: "6", warning: "3",
			accent: "5", selection: "6", pending: "3", name: "4",
		}},
	}
}
