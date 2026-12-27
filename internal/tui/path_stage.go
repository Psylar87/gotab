package tui

import (
	"reflect"
	"strings"

	"github.com/Psylar87/gotab/internal/cron"
	"github.com/Psylar87/gotab/internal/pathlist"
	tea "github.com/charmbracelet/bubbletea"
)

type globalPaths struct {
	scopes []cron.PathScope
	cursor int
	jobs   []*cron.CronJob
	edit   cron.PathEdit
	reset  bool
}

func (g *globalPaths) scope() cron.PathScope { return g.scopes[g.cursor] }

func (m *Model) openGlobalPaths(home string) tea.Cmd {
	g := &globalPaths{scopes: m.editor.PathScopes(), jobs: m.editor.Jobs()}
	m.paths = &pathManager{home: home, global: g, screen: pathScopes}
	m.CurrentView = ViewPaths
	if len(g.scopes) == 1 {
		return m.paths.scopeKey("enter")
	}
	return nil
}

func (m *Model) leavePaths() {
	p := m.paths
	if p.job != nil {
		p.pending = nil
		m.CurrentView = ViewAdd
		m.form.zone = m.editor.AppendZone()
		if m.form.original != nil {
			m.CurrentView = ViewEdit
			for _, job := range m.Jobs {
				if job.ID == m.form.original.ID {
					m.form.zone = job.Zone
					break
				}
			}
		}
		m.resizeForm()
		return
	}
	if p.global != nil && len(p.global.scopes) > 1 {
		p.show(pathScopes)
		return
	}
	p.show(pathList)
	m.CurrentView = ViewList
}

type pathLoaded struct {
	request *pathRequest
	result  pathlist.Result
	err     error
}

func (p *pathManager) scopeKey(key string) tea.Cmd {
	g := p.global
	p.problem = ""
	switch key {
	case "up", "k":
		g.cursor = max(0, g.cursor-1)
	case "down", "j":
		g.cursor = min(len(g.scopes)-1, g.cursor+1)
	case "enter":
		scope := g.scope()
		if len(scope.UnknownLines) > 0 {
			p.problem = "Unrecognized lines. Review with crontab -e."
			return nil
		}
		// Existing declarations are literal, never manual home expansions.
		req := &pathRequest{dirs: strings.Split(scope.DraftValue(), ":"), submit: true}
		p.pending = req
		return func() tea.Msg {
			result, err := pathlist.Check(req.dirs)
			return pathLoaded{req, result, err}
		}
	}
	return nil
}

func (p *pathManager) systemRemoval() bool {
	if (p.global == nil && p.job == nil) || len(p.draft.Entries) == 0 {
		return false
	}
	dir := p.draft.Entries[p.index].Dir
	return dir == "/usr/bin" || dir == "/bin"
}

type pathProposed struct {
	request *pathRequest
	edit    cron.PathEdit
	err     error
}

func (m *Model) proposePath(reset bool) tea.Cmd {
	p := m.paths
	if m.external.changed {
		p.show(pathList)
		p.problem = "Crontab changed externally. Reload before staging."
		return nil
	}
	if reset && !p.global.canReset() {
		p.problem = "System default cannot be restored in this scope."
		return nil
	}
	if reset && p.draft.Value != p.original.Value {
		p.problem = "Discard directory edits before restoring defaults."
		return nil
	}
	req := &pathRequest{dirs: p.directories(), submit: true}
	if !reset && p.draft.Value == p.original.Value {
		req.dirs = strings.Split(p.global.scope().DraftValue(), ":")
	}
	check := m.editor.PreparePath(p.global.scope(), req.dirs, reset)
	p.pending, p.problem = req, ""
	p.global.reset = reset
	return func() tea.Msg {
		edit, err := check()
		return pathProposed{req, edit, err}
	}
}

func (m *Model) finishPathChange(msg tea.Msg) {
	p := m.paths
	switch msg := msg.(type) {
	case pathLoaded:
		if msg.request != p.pending {
			return
		}
		p.pending = nil
		if p.job != nil {
			m.finishJobPath(msg)
			return
		}
		if msg.err != nil {
			p.problem = msg.err.Error()
			return
		}
		p.original = msg.result
		p.accept(msg.result, 0)
	case pathProposed:
		if msg.request != p.pending {
			return
		}
		p.pending = nil
		if msg.err != nil || !msg.edit.Changed() || m.external.changed {
			p.show(pathList)
			switch {
			case m.external.changed:
				p.problem = "Crontab changed externally. Reload before staging."
			case msg.err != nil:
				p.problem = msg.err.Error()
			default:
				p.problem = "No PATH changes"
			}
			return
		}
		if p.screen != pathStage || !reflect.DeepEqual(msg.edit.Result, p.global.edit.Result) {
			changed := p.screen == pathStage
			p.global.edit = msg.edit
			p.show(pathStage)
			if changed {
				p.problem = "PATH checks changed. Review again."
			}
			return
		}
		if err := m.editor.StagePath(p.global.edit); err != nil {
			p.show(pathList)
			p.problem = err.Error()
			return
		}
		m.ReloadJobs()
		m.CurrentView = ViewList
		m.InfoMsg = "PATH staged. The installed crontab is unchanged."
		if len(m.pathChanges) == 0 {
			m.InfoMsg = "PATH matches the installed crontab"
		}
	}
}
