package cron

import "strings"

// A starting point for drafts and local diagnostics. The daemon's actual
// default is unknown and must never be inferred when restoring inheritance.
const assumedPath = "/usr/bin:/bin"

// PathScope describes one PATH declaration in the current draft. Line is
// one-based; zero means there is no preceding declaration. Value is literal,
// including empty components and shell-like syntax in existing declarations.
type PathScope struct {
	Line  int
	Value string
	// JobIDs includes paused jobs in document order. UnknownLines identifies
	// non-comment lines we cannot classify, so a preview can flag uncertainty.
	JobIDs       []string
	UnknownLines []int
}

// DraftValue suggests a baseline only when PATH is absent. An explicit
// empty PATH is still a declaration and needs deliberate user attention.
func (s PathScope) DraftValue() string {
	if s.Line == 0 {
		return assumedPath
	}
	return s.Value
}

// PathScopes returns a read-only snapshot in document order. Keep consecutive
// and trailing declarations even without jobs: a newly appended job inherits
// the last scope. Recompute after edits because physical line numbers change.
func (e *Editor) PathScopes() []PathScope {
	var scopes []PathScope
	var current PathScope
	line := 1
	for _, item := range e.entries {
		if item.job != nil {
			if item.job.CustomPath == "" {
				current.JobIDs = append(current.JobIDs, item.job.ID)
			}
		} else if name, value, ok := declaration(item.raw); ok {
			if name == "PATH" {
				// Don't offer an unused implicit scope before a leading PATH.
				if current.Line != 0 || len(current.JobIDs) != 0 || len(current.UnknownLines) != 0 {
					scopes = append(scopes, current)
				}
				current = PathScope{Line: line, Value: value}
			}
		} else if raw := strings.TrimLeft(item.raw, " \t\r\n"); raw != "" && !strings.HasPrefix(raw, "#") {
			current.UnknownLines = append(current.UnknownLines, line)
		}
		line += entryLines(item)
	}
	return append(scopes, current)
}

// Count metadata headers and the separator before an appended entry even
// when the original document lacked a final newline.
func entryLines(item entry) int {
	return 1 + strings.Count(strings.TrimSuffix(item.raw, "\n"), "\n")
}
