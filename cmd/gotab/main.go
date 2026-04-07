package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Psylar87/gotab/internal/storage"
	"github.com/Psylar87/gotab/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	if err := storage.Open(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open database: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := storage.Close(); err != nil {
			log.Printf("Failed to close database: %v", err)
		}
	}()

	model := tui.NewModel()

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}
