package cron

import "strings"

type ChangeKind string

const (
	Added    ChangeKind = "Added"
	Modified ChangeKind = "Modified"
	Deleted  ChangeKind = "Deleted"
	Paused   ChangeKind = "Paused"
	Resumed  ChangeKind = "Resumed"
)

// Change is a net difference per job, not an undo history. The absent side
// of an addition or deletion is the zero value.
type Change struct {
	Kind          ChangeKind
	Before, After CronJob
}

// Keep original entries, including their exact text. Subsequent edits replace
// job pointers instead of mutating jobs shared with this snapshot.
func (e *Editor) checkpoint(text string) {
	e.base = text
	e.original = make(map[string]entry)
	e.order = nil
	number := 1
	for i := range e.entries {
		line := &e.entries[i]
		// Appending after a final line without a newline introduces a
		// separator. Once installed, that newline belongs to the original.
		if i+1 < len(e.entries) && !strings.HasSuffix(line.raw, "\n") {
			line.raw += "\n"
			line.ending = "\n"
		}
		if job := line.job; job != nil {
			line.managed = line.managed || job.Stopped
			e.original[job.ID] = *line
			e.order = append(e.order, job.ID)
		} else if key, _, ok := declaration(line.raw); ok && key == "PATH" {
			line.pathLine = number
			line.pathCheck = nil
		}
		number += entryLines(*line)
	}
	e.originalPaths = e.PathScopes()
}

func (e *Editor) replace(index int, job *CronJob) error {
	line := e.entries[index]
	if original, ok := e.original[job.ID]; ok {
		if *original.job == *job {
			e.entries[index] = original
			return nil
		}
		line.managed = original.managed || original.job.Name != job.Name || original.job.Command != job.Command
	}
	line.job = job
	line.render()
	if job.CustomPath != "" {
		if err := checkJobPathLength(line.raw); err != nil {
			return err
		}
	}
	e.entries[index] = line
	return nil
}

// Changes follows installed order, then creation order for newly staged jobs.
func (e *Editor) Changes() []Change {
	current := make(map[string]*CronJob, len(e.order))
	var added, changes []Change
	for _, line := range e.entries {
		if job := line.job; job != nil {
			current[job.ID] = job
			if _, ok := e.original[job.ID]; !ok {
				added = append(added, Change{Kind: Added, After: *job})
			}
		}
	}
	for _, id := range e.order {
		before, after := e.original[id].job, current[id]
		if after == nil {
			changes = append(changes, Change{Kind: Deleted, Before: *before})
			continue
		}
		if *before == *after {
			continue
		}
		kind := Modified
		if before.Name == after.Name && before.Schedule == after.Schedule && before.Command == after.Command && before.CustomPath == after.CustomPath {
			kind = Resumed
			if after.Stopped {
				kind = Paused
			}
		}
		changes = append(changes, Change{Kind: kind, Before: *before, After: *after})
	}
	return append(changes, added...)
}
