package main

import (
	"fmt"
	"os"

	"github.com/Psylar87/gotab/internal/config"
	"github.com/Psylar87/gotab/internal/cron"
	"github.com/Psylar87/gotab/internal/storage"
	"github.com/Psylar87/gotab/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	if err := config.EnsureDirs(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to prepare data directories: %v\n", err)
		os.Exit(1)
	}
	editor, err := cron.Open(cron.System{}, storage.BackupCrontab)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open crontab: %v\n", err)
		os.Exit(1)
	}
	model := tui.NewModel(editor)

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}
