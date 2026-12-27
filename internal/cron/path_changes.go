package cron

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/Psylar87/gotab/internal/pathlist"
)

// PathChange compares a declaration with its installed version. A zero
// line on either side denotes absence, distinct from an explicit PATH=.
type PathChange struct {
	Kind          ChangeKind
	Before, After PathScope
	// Concerns contains only the warnings and duplicates acknowledged at staging.
	Concerns []pathlist.Entry
}

func pathConcerns(result *pathlist.Result) []pathlist.Entry {
	if result == nil {
		return nil
	}
	var concerns []pathlist.Entry
	for _, dir := range result.Entries {
		if len(dir.Warnings) > 0 || dir.DuplicateOf != 0 {
			concerns = append(concerns, pathlist.Entry{
				Dir: dir.Dir, DuplicateOf: dir.DuplicateOf, Warnings: slices.Clone(dir.Warnings),
			})
		}
	}
	return concerns
}

// PathChanges tracks declarations by their installed line, not by value
// or current position: identical declarations can govern different jobs.
func (e *Editor) PathChanges() []PathChange {
	current := make(map[int]PathScope)
	concerns := make(map[int][]pathlist.Entry)
	var changes []PathChange
	scopes := make(map[int]PathScope)
	for _, scope := range e.PathScopes() {
		scopes[scope.Line] = scope
	}
	line := 1
	for _, item := range e.entries {
		number := line
		line += entryLines(item)
		if item.job != nil || (item.pathLine == 0 && item.pathCheck == nil) {
			continue
		}
		scope := scopes[number]
		concerns[number] = pathConcerns(item.pathCheck)
		if item.pathLine == 0 {
			changes = append(changes, PathChange{Kind: Added, After: scope, Concerns: concerns[number]})
		} else {
			current[item.pathLine] = scope
		}
	}
	for _, before := range e.originalPaths {
		if before.Line == 0 {
			continue
		}
		after, ok := current[before.Line]
		if !ok {
			changes = append(changes, PathChange{Kind: Deleted, Before: before})
		} else if before.Value != after.Value {
			changes = append(changes, PathChange{Kind: Modified, Before: before, After: after, Concerns: concerns[after.Line]})
		}
	}
	return changes
}

// Recheck staged PATH snapshots. Do this before backup and again
// afterwards: permissions and link destinations can change during a save.
func (e *Editor) validatePaths() error {
	for _, item := range e.entries {
		if item.pathCheck == nil {
			continue
		}
		var value string
		unsafe, changed := "PATH unsafe; reopen with p", "PATH checks changed; press p then s to review again"
		if item.job != nil {
			value = item.job.CustomPath
			unsafe, changed = "unsafe job PATH", "job PATH changed; reload and review the job again"
		} else {
			_, value, _ = declaration(item.raw)
		}
		result, err := pathlist.Check(strings.Split(value, ":"))
		if err != nil {
			return fmt.Errorf("%s: %w", unsafe, err)
		}
		if !reflect.DeepEqual(result, *item.pathCheck) {
			return errors.New(changed)
		}
	}
	return nil
}
