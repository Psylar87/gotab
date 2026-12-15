package tui

import (
	"time"

	"github.com/Psylar87/gotab/internal/cron"
	tea "github.com/charmbracelet/bubbletea"
)

type ViewType int

const (
	ViewList ViewType = iota
	ViewAdd
	ViewEdit
	ViewLogs
	ViewConfirm
	ViewHelp
	ViewEnvironment
)

type Model struct {
	editor        *cron.Editor
	Jobs          []*cron.CronJob
	SelectedIndex int
	ScrollOffset  int
	CurrentView   ViewType
	Width         int
	Height        int

	form        jobForm
	environment environmentPanel

	LogsContent string
	LogJobID    string

	ConfirmMessage string
	ConfirmAction  func() error

	ErrMsg     string
	InfoMsg    string
	ShouldQuit bool
}

func NewModel(editor *cron.Editor) *Model {
	return &Model{
		editor:        editor,
		Jobs:          editor.Jobs(),
		SelectedIndex: 0,
		ScrollOffset:  0,
		CurrentView:   ViewList,
	}
}

func (m *Model) Init() tea.Cmd {
	return tea.Every(time.Minute, func(t time.Time) tea.Msg { return minuteTick(t) })
}

type minuteTick time.Time

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(minuteTick); ok {
		return m, m.Init()
	}
	if m.CurrentView == ViewAdd || m.CurrentView == ViewEdit {
		switch msg.(type) {
		case tea.WindowSizeMsg, runResult:
		default:
			return m, m.updateForm(msg)
		}
	}
	switch msg := msg.(type) {
	case tea.KeyMsg:
		m.ErrMsg, m.InfoMsg = "", ""
		if m.CurrentView == ViewList && msg.String() == "r" {
			return m, runSelectedJob(m)
		}
		m = handleKeyPress(m, msg.String())
	case runResult:
		m.ErrMsg, m.InfoMsg = "", ""
		if msg.err != nil {
			m.ErrMsg = msg.name + ": " + msg.err.Error()
		} else {
			m.InfoMsg = "Finished: " + msg.name
		}
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		if m.CurrentView == ViewAdd || m.CurrentView == ViewEdit {
			m.resizeForm()
		}
	}

	if m.ShouldQuit {
		return m, tea.Quit
	}

	return m, nil
}

func handleKeyPress(m *Model, key string) *Model {
	switch m.CurrentView {
	case ViewConfirm:
		m = handleConfirmKeyDown(m, key)
	case ViewEnvironment:
		m.updateEnvironment(key)
	case ViewLogs, ViewHelp:
		if isEscKey(key) || key == "?" {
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
	m.Jobs = m.editor.Jobs()

	if m.SelectedIndex >= len(m.Jobs) {
		m.SelectedIndex = len(m.Jobs) - 1
	}
	if m.SelectedIndex < 0 {
		m.SelectedIndex = 0
	}

	maxOffset := len(m.Jobs) - 1
	if maxOffset < 0 {
		maxOffset = 0
	}
	if m.ScrollOffset > maxOffset {
		m.ScrollOffset = maxOffset
	}
	if m.ScrollOffset < 0 {
		m.ScrollOffset = 0
	}
}
