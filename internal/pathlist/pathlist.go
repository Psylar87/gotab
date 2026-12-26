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
	DuplicateOf int // One-based position of the first match, or zero.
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
	names := make(map[string]int)
	targets := make(map[identity]int)
	ordered := make([]string, len(dirs))
	uid := os.Geteuid()
	for i, raw := range dirs {
		dir, err := normalize(raw)
		if err != nil {
			return Result{}, fmt.Errorf("entry %d: %w", i+1, err)
		}
		entry := Entry{Dir: dir}
		target, err := entry.inspect(uid)
		if err != nil {
			return Result{}, fmt.Errorf("entry %d: %w", i+1, err)
		}
		entry.DuplicateOf = names[dir]
		if entry.DuplicateOf == 0 {
			names[dir] = i + 1
		}
		if target != nil {
			if first := targets[*target]; first != 0 {
				entry.DuplicateOf = first
			} else {
				targets[*target] = i + 1
			}
		}
		ordered[i] = dir
		result.Entries = append(result.Entries, entry)
	}
	result.Value = strings.Join(ordered, ":")
	return result, nil
}
