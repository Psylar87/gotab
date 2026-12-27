package tui

import (
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/Psylar87/gotab/internal/pathlist"
	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type pathScreen int

const (
	pathList pathScreen = iota
	pathInput
	pathReview
	pathRemove
	pathDiscard
	pathPreview
	pathHelp
	pathImport
	pathImportReview
	pathScopes
	pathStage
	pathJobStart
)

// Global changes target the editor. Job changes return to the open form.
type pathManager struct {
	home            string
	original, draft pathlist.Result
	screen          pathScreen
	index, offset   int
	input           textinput.Model
	editing         bool
	problem         string
	pending         *pathRequest
	candidate       pathlist.Result
	imports         pathSelection
	global          *globalPaths
	job             *jobPaths
}

func newPathManager(home string, dirs []string) (*pathManager, error) {
	p := &pathManager{home: home}
	if len(dirs) != 0 {
		result, err := pathlist.Check(dirs)
		if err != nil {
			return nil, err
		}
		p.original, p.draft = result, result
	}
	return p, nil
}

func (p *pathManager) show(screen pathScreen) {
	if screen == pathList {
		p.imports = pathSelection{}
	}
	p.screen, p.offset, p.problem, p.pending = screen, 0, "", nil
}

func (p *pathManager) resize(w int) {
	if p.screen == pathInput || p.screen == pathReview {
		p.input.Width = max(1, w-3)
		p.input.SetCursor(p.input.Position())
	}
}

func (p *pathManager) beginInput(edit bool, w int) {
	p.show(pathInput)
	p.editing = edit
	p.candidate = pathlist.Result{}
	p.input = textinput.New()
	p.input.Prompt = ""
	p.input.Cursor.SetMode(cursor.CursorStatic)
	p.resize(w)
	if edit {
		p.input.SetValue(p.draft.Entries[p.index].Dir)
		p.input.CursorEnd()
	}
	p.input.Focus()
}

func (p *pathManager) directories() []string {
	dirs := make([]string, len(p.draft.Entries))
	for i, entry := range p.draft.Entries {
		dirs[i] = entry.Dir
	}
	return dirs
}

// Each request owns its slice. Pointer equality invalidates stale timers and
// filesystem results after typing, canceling or opening a different draft.
type pathRequest struct {
	dirs   []string
	index  int
	submit bool
}

type pathDebounce struct{ request *pathRequest }
type pathChecked struct {
	request *pathRequest
	result  pathlist.Result
	err     error
}

func (r *pathRequest) check() tea.Msg {
	result, err := pathlist.Check(r.dirs)
	return pathChecked{r, result, err}
}

func (p *pathManager) checkInput(submit bool) tea.Cmd {
	p.pending, p.problem, p.offset = nil, "", 0
	p.candidate = pathlist.Result{}
	if p.input.Value() == "" && !submit {
		return nil
	}
	add, err := pathlist.Parse(p.input.Value(), p.home)
	if err != nil {
		p.problem = err.Error()
		return nil
	}
	if p.job != nil && strings.Contains(strings.Join(add, ":"), "%") {
		p.problem = jobPercentError
		return nil
	}
	dirs := p.directories()
	index := len(dirs)
	if p.editing {
		if len(add) != 1 {
			p.problem = "Edit one directory at a time"
			return nil
		}
		index = p.index
		dirs[index] = add[0]
	} else {
		dirs = append(dirs, add...)
	}
	req := &pathRequest{dirs, index, submit}
	p.pending = req
	if submit {
		return req.check
	}
	return tea.Tick(200*time.Millisecond, func(time.Time) tea.Msg { return pathDebounce{req} })
}

func (p *pathManager) validation(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case pathScanned:
		if p.pending == msg.request {
			p.pending = nil
			if msg.err != nil {
				p.problem = msg.err.Error()
				return nil
			}
			p.imports = pathSelection{options: msg.options, selected: make([]bool, len(msg.options))}
		}
	case pathDebounce:
		if msg.request == p.pending {
			return msg.request.check
		}
	case pathChecked:
		if msg.request != p.pending {
			return nil
		}
		p.pending = nil
		if msg.err != nil {
			if p.screen == pathImportReview {
				p.show(pathImport)
			}
			p.problem = msg.err.Error()
			return nil
		}
		if p.screen == pathImport || p.screen == pathImportReview {
			p.reviewImport(msg.result)
			return nil
		}
		if p.screen == pathInput {
			p.candidate = msg.result
			if !msg.request.submit {
				return nil
			}
			if len(msg.result.Entries)-len(p.draft.Entries) > 1 || p.needsReview() {
				p.show(pathReview)
				return nil
			}
		}
		p.accept(msg.result, msg.request.index)
	}
	return nil
}

func (p *pathManager) needsReview() bool {
	for i, entry := range p.candidate.Entries {
		if entry.DuplicateOf == 0 && len(entry.Warnings) == 0 {
			continue
		}
		if i >= len(p.draft.Entries) || (p.editing && i == p.index) ||
			entry.DuplicateOf != p.draft.Entries[i].DuplicateOf ||
			!slices.Equal(entry.Warnings, p.draft.Entries[i].Warnings) {
			return true
		}
	}
	return false
}

func (p *pathManager) accept(result pathlist.Result, index int) {
	p.draft, p.index = result, index
	p.show(pathList)
}

func (p *pathManager) updateInput(k tea.KeyMsg) tea.Cmd {
	if k.Type == tea.KeyEnter {
		return p.checkInput(true)
	}
	// Reject these before textinput can silently sanitize pasted characters.
	if strings.IndexFunc(string(k.Runes), unicode.IsControl) >= 0 {
		p.pending = nil
		p.problem = "Paste a single line without control characters"
		return nil
	}
	if k.Type == tea.KeyCtrlV {
		p.problem = "Use your terminal's paste shortcut"
		return nil
	}
	before := p.input.Value()
	p.input, _ = p.input.Update(k)
	if p.input.Value() != before {
		return p.checkInput(false)
	}
	return nil
}

func (m *Model) updatePaths(k tea.KeyMsg) tea.Cmd {
	p := m.paths
	key := k.String()
	w, h := m.contentAreaSize()
	if isEscKey(key) {
		switch p.screen {
		case pathJobStart:
			m.leavePaths()
		case pathScopes:
			p.pending = nil
			m.CurrentView = ViewList
		case pathList:
			if p.draft.Value != p.original.Value {
				p.show(pathDiscard)
			} else {
				m.leavePaths()
			}
		case pathReview:
			p.show(pathInput)
		case pathImportReview:
			p.show(pathImport)
		default:
			p.show(pathList)
		}
		return nil
	}
	if p.pending != nil && p.pending.submit {
		return nil
	}
	switch p.screen {
	case pathJobStart:
		if key == "R" && p.job.current != "" {
			return m.reviewJobPath(true)
		}
		return p.startJobKey(key)
	case pathScopes:
		return p.scopeKey(key)
	case pathImport:
		return p.importKey(key)
	case pathInput:
		return p.updateInput(k)
	case pathList:
		if p.job != nil && (key == "s" || key == "R") {
			return m.reviewJobPath(key == "R")
		}
		if p.global != nil {
			switch key {
			case "s":
				return m.proposePath(false)
			case "R":
				return m.proposePath(true)
			}
		}
		return p.listKey(key, w)
	case pathDiscard:
		if key == "enter" {
			p.accept(p.original, 0)
			m.leavePaths()
		}
	case pathRemove:
		if (p.systemRemoval() && key == "y") || (!p.systemRemoval() && key == "enter") {
			if p.job != nil && p.systemRemoval() {
				p.job.confirmed = append(p.job.confirmed, p.draft.Entries[p.index].Dir)
			}
			dirs := slices.Delete(p.directories(), p.index, p.index+1)
			p.show(pathList)
			if len(dirs) == 0 {
				p.accept(pathlist.Result{}, 0)
				return nil
			}
			p.pending = &pathRequest{dirs, min(p.index, len(dirs)-1), true}
			return p.pending.check
		}
	case pathReview, pathPreview, pathHelp, pathImportReview, pathStage:
		if p.screen == pathStage && p.job != nil && len(p.job.omittedSystemDirs()) > 0 {
			if key == "enter" {
				return nil
			}
			if key == "y" {
				return m.reviewJobPath(p.job.reset)
			}
		}
		switch key {
		case "enter":
			if p.screen == pathStage {
				if p.job != nil {
					return m.reviewJobPath(p.job.reset)
				}
				return m.proposePath(p.global.reset)
			}
			if p.screen == pathImportReview {
				return p.checkImport()
			}
			if p.screen == pathReview {
				index := p.index
				if !p.editing {
					index = len(p.draft.Entries)
				}
				p.accept(p.candidate, index)
			}
		case "?":
			if p.screen == pathHelp {
				p.show(pathList)
			}
		case "up", "k":
			p.offset--
		case "down", "j":
			p.offset++
		case "pgup":
			p.offset -= h - 2
		case "pgdown":
			p.offset += h - 2
		}
	}
	return nil
}

func (p *pathManager) listKey(key string, w int) tea.Cmd {
	p.problem = ""
	count := len(p.draft.Entries)
	switch key {
	case "i":
		return p.openImport()
	case "a":
		p.beginInput(false, w)
	case "?":
		p.show(pathHelp)
	case "v":
		p.show(pathPreview)
	default:
		if count == 0 {
			return nil
		}
		switch key {
		case "enter":
			p.beginInput(true, w)
			return p.checkInput(false)
		case "d":
			p.show(pathRemove)
		case "up", "k":
			p.index = max(0, p.index-1)
		case "down", "j":
			p.index = min(count-1, p.index+1)
		case "K", "J":
			to := p.index + 1
			if key == "K" {
				to = p.index - 1
			}
			if to >= 0 && to < count {
				dirs := p.directories()
				dirs[p.index], dirs[to] = dirs[to], dirs[p.index]
				p.pending = &pathRequest{dirs, to, true}
				return p.pending.check
			}
		}
	}
	return nil
}
