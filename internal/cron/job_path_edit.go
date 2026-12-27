package cron

import (
	"errors"
	"reflect"
	"slices"
	"strings"

	"github.com/Psylar87/gotab/internal/pathlist"
)

// PutWithPath stages the entire form or nothing. A zero result requests
// inheritance. Use Put for a form that never changed the job's PATH.
func (e *Editor) PutWithPath(id, name, command, schedule string, reviewed pathlist.Result) error {
	draft := *e
	draft.entries = slices.Clone(e.entries)
	index := len(draft.entries)
	if id != "" {
		i, err := draft.find(id)
		if err != nil {
			return err
		}
		index = i
		job := draft.entries[i].job
		if job.PathMismatch {
			return errors.New("unverified PATH override; review with crontab -e")
		}
		if job.CustomPath != "" {
			if err := draft.StageJobPathReset(id); err != nil {
				return err
			}
		}
	}
	if err := draft.Put(id, name, command, schedule); err != nil {
		return err
	}
	line := &draft.entries[index]
	job := *line.job
	if reviewed.Value != "" {
		preview, err := draft.PreviewJobPath(job.ID, strings.Split(reviewed.Value, ":"))
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(preview.Result, reviewed) {
			return errors.New("job PATH changed; open Job PATH and review again")
		}
		job.CustomPath = reviewed.Value
		line.job, line.managed, line.raw = &job, true, preview.Raw
		line.pathCheck = &preview.Result
	}
	// For a previously plain job, apply the ordinary header rules to the
	// remaining edits. A schedule change alone needs no generated ID.
	if base, ok := e.original[job.ID]; ok && *base.job == job {
		*line = base
	} else if ok && !base.managed && job.CustomPath == "" && line.managed {
		if err := draft.replace(index, &job); err != nil {
			return err
		}
	}
	if err := draft.checkJobPathBindings(draft.content()); err != nil {
		return err
	}
	e.entries = draft.entries
	return nil
}
