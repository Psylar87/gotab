package tui

import (
	"os"
	"time"

	"github.com/Psylar87/gotab/internal/config"
	"github.com/Psylar87/gotab/internal/cron"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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
	ViewConflict
	ViewChanges
	ViewThemes
	ViewPaths
)

type Model struct {
	styles        *styles
	themeID       string
	themeCursor   int
	preferenceDir string
	settings      config.Settings
	themeOverride bool
	themeWarning  string
	helpOffset    int
	news          *newsPanel
	paths         *pathManager
	editor        *cron.Editor
	Jobs          []*cron.CronJob
	SelectedIndex int
	ScrollOffset  int
	CurrentView   ViewType
	Width         int
	Height        int

	form         jobForm
	environment  environmentPanel
	external     externalState
	changes      []cron.Change
	pathChanges  []cron.PathChange
	reviewOffset int
	reviewRows   []string

	logs logPanel

	ConfirmMessage string
	ConfirmAction  func() error

	ErrMsg     string
	InfoMsg    string
	ShouldQuit bool
}

func NewModel(editor *cron.Editor) *Model {
	return &Model{
		styles:        newStyles(lipgloss.DefaultRenderer(), defaultTheme().palette),
		themeID:       defaultThemeID,
		settings:      config.Defaults(),
		editor:        editor,
		Jobs:          editor.Jobs(),
		changes:       editor.Changes(),
		pathChanges:   editor.PathChanges(),
		SelectedIndex: 0,
		ScrollOffset:  0,
		CurrentView:   ViewList,
	}
}

func (m *Model) Init() tea.Cmd {
	return tea.Tick(m.settings.CheckInterval, func(time.Time) tea.Msg { return checkTick{} })
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.news != nil {
			m.updateNews(msg.String())
			return m, nil
		}
		if msg.Type != tea.KeyEsc {
			if _, _, visible := m.panel(); !visible {
				return m, nil
			}
		}
	case checkTick:
		return m, m.checkExternal()
	case checkResult:
		if msg.generation == m.external.generation {
			m.recordCheck(msg.err)
			if msg.system != nil && m.editor.RefreshSystemZone(msg.system) {
				m.Jobs = m.editor.Jobs()
				if m.CurrentView == ViewAdd {
					m.form.zone = m.editor.AppendZone()
				} else if m.CurrentView == ViewEdit {
					for _, job := range m.Jobs {
						if job.ID == m.form.original.ID {
							m.form.zone = job.Zone
							break
						}
					}
				}
			}
		}
		// Schedule only after completion so background reads never pile up.
		return m, m.Init()
	case pathLoaded, pathProposed:
		if m.CurrentView == ViewPaths {
			m.finishPathChange(msg)
		}
		return m, nil
	case pathDebounce, pathChecked, pathScanned:
		if m.CurrentView == ViewPaths {
			return m, m.paths.validation(msg)
		}
		return m, nil
	}
	if m.CurrentView == ViewPaths {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			return m, m.updatePaths(msg)
		case tea.WindowSizeMsg:
			m.Width, m.Height = msg.Width, msg.Height
			w, _ := m.contentAreaSize()
			m.paths.resize(w)
			return m, nil
		}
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
		if m.CurrentView == ViewList && msg.String() == "w" {
			m.openNews()
			return m, nil
		}
		// Keep run notifications while consulting shortcuts or previewing themes.
		openingPanel := m.CurrentView == ViewList && (msg.String() == "t" || msg.String() == "?")
		if m.CurrentView != ViewThemes && m.CurrentView != ViewHelp && !openingPanel {
			m.ErrMsg, m.InfoMsg = "", ""
			m.themeWarning = ""
		}
		if m.CurrentView == ViewList && msg.String() == "r" {
			return m, runSelectedJob(m)
		}
		if m.CurrentView == ViewList && msg.String() == "p" {
			home, err := os.UserHomeDir()
			if err != nil {
				home = "" // Manual absolute paths remain available.
			}
			return m, m.openGlobalPaths(home)
		}
		m = handleKeyPress(m, msg.String())
	case runResult:
		m.ErrMsg, m.InfoMsg = "", ""
		if msg.err != nil {
			m.ErrMsg = msg.name + ": " + msg.err.Error()
		} else {
			m.InfoMsg = "Finished: " + msg.name
		}
		if m.CurrentView == ViewLogs && m.logs.id == msg.id {
			m.CurrentView = ViewList
			openSelectedJobLogs(m)
		}
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		if m.CurrentView == ViewLogs {
			m.layoutLogs()
		}
		if m.CurrentView == ViewChanges {
			m.layoutReview()
		}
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
	case ViewThemes:
		m.updateThemes(key)
	case ViewChanges:
		m.updateReview(key)
	case ViewConflict:
		switch key {
		case "i":
			prepareReloadConfirm(m)
		case "esc", "escape":
			m.CurrentView = ViewList
		}
	case ViewConfirm:
		m = handleConfirmKeyDown(m, key)
	case ViewEnvironment:
		m.updateEnvironment(key)
	case ViewLogs:
		if isEscKey(key) || key == "?" {
			m.logs = logPanel{}
			m.CurrentView = ViewList
		} else {
			m.logs.scroll(key)
		}
	case ViewHelp:
		switch key {
		case "esc", "escape", "?":
			m.CurrentView = ViewList
		case "down", "j":
			m.helpOffset++
		case "up", "k":
			m.helpOffset = max(0, m.helpOffset-1)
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
	m.changes = m.editor.Changes()
	m.pathChanges = m.editor.PathChanges()
	m.reviewRows = nil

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
