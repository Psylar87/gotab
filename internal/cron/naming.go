package cron

import (
	"path"
	"strings"
)

// Read just enough shell words for a display label. No evaluation, expansion
// or modification of the command passed to cron.
func executableName(command string) string {
	word, rest := firstWord(command)
	base := path.Base(word)
	switch base {
	case "python", "python2", "python3", "node", "nodejs", "ruby", "perl", "php",
		"bash", "dash", "sh", "zsh", "ksh":
		script, _ := firstWord(rest)
		if script != "" && !strings.HasPrefix(script, "-") && !strings.ContainsAny(script, "$`") {
			return path.Base(script)
		}
	}
	return base
}

func firstWord(s string) (string, string) {
	s = strings.TrimLeft(s, " \t")
	var b strings.Builder
	var quote rune
	escaped := false
	for i, r := range s {
		switch {
		case escaped:
			b.WriteRune(r)
			escaped = false
		case r == '\\' && quote != '\'':
			escaped = true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				b.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote = r
		case r == ' ' || r == '\t':
			return b.String(), s[i:]
		case strings.ContainsRune(";|&<>", r):
			return b.String(), ""
		default:
			b.WriteRune(r)
		}
	}
	return b.String(), ""
}
