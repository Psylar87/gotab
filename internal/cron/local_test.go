package cron

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInspectLocal(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	require.NoError(t, os.MkdirAll(bin, 0700))
	require.NoError(t, os.MkdirAll(filepath.Join(root, "Library", "Homebrew"), 0700))
	for _, tool := range []string{"brew", "example-tool"} {
		require.NoError(t, os.WriteFile(filepath.Join(bin, tool), []byte("#!/bin/sh\nexit 1\n"), 0700))
	}
	t.Setenv("HOME", root)
	t.Setenv("HOMEBREW_PREFIX", "")
	t.Setenv("PATH", bin)
	tool := filepath.Join(bin, "example-tool")
	for _, tc := range []struct {
		command string
		vars    map[string]string
		want    string
		inPath  bool
	}{
		{"example-tool -v", nil, tool, false},
		{"example-tool", map[string]string{"PATH": "/bin"}, tool, false},
		{"example-tool", map[string]string{"PATH": bin + "/:/bin"}, "", true},
		{tool + " -v", nil, "", false},
		{"echo example-tool", nil, "", false},
		{"$TOOL", nil, "", false},
	} {
		got := InspectLocal(tc.command, tc.vars)
		require.Equal(t, root, got.Home)
		require.Equal(t, root, got.BrewPrefix)
		require.Equal(t, tc.want, got.MissingTool)
		require.Equal(t, tc.inPath, got.BrewInPath)
	}
	t.Setenv("PATH", "/bin")
	t.Setenv("HOMEBREW_PREFIX", root)
	require.Equal(t, root, detectBrew())
}
