// Package release provides offline highlights for the installed release.
package release

import (
	_ "embed"

	"github.com/pelletier/go-toml/v2"
)

//go:embed highlights.toml
var document []byte

type Notes struct {
	Version    string
	Title      string
	Highlights []struct{ Title, Description string }
}

func Current() (Notes, error) {
	var notes Notes
	err := toml.Unmarshal(document, &notes)
	return notes, err
}
