package tui

import (
	"log"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/Psylar87/gotab/internal/storage"
	tea "github.com/charmbracelet/bubbletea"
)

type ViewType int

const (
	ViewList ViewType = iota
	ViewAdd
	ViewEdit
	ViewLogs
	ViewConfirm
)

type Model struct {
	Jobs          []*cron.CronJob
	SelectedIndex int
	CurrentView   ViewType
	Width         int
	Height        int

	JobToEdit    *cron.CronJob
	FormName     string
	FormCommand  string
	FormSchedule string
	FormField    int
	FormError    string
	FormValid    bool

	LogsContent string
	LogJobID    string

	ConfirmMessage string
	ConfirmAction  func() error

	ErrMsg     string
	InfoMsg    string
	ShouldQuit bool
}

func NewModel() *Model {
	repo := storage.NewJobRepository()
	jobs, err := repo.GetAll()
	if err != nil {
		log.Printf("Failed to load jobs: %v", err)
		jobs = nil
	}

	return &Model{
		Jobs:          jobs,
		SelectedIndex: 0,
		CurrentView:   ViewList,
		FormValid:     false,
	}
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		m = handleKeyPress(m, msg.String())
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
	}

	if m.ShouldQuit {
		return m, tea.Quit
	}

	return m, nil
}

func handleKeyPress(m *Model, key string) *Model {
	switch m.CurrentView {
	case ViewAdd, ViewEdit:
		m = handleFormKeyDown(m, key)
	case ViewConfirm:
		m = handleConfirmKeyDown(m, key)
	case ViewLogs:
		if isEscKey(key) {
			m.CurrentView = ViewList
		}
	default:
		m = handleListKeyDown(m, key)
	}
	return m
}

func isEscKey(key string) bool {
	return key == "esc" || key == "escape"
}

func (m *Model) GetSelectedJob() *cron.CronJob {
	if m.SelectedIndex < 0 || m.SelectedIndex >= len(m.Jobs) {
		return nil
	}
	return m.Jobs[m.SelectedIndex]
}

func (m *Model) ReloadJobs() {
	repo := storage.NewJobRepository()
	jobs, err := repo.GetAll()
	if err != nil {
		log.Printf("Failed to reload jobs: %v", err)
		return
	}
	m.Jobs = jobs

	if m.SelectedIndex >= len(m.Jobs) {
		m.SelectedIndex = len(m.Jobs) - 1
	}
	if m.SelectedIndex < 0 {
		m.SelectedIndex = 0
	}
}
