package cron

import (
	"strconv"
	"strings"

	"github.com/Psylar87/gotab/internal/pathlist"
	"github.com/google/uuid"
)

const (
	metadata = "# gotab: "
	paused   = "# gotab-paused: "
)

// Keep original bytes for every entry until that particular job is edited.
type entry struct {
	raw                       string
	job                       *CronJob
	indent, separator, ending string
	managed                   bool
	pathLine                  int // Installed line, stable across job edits; zero for additions.
	pathCheck                 *pathlist.Result
}

func parseDocument(text string) []entry {
	var entries []entry
	// Reserve explicit IDs before assigning any derived IDs.
	seen := make(map[string]bool)
	for raw := range strings.SplitAfterSeq(text, "\n") {
		line := strings.TrimSuffix(strings.TrimSuffix(raw, "\n"), "\r")
		ending := raw[len(line):]
		stopped := strings.HasPrefix(line, paused)
		line = strings.TrimPrefix(line, paused)
		schedule, command := splitJob(line)
		var id, name string
		if n := len(entries); n > 0 && entries[n-1].job == nil {
			id, name = parseHeader(entries[n-1].raw)
		}
		// A comment alone is never enough to offer a job for resumption.
		if command == "" || (stopped && id == "") {
			entries = append(entries, entry{raw: raw})
			continue
		}
		indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		separator := line[len(indent)+len(schedule) : len(line)-len(command)]
		job := NewJob(name, command, schedule)
		job.Stopped = stopped
		if id != "" {
			last := len(entries) - 1
			raw = entries[last].raw + raw
			entries = entries[:last]
			if !seen[id] {
				job.ID = id
				seen[id] = true
			}
		} else {
			job.Name = executableName(command)
		}
		entries = append(entries, entry{raw: raw, job: job, indent: indent, separator: separator, ending: ending, managed: id != ""})
	}
	// An occurrence counter distinguishes identical lines without writing IDs
	// into the user's file. Only a modified duplicate needs a new header.
	counts := make(map[string]int)
	for _, e := range entries {
		if e.job == nil || e.job.ID != "" {
			continue
		}
		key := e.job.Command
		for {
			counts[key]++
			id := uuid.NewSHA1(uuid.NameSpaceOID, []byte(strconv.Itoa(counts[key])+"\x00"+key)).String()
			if !seen[id] {
				e.job.ID = id
				seen[id] = true
				break
			}
		}
	}
	if strings.Contains(text, jobPathMarker) {
		return recognizeJobPaths(entries)
	}
	return entries
}

func parseHeader(raw string) (string, string) {
	header, ok := strings.CutPrefix(raw, metadata)
	if !ok {
		return "", ""
	}
	id, name, _ := strings.Cut(strings.TrimRight(header, "\r\n"), " ")
	name = strings.TrimSpace(name)
	if len(id) != 36 || uuid.Validate(id) != nil || name == "" || strings.ContainsAny(name, "\r\n\x00") {
		return "", ""
	}
	return strings.ToLower(id), name
}

func splitJob(line string) (string, string) {
	line = strings.TrimLeft(line, " \t")
	if line == "" || strings.HasPrefix(line, "#") || strings.ContainsAny(line, "\r\x00") {
		return "", ""
	}
	fields := 5
	if line[0] == '@' {
		fields = 1
	}
	rest := line
	for range fields {
		i := strings.IndexAny(rest, " \t")
		if i < 0 {
			return "", ""
		}
		rest = strings.TrimLeft(rest[i:], " \t")
	}
	schedule := strings.TrimRight(line[:len(line)-len(rest)], " \t")
	if strings.TrimSpace(rest) == "" || ValidateSchedule(schedule) != nil {
		return "", ""
	}
	return schedule, rest
}

func (e *entry) render() {
	j := e.job
	native := j.NativeCommand()
	header := ""
	if e.managed || j.Stopped {
		newline := "\n"
		if e.ending == "\r\n" {
			newline = e.ending
		}
		header = metadata + j.ID + " " + j.Name + newline
		if j.CustomPath != "" {
			// Keep the original job header (including padding) across
			// schedule, status and command edits when the name is unchanged.
			_, rest, _ := strings.Cut(e.raw, "\n")
			previous, _, _ := strings.Cut(rest, "\n")
			if id, name := parseHeader(previous); id == j.ID && name == j.Name {
				header = previous + "\n"
			}
			header = jobPathHeader(j.ID, native) + newline + header
		}
		if j.Stopped {
			header += paused
		}
	}
	e.raw = header + e.indent + j.Schedule + e.separator + native + e.ending
}
