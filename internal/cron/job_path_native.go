package cron

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"

	"github.com/Psylar87/gotab/internal/pathlist"
)

const jobPathMarker = "# gotab-path:"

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
	if index > 0 && strings.HasPrefix(strings.TrimSpace(e.entries[index-1].raw), jobPathMarker) {
		return JobPathPreview{}, errors.New("existing PATH metadata needs review")
	}
	line := e.entries[index]
	if line.managed {
		header, _, _ := strings.Cut(line.raw, "\n")
		if saved, _ := parseHeader(header); saved != id {
			return JobPathPreview{}, errors.New("ambiguous job ID in crontab")
		}
		for i, other := range e.entries {
			if i != index && other.managed {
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
	for part := range strings.SplitAfterSeq(raw, "\n") {
		if len(part) >= 1000 {
			return JobPathPreview{}, errors.New("job with custom PATH exceeds portable cron line length")
		}
	}
	if restored, value, ok := restoreJobPath(raw); !ok || restored != line.raw || value != result.Value {
		return JobPathPreview{}, errors.New("cannot safely restore the original job")
	}
	return JobPathPreview{Raw: raw, Result: result}, nil
}
