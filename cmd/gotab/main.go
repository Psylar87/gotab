package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/Psylar87/gotab/internal/config"
	"github.com/Psylar87/gotab/internal/cron"
	"github.com/Psylar87/gotab/internal/storage"
	"github.com/Psylar87/gotab/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

// Release builds can set version with -ldflags "-X main.version=vX.Y.Z".
var version string

func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

const usage = `gotab — A terminal interface for managing cron jobs.

Usage:
  gotab [options]

Options:
  -h, --help     Show this help and exit
      --version  Show version and exit

Shortcuts:
  ?              Show keyboard shortcuts
  t              Preview and save a theme, or view the 16-color fallback
  u              Review pending changes
  s              Save changes with confirmation

Scheduled jobs continue running after you exit gotab.
`

func main() {
	if len(os.Args) == 2 {
		switch os.Args[1] {
		case "-h", "--help":
			fmt.Print(usage)
			return
		case "--version":
			fmt.Println("gotab", buildVersion())
			return
		}
	}
	if len(os.Args) > 1 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}

	existing, err := config.PrepareLaunchDirs()
	if err != nil {
		fmt.Fprintf(os.Stderr, "gotab: %v\n", err)
		os.Exit(1)
	}
	editor, err := cron.Open(cron.System{}, storage.BackupCrontab)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open crontab: %q\n", err)
		os.Exit(1)
	}
	model := tui.NewModelWithPreferences(editor, config.DataPath)
	model.ReleaseOnLaunch(buildVersion(), existing)

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %q\n", err)
		os.Exit(1)
	}
}
