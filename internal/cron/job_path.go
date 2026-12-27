package cron

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Psylar87/gotab/internal/pathlist"
)

// JobPathContext describes the draft immediately before a job. Inherited
// remains literal, including an explicitly empty PATH. The shell default is
// the conventional cron default, independent of the interactive terminal.
type JobPathContext struct {
	Shell     string
	Inherited PathScope
}

// JobPathContext accepts an empty ID for a new job appended to the draft.
// Unknown lines may hide a shell declaration even across PATH boundaries.
func (e *Editor) JobPathContext(id string) (JobPathContext, error) {
	end := len(e.entries)
	if id != "" {
		index, err := e.find(id)
		if err != nil {
			return JobPathContext{}, err
		}
		end = index
	}
	ctx := JobPathContext{Shell: "/bin/sh"}
	line := 1
	for _, item := range e.entries[:end] {
		number := line
		line += entryLines(item)
		if item.job != nil {
			continue
		}
		raw := strings.TrimLeft(item.raw, " \t\r\n")
		if raw == "" || strings.HasPrefix(raw, "#") {
			continue
		}
		key, value, ok := declaration(item.raw)
		if !ok {
			return JobPathContext{}, fmt.Errorf("cannot determine job environment: unrecognized line %d", number)
		}
		switch key {
		case "SHELL":
			ctx.Shell = value
		case "PATH":
			ctx.Inherited = PathScope{Line: number, Value: value}
		}
	}
	return ctx, nil
}

// CheckShell deliberately avoids probing or executing a crontab's SHELL.
func (ctx JobPathContext) CheckShell() error {
	switch ctx.Shell {
	case "/bin/sh", "/bin/bash", "/bin/dash", "/bin/zsh",
		"/usr/bin/sh", "/usr/bin/bash", "/usr/bin/dash", "/usr/bin/zsh":
		return nil
	}
	return errors.New("custom PATH requires sh, bash, dash or zsh in /bin or /usr/bin")
}

const exportStart = "export PATH='"
const exportEnd = "'; "

// CustomCommand prepares a preview only. Export in the existing shell so
// pipelines, conditionals and subsequent commands share PATH. A command can
// still explicitly override it. Never parse or evaluate the command here.
func (ctx JobPathContext) CustomCommand(command string, dirs []string) (string, pathlist.Result, error) {
	if err := ctx.CheckShell(); err != nil {
		return "", pathlist.Result{}, err
	}
	if strings.TrimSpace(command) == "" || strings.ContainsAny(command, "\r\n\x00") {
		return "", pathlist.Result{}, errors.New("a single-line command is required")
	}
	if strings.HasPrefix(strings.TrimLeft(command, " \t"), "-") {
		return "", pathlist.Result{}, errors.New("cannot prefix a possible cron command option")
	}
	for _, dir := range dirs {
		// Cron processes percent signs before the shell sees the quotes.
		if strings.Contains(dir, "%") {
			return "", pathlist.Result{}, errors.New("cron treats % as input; choose a job directory without %")
		}
	}
	result, err := pathlist.Check(dirs)
	if err != nil {
		return "", pathlist.Result{}, err
	}
	// pathlist.Check rejects single quotes, backslashes and control bytes.
	native := exportStart + result.Value + exportEnd + command
	if len(native) >= 999 { // Leave space for newline and NUL in a 1000-byte buffer.
		return "", pathlist.Result{}, errors.New("command with custom PATH exceeds 998 bytes")
	}
	return native, result, nil
}
