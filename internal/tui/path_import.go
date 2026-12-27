package tui

import (
	"errors"
	"os"
	"reflect"
	"strings"

	"github.com/Psylar87/gotab/internal/pathlist"
	tea "github.com/charmbracelet/bubbletea"
)

type pathScanned struct {
	request *pathRequest
	options []pathlist.Option
	err     error
}

type pathSelection struct {
	options      []pathlist.Option
	selected     []bool
	index, count int
}

func (p *pathManager) openImport() tea.Cmd {
	p.show(pathImport)
	value, ok := os.LookupEnv("PATH")
	if !ok {
		p.problem = "Terminal PATH is unset"
		return nil
	}
	req := &pathRequest{dirs: p.directories(), submit: true}
	p.pending = req
	job := p.job != nil
	return func() tea.Msg {
		options, err := pathlist.ImportOptions(req.dirs, value)
		if job {
			for i := range options {
				if strings.Contains(options[i].Dir, "%") {
					options[i].Invalid = true
					options[i].Err = errors.New(jobPercentError)
				}
			}
		}
		return pathScanned{req, options, err}
	}
}

func (p *pathManager) importKey(key string) tea.Cmd {
	sel := &p.imports
	if len(sel.options) == 0 {
		return nil
	}
	p.problem = ""
	switch key {
	case "up", "k":
		sel.index = max(0, sel.index-1)
	case "down", "j":
		sel.index = min(len(sel.options)-1, sel.index+1)
	case " ":
		row := sel.options[sel.index]
		if row.Err == nil && row.DuplicateOf == 0 {
			sel.selected[sel.index] = !sel.selected[sel.index]
			if sel.selected[sel.index] {
				sel.count++
			} else {
				sel.count--
			}
		}
	case "enter":
		if sel.count == 0 {
			p.problem = "Select a directory first"
			return nil
		}
		return p.checkImport()
	}
	return nil
}

func (p *pathManager) checkImport() tea.Cmd {
	dirs := p.directories()
	for i, on := range p.imports.selected {
		if on {
			dirs = append(dirs, p.imports.options[i].Dir)
		}
	}
	p.pending = &pathRequest{dirs, len(p.draft.Entries), true}
	return p.pending.check
}

// Revalidate on both Enter presses. A changed permission or warning must
// be shown again before accepting the draft.
func (p *pathManager) reviewImport(result pathlist.Result) {
	start := len(p.draft.Entries)
	for _, entry := range result.Entries[start:] {
		if entry.DuplicateOf != 0 {
			p.show(pathImport)
			p.problem = "Duplicate detected. Reopen import to refresh."
			return
		}
	}
	if p.screen == pathImportReview && reflect.DeepEqual(p.candidate, result) {
		p.accept(result, start)
		return
	}
	changed := p.screen == pathImportReview
	p.candidate = result
	p.show(pathImportReview)
	if changed {
		p.problem = "PATH checks changed. Review again."
	}
}
