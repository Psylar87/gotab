package cron

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"

	"github.com/Psylar87/gotab/internal/pathlist"
)

const jobPathMarker = "# gotab-path:"

func pathMarkerLine(item entry) bool {
	return item.job == nil && strings.HasPrefix(strings.TrimSpace(item.raw), jobPathMarker)
}

// Resolve duplicates before consuming any comments. A copied ID may have
// been reassigned by parseDocument, so count the actual on-disk headers.
func recognizeJobPaths(entries []entry) []entry {
	counts := make(map[string]int)
	for _, item := range entries {
		if item.managed {
			header, _, _ := strings.Cut(item.raw, "\n")
			id, _ := parseHeader(header)
			counts[id]++
		}
	}
	out := entries[:0]
	ctx := JobPathContext{Shell: "/bin/sh"}
	known := true
	for _, item := range entries {
		if item.job == nil {
			if name, value, ok := declaration(item.raw); ok {
				if name == "SHELL" {
					ctx.Shell = value
				}
			} else if raw := strings.TrimLeft(item.raw, " \t\r\n"); raw != "" && !strings.HasPrefix(raw, "#") {
				known = false
			}
		}
		last := len(out) - 1
		if item.job != nil && last >= 0 && pathMarkerLine(out[last]) {
			raw := out[last].raw + item.raw
			_, value, ok := restoreJobPath(raw)
			j := item.job
			if ok && known && ctx.CheckShell() == nil && item.managed && counts[j.ID] == 1 && (last == 0 || !pathMarkerLine(out[last-1])) {
				j.CustomPath = value
				j.Command = strings.TrimPrefix(j.Command, exportStart+value+exportEnd)
				item.raw = raw
				out = out[:last]
			} else {
				j.PathMismatch = true
			}
		}
		out = append(out, item)
	}
	clear(entries[len(out):])
	return out
}

// A deletion can bring an orphan marker next to a matching job or make a
// duplicate ID unique. Never silently change ownership across a save/reload.
func (e *Editor) checkJobPathBindings(text string) error {
	expected := make(map[string]string)
	for _, item := range e.entries {
		if j := item.job; j != nil && j.CustomPath != "" {
			expected[j.ID] = j.NativeCommand()
		}
	}
	if len(expected) == 0 && !strings.Contains(text, jobPathMarker) {
		return nil
	}
	for _, item := range parseDocument(text) {
		if j := item.job; j != nil && j.CustomPath != "" && expected[j.ID] == j.NativeCommand() {
			delete(expected, j.ID)
		} else if j != nil && j.CustomPath != "" {
			return errors.New("edit would attach PATH metadata to a job; review with crontab -e")
		}
	}
	if len(expected) > 0 {
		return errors.New("edit would detach job PATH metadata; review with crontab -e")
	}
	return nil
}

// Inheritance is restored by removing only the verified export and marker.
// Keep the job header, including the ID used for logs, in the draft.
func (e *Editor) StageJobPathReset(id string) error {
	i, err := e.find(id)
	if err != nil {
		return err
	}
	line := &e.entries[i]
	raw, value, ok := restoreJobPath(line.raw)
	if !ok || value != line.job.CustomPath || line.job.PathMismatch {
		return errors.New("no verified job PATH to remove")
	}
	job := *line.job
	job.CustomPath = ""
	line.job = &job
	line.raw = raw
	line.pathCheck = nil
	return nil
}

// A checksum detects stale comments after manual edits. It is not proof of
// authorship. Only recognize the exact generated syntax and matching job ID.
func jobPathHeader(id, native string) string {
	sum := sha256.Sum256([]byte(id + "\x00" + native))
	return fmt.Sprintf("%s v1 %x", jobPathMarker, sum)
}

// restoreJobPath takes one complete entry. Keep the ID header so logs stay
// associated even after removing an override. Missing directories and shell
// changes must not prevent recovery, so this never probes the filesystem.
func restoreJobPath(raw string) (inherited, value string, ok bool) {
	header, rest, _ := strings.Cut(raw, "\n")
	meta, job, _ := strings.Cut(rest, "\n")
	id, _ := parseHeader(meta)
	line := strings.TrimSuffix(strings.TrimSuffix(job, "\n"), "\r")
	if id == "" || strings.ContainsAny(line, "\r\n\x00") {
		return raw, "", false
	}
	_, native := splitJob(strings.TrimPrefix(line, paused))
	if native == "" || strings.TrimSuffix(header, "\r") != jobPathHeader(id, native) {
		return raw, "", false
	}
	body, found := strings.CutPrefix(native, exportStart)
	value, command, ok := strings.Cut(body, exportEnd)
	if !found || !ok || strings.TrimSpace(command) == "" ||
		strings.HasPrefix(strings.TrimLeft(command, " \t"), "-") || strings.ContainsAny(value, "%'") {
		return raw, "", false
	}
	dirs, err := pathlist.Parse(value, "")
	if err != nil || strings.Join(dirs, ":") != value {
		return raw, "", false
	}
	return meta + "\n" + strings.TrimSuffix(line, native) + command + job[len(line):], value, true
}

// JobPathPreview contains one complete native entry, including comments.
// Generating it never stages or installs changes. Newly created jobs can be
// previewed once Put has assigned their stable ID in the draft.
type JobPathPreview struct {
	Raw    string
	Result pathlist.Result
}

func (e *Editor) PreviewJobPath(id string, dirs []string) (JobPathPreview, error) {
	index, err := e.find(id)
	if err != nil {
		return JobPathPreview{}, err
	}
	if e.entries[index].job.PathMismatch || index > 0 && pathMarkerLine(e.entries[index-1]) {
		return JobPathPreview{}, errors.New("existing PATH metadata needs review")
	}
	line := e.entries[index]
	if line.job.CustomPath != "" {
		raw, value, ok := restoreJobPath(line.raw)
		if !ok || value != line.job.CustomPath {
			return JobPathPreview{}, errors.New("job PATH metadata changed")
		}
		line.raw = raw
	}
	if line.managed {
		header, _, _ := strings.Cut(line.raw, "\n")
		if saved, _ := parseHeader(header); saved != id {
			return JobPathPreview{}, errors.New("ambiguous job ID in crontab")
		}
		for i, other := range e.entries {
			if i != index && other.managed && other.job.CustomPath == "" {
				first, _, _ := strings.Cut(other.raw, "\n")
				if saved, _ := parseHeader(first); saved == id {
					return JobPathPreview{}, errors.New("duplicate job ID in crontab")
				}
			}
		}
	}
	ctx, err := e.JobPathContext(id)
	if err != nil {
		return JobPathPreview{}, err
	}
	native, result, err := ctx.CustomCommand(line.job.Command, dirs)
	if err != nil {
		return JobPathPreview{}, err
	}
	// Retain original indentation, schedule spacing, paused prefix, header
	// spelling and final newline. Give a plain job an explicit ID before
	// changing its command, since implicit IDs depend on command bytes.
	nl := "\n"
	if line.ending == "\r\n" {
		nl = line.ending
	}
	if !line.managed && !line.job.Stopped {
		line.managed = true
		line.render()
	}
	prefix, ok := strings.CutSuffix(line.raw, line.job.Command+line.ending)
	if !ok {
		return JobPathPreview{}, errors.New("job command no longer matches the draft")
	}
	raw := jobPathHeader(id, native) + nl + prefix + native + line.ending
	if err := checkJobPathLength(raw); err != nil {
		return JobPathPreview{}, err
	}
	if restored, value, ok := restoreJobPath(raw); !ok || restored != line.raw || value != result.Value {
		return JobPathPreview{}, errors.New("cannot safely restore the original job")
	}
	return JobPathPreview{Raw: raw, Result: result}, nil
}

func checkJobPathLength(raw string) error {
	for part := range strings.SplitAfterSeq(raw, "\n") {
		// Appending another job can add a newline to an unterminated entry.
		if len(strings.TrimSuffix(part, "\n")) >= 999 {
			return errors.New("job with custom PATH exceeds portable cron line length")
		}
	}
	return nil
}
