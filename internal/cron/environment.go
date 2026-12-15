package cron

import (
	"regexp"
	"strings"
)

var variableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Parse a native name = value declaration without shell expansion. A hash
// after the equals sign belongs to the value, not an inline comment.
func declaration(raw string) (string, string, bool) {
	line := strings.TrimSuffix(strings.TrimSuffix(raw, "\n"), "\r")
	name, value, ok := strings.Cut(line, "=")
	name = strings.Trim(name, " \t")
	if !ok || !variableName.MatchString(name) || strings.ContainsAny(value, "\x00\r\n") {
		return "", "", false
	}
	value = strings.Trim(value, " \t")
	if len(value) > 0 && (value[0] == '"' || value[0] == '\'') {
		if len(value) < 2 || value[len(value)-1] != value[0] {
			return "", "", false
		}
		value = value[1 : len(value)-1]
	}
	return name, value, true
}

// Environment returns only explicit declarations preceding the job, not
// defaults supplied by a particular daemon or the user's interactive shell.
// Resolve on demand so appended jobs inherit even trailing declarations.
func (e *Editor) Environment(id string) (map[string]string, error) {
	index, err := e.find(id)
	if err != nil {
		return nil, err
	}
	env := make(map[string]string)
	for _, line := range e.entries[:index] {
		if line.job != nil {
			continue
		}
		if name, value, ok := declaration(line.raw); ok {
			env[name] = value
		}
	}
	return env, nil
}
