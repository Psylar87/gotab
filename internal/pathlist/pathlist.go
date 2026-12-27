// Package pathlist validates new, user-managed cron PATH values. Existing
// crontab declarations must remain verbatim, even if they violate this policy.
package pathlist

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Parse expands only an explicit home prefix in manual input. The caller
// supplies the intended home; never consult a shell or expand arbitrary env.
func Parse(input, home string) ([]string, error) {
	parts := strings.Split(input, ":") // Keep empty components, including trailing ones.
	for i, part := range parts {
		first, rest, _ := strings.Cut(part, "/")
		switch first {
		case "~", "$HOME", "${HOME}":
			if !filepath.IsAbs(home) {
				return nil, fmt.Errorf("entry %d: an absolute home directory is required", i+1)
			}
			part = home + "/" + rest
		}
		dir, err := normalize(part)
		if err != nil {
			return nil, fmt.Errorf("entry %d: %w", i+1, err)
		}
		parts[i] = dir
	}
	return parts, nil
}

func normalize(dir string) (string, error) {
	switch {
	case dir == "":
		return "", errors.New("empty PATH entry would search the working directory")
	case !filepath.IsAbs(dir):
		return "", errors.New("expected an absolute directory")
	case !utf8.ValidString(dir) || strings.IndexFunc(dir, unicode.IsControl) >= 0:
		return "", errors.New("invalid text or control character")
	case strings.ContainsAny(dir, ":$`\\\"';&|<>*?[]{}"):
		return "", errors.New("unsupported separator or shell syntax")
	}
	// Cleaning link/../bin can change the directory the OS would search.
	for component := range strings.SplitSeq(dir, "/") {
		if component == ".." {
			return "", errors.New("parent traversal is ambiguous; use the absolute destination")
		}
	}
	dir = filepath.Clean(dir)
	if strings.TrimSpace(dir) != dir {
		return "", errors.New("trailing whitespace would change the PATH value")
	}
	return dir, nil
}

const (
	Missing       = "directory does not exist"
	Inaccessible  = "directory is inaccessible"
	ForeignOwner  = "owned by another user"
	GroupWritable = "group-writable directory"
)

type Warning struct {
	Path   string
	Reason string
}

type Entry struct {
	Dir         string
	Permissions *uint32 // POSIX mode bits of the target directory, when known.
	Warnings    []Warning
	DuplicateOf int      // One-based position of the first match, or zero.
	target      identity // Detect a replaced directory or retargeted link at save time.
}

type Result struct {
	Entries []Entry
	Value   string // Colon-separated PATH value, never a shell command.
}

// Check validates absolute entries in priority order and serializes only a
// complete, accepted list. Repeat before staging edits: filesystem observations
// are a snapshot, not a guarantee about the environment when cron runs.
func Check(dirs []string) (Result, error) {
	if len(dirs) == 0 {
		return Result{}, errors.New("PATH requires at least one directory")
	}
	var result Result
	scan := newScan()
	ordered := make([]string, len(dirs))
	for i, raw := range dirs {
		entry, err := scan.check(raw, i+1)
		if err != nil {
			return Result{}, fmt.Errorf("entry %d: %w", i+1, err)
		}
		ordered[i] = entry.Dir
		result.Entries = append(result.Entries, entry)
	}
	result.Value = strings.Join(ordered, ":")
	return result, nil
}

type directoryScan struct {
	uid     int
	names   map[string]int
	targets map[identity]int
}

func newScan() directoryScan {
	return directoryScan{os.Geteuid(), make(map[string]int), make(map[identity]int)}
}

func (s directoryScan) check(raw string, position int) (Entry, error) {
	dir, err := normalize(raw)
	if err != nil {
		return Entry{Dir: raw}, err
	}
	entry := Entry{Dir: dir}
	target, err := entry.inspect(s.uid)
	if err != nil {
		return entry, err
	}
	entry.DuplicateOf = s.names[dir]
	if entry.DuplicateOf == 0 {
		s.names[dir] = position
	}
	if target != nil {
		entry.target = *target
		if first := s.targets[*target]; first != 0 {
			entry.DuplicateOf = first
		} else {
			s.targets[*target] = position
		}
	}
	return entry, nil
}

type Option struct {
	Entry
	Invalid bool
	Err     error
}

// ImportOptions keeps rejected components visible and never expands shell
// syntax. DuplicateOf indexes the draft followed by all inherited components.
func ImportOptions(draft []string, inherited string) ([]Option, error) {
	scan := newScan()
	for i, dir := range draft {
		if _, err := scan.check(dir, i+1); err != nil {
			return nil, fmt.Errorf("draft entry %d: %w", i+1, err)
		}
	}
	var options []Option
	for raw := range strings.SplitSeq(inherited, ":") {
		entry, err := scan.check(raw, len(draft)+len(options)+1)
		option := Option{Entry: entry, Err: err}
		if err != nil {
			_, syntaxErr := normalize(raw)
			option.Invalid = syntaxErr != nil
		}
		options = append(options, option)
	}
	return options, nil
}
