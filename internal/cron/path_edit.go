package cron

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/Psylar87/gotab/internal/pathlist"
)

// PathEdit is a proposal, separate from the editor's pending changes.
// An empty result is reserved for explicitly restoring the daemon default.
type PathEdit struct {
	Scope   PathScope
	Result  pathlist.Result
	before  []entry
	entries []entry
}

// PreparePath snapshots the document on the UI thread before performing
// filesystem validation in the background. Cancelled requests cannot stage.
func (e *Editor) PreparePath(scope PathScope, dirs []string, reset bool) func() (PathEdit, error) {
	snapshot := Editor{entries: slices.Clone(e.entries), originalPaths: e.originalPaths}
	dirs = slices.Clone(dirs)
	return func() (PathEdit, error) {
		if reset {
			return snapshot.ProposePathReset(scope)
		}
		return snapshot.ProposePath(scope, dirs)
	}
}

func (edit PathEdit) Changed() bool {
	return !slices.Equal(edit.before, edit.entries)
}

// StagePath only swaps in the reviewed document. Never overwrite intervening
// job edits or replace the original checkpoint used for external checks.
func (e *Editor) StagePath(edit PathEdit) error {
	if !edit.Changed() || !slices.Equal(e.entries, edit.before) {
		return errors.New("PATH proposal is unchanged or stale; review again")
	}
	e.entries = slices.Clone(edit.entries)
	if !e.Dirty() {
		e.checkpoint(e.base)
	}
	return nil
}

// ProposePath replaces one declaration, or inserts a leading declaration
// for jobs with no preceding PATH. Never serialize a suggested default just
// because the user opened the manager.
func (e *Editor) ProposePath(scope PathScope, dirs []string) (PathEdit, error) {
	index, err := e.pathTarget(scope)
	if err != nil {
		return PathEdit{}, err
	}
	result, err := pathlist.Check(dirs)
	if err != nil {
		return PathEdit{}, err
	}
	edit := PathEdit{Scope: scope, Result: result, before: slices.Clone(e.entries), entries: slices.Clone(e.entries)}
	if result.Value == scope.DraftValue() || (scope.Line != 0 && strings.Join(dirs, ":") == scope.Value) {
		edit.Result.Value = scope.DraftValue()
		if scope.Line != 0 && e.entries[index].pathCheck != nil && !reflect.DeepEqual(*e.entries[index].pathCheck, result) {
			edit.entries[index].pathCheck = &result
		}
		return edit, nil
	}
	var raw string
	if scope.Line == 0 {
		ending := "\n"
		if len(e.entries) > 0 && strings.HasSuffix(e.entries[0].raw, "\r\n") {
			ending = "\r\n"
		}
		raw = "PATH=" + result.Value + ending
		edit.entries = slices.Insert(edit.entries, 0, entry{raw: raw, pathCheck: &result})
	} else {
		raw = replacePathValue(e.entries[index].raw, result.Value)
		edit.entries[index].raw = raw
		edit.entries[index].pathCheck = &result
		for _, original := range e.originalPaths {
			if original.Line != 0 && original.Line == e.entries[index].pathLine && original.Value == result.Value {
				edit.entries[index].pathCheck = nil
				break
			}
		}
	}
	// Stay below the 1000-byte environment line buffer in traditional cron.
	if len(raw) >= 1000 {
		return PathEdit{}, errors.New("PATH declaration is too long for portable cron (maximum 999 bytes including line ending)")
	}
	return edit, nil
}

// Replace only the literal value. Keep whitespace around '=', outer quotes,
// trailing padding, and the original line ending (including no final newline).
func replacePathValue(raw, value string) string {
	_, tail, _ := strings.Cut(raw, "=")
	tail = strings.TrimLeft(tail, " \t")
	start := len(raw) - len(tail)
	end := start + len(strings.TrimRight(tail, " \t\r\n"))
	if start < end && (raw[start] == '"' || raw[start] == '\'') {
		start++
		end--
	}
	return raw[:start] + value + raw[end:]
}

// ProposePathReset removes a declaration only when doing so actually
// restores the daemon default. Removing later declarations would instead
// extend the preceding PATH to additional jobs.
func (e *Editor) ProposePathReset(scope PathScope) (PathEdit, error) {
	if scope.Line == 0 {
		return PathEdit{}, errors.New("no PATH declaration to remove")
	}
	index, err := e.pathTarget(scope)
	if err != nil {
		return PathEdit{}, err
	}
	for _, prior := range e.PathScopes() {
		if prior.Line == scope.Line {
			break
		}
		if prior.Line != 0 || len(prior.UnknownLines) != 0 {
			return PathEdit{}, errors.New("cannot restore the system default with a preceding PATH or unrecognized line")
		}
	}
	// Joining an orphaned header to a job or paused comment can change how
	// the next load interprets that line.
	if index > 0 && index+1 < len(e.entries) {
		if id, _ := parseHeader(e.entries[index-1].raw); id != "" {
			return PathEdit{}, errors.New("removing PATH could attach a gotab header to the next line")
		}
	}
	return PathEdit{Scope: scope, before: slices.Clone(e.entries), entries: slices.Delete(slices.Clone(e.entries), index, index+1)}, nil
}

// Resolve against the current draft, not a cached line number. A single
// entry can span two lines when a job has a gotab metadata header.
func (e *Editor) pathTarget(scope PathScope) (int, error) {
	for _, current := range e.PathScopes() {
		if current.Line != scope.Line || current.Value != scope.Value ||
			!slices.Equal(current.JobIDs, scope.JobIDs) || !slices.Equal(current.UnknownLines, scope.UnknownLines) {
			continue
		}
		if len(current.UnknownLines) > 0 {
			return 0, fmt.Errorf("cannot determine PATH effects for unrecognized line %d", current.UnknownLines[0])
		}
		if current.Line == 0 {
			return 0, nil
		}
		line := 1
		for i, item := range e.entries {
			if line == current.Line {
				return i, nil
			}
			line += entryLines(item)
		}
	}
	return 0, errors.New("PATH scope changed; reopen the manager")
}
