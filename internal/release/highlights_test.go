package release

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHighlights(t *testing.T) {
	notes, err := Current()
	require.NoError(t, err)
	require.Regexp(t, `^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$`, notes.Version)
	if tag := os.Getenv("GOTAB_RELEASE_TAG"); tag != "" {
		require.Equal(t, tag, "v"+notes.Version, "update highlights.toml before releasing")
	}
	require.NotEmpty(t, notes.Title)
	require.NotEmpty(t, notes.Highlights)
	require.LessOrEqual(t, len(notes.Highlights), 6)
	for _, h := range notes.Highlights {
		for _, text := range []string{h.Title, h.Description} {
			require.NotEmpty(t, text)
			require.NotRegexp(t, `[[:cntrl:]]`, text)
		}
	}
}
