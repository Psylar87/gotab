package pathlist

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func resolvedTempDir(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	return root
}

func TestParseManual(t *testing.T) {
	const home = "/example/My Home"
	got, err := Parse("~/bin:$HOME/tools:${HOME}/My Tools:/opt//bin/./:~:$HOME:${HOME}:/", home)
	require.NoError(t, err)
	require.Equal(t, []string{home + "/bin", home + "/tools", home + "/My Tools", "/opt/bin", home, home, home, "/"}, got)
	for _, input := range []string{
		"", ".", "./bin", "../bin", "/opt/../bin", "/alias/..", "bin", "~someone/bin",
		":/a", "/a::/b", "/b:", "/a: /b", "/a /", "/a\tb", "/a\n@daily cmd", "/a\r",
		"/a\x00b", "/a\x1b[2J", "/a\u009b", "/a\xff", "/a/$OTHER", "$HOMEfoo", "$PATH",
		"/$(cmd)", "/`cmd`", "/a;cmd", "/a|cmd", "/a&&cmd", `/a\ b`, "/a/*", "/a/{b,c}",
		`"/a"`, "/a'cmd", "/a>file", "/a<(cmd)", "${HOME:-/tmp}/bin",
	} {
		got, err := Parse(input, home)
		require.Error(t, err, "%q", input)
		require.Nil(t, got)
	}
	for _, invalid := range []string{"", ".", "relative", "/a:/b", "/a/../b", "/a\nb", "/a/$OTHER"} {
		_, err := Parse("~/bin", invalid)
		require.Error(t, err, invalid)
	}
}

func TestOrderedValue(t *testing.T) {
	root := resolvedTempDir(t)
	bin := filepath.Join(root, "My Tools")
	link := filepath.Join(root, "alias")
	missing := filepath.Join(root, "future")
	require.NoError(t, os.Mkdir(bin, 0700))
	require.NoError(t, os.Symlink("My Tools", link))
	dirs, err := Parse("~/alias:~/My Tools/:~/alias:~/future:~/future", root)
	require.NoError(t, err)
	result, err := Check(dirs)
	require.NoError(t, err)
	require.Equal(t, strings.Join([]string{link, bin, link, missing, missing}, ":"), result.Value)
	require.Len(t, result.Entries, 5)
	for i, first := range []int{0, 1, 1, 0, 4} {
		require.Equal(t, first, result.Entries[i].DuplicateOf)
	}
	require.Contains(t, result.Entries[3].Warnings, Warning{missing, "directory does not exist"})
	require.NoDirExists(t, missing)
	// Reordering changes both priority and which entry is the duplicate.
	dirs[0], dirs[1] = dirs[1], dirs[0]
	result, err = Check(dirs)
	require.NoError(t, err)
	require.Equal(t, bin, result.Entries[0].Dir)
	require.Equal(t, 1, result.Entries[1].DuplicateOf)
}

func TestCheckRejectsUnsafeEdits(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "file")
	require.NoError(t, os.WriteFile(file, []byte("example"), 0600))
	loop := filepath.Join(root, "loop")
	require.NoError(t, os.Symlink("loop", loop))
	for _, dirs := range [][]string{nil, {root, ""}, {root, "."}, {root, file}, {loop},
		{root + ":/injected"}, {root + "\n@daily cmd"}, {"~/unexpanded"}} {
		result, err := Check(dirs)
		require.Error(t, err, dirs)
		require.Empty(t, result)
	}
}

func TestInspectParentsAndLinks(t *testing.T) {
	root := resolvedTempDir(t)
	parent := filepath.Join(root, "shared")
	child := filepath.Join(parent, "bin")
	alias := filepath.Join(root, "alias")
	via := filepath.Join(parent, "link")
	require.NoError(t, os.MkdirAll(child, 0700))
	require.NoError(t, os.Symlink(child, alias))
	require.NoError(t, os.Symlink("..", via))
	require.NoError(t, os.Chmod(parent, 0770))
	result, err := Check([]string{alias})
	require.NoError(t, err)
	require.Contains(t, result.Entries[0].Warnings, Warning{parent, "group-writable directory"})
	require.NoError(t, os.Chmod(parent, 0777))
	for _, dir := range []string{parent, child, alias, via, filepath.Join(parent, "future")} {
		_, err := Check([]string{dir})
		require.ErrorContains(t, err, "world-writable")
	}
	info, err := os.Stat(parent)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0777), info.Mode().Perm())
	require.NoError(t, os.Chmod(parent, os.ModeSticky|0777))
	_, err = Check([]string{child})
	require.NoError(t, err)
	_, err = Check([]string{parent})
	require.ErrorContains(t, err, "world-writable")
	_, err = Check([]string{filepath.Join(parent, "missing")})
	require.ErrorContains(t, err, "created by anyone")
}

func TestInaccessible(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can bypass directory search permissions")
	}
	root := resolvedTempDir(t)
	dir := filepath.Join(root, "private")
	require.NoError(t, os.Mkdir(dir, 0600))
	t.Cleanup(func() { require.NoError(t, os.Chmod(dir, 0700)) })
	result, err := Check([]string{dir})
	require.NoError(t, err)
	require.Contains(t, result.Entries[0].Warnings, Warning{dir, "directory is inaccessible"})
}

func TestForeignOwner(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ownership is trusted")
	}
	entry := Entry{Dir: resolvedTempDir(t)}
	_, err := entry.inspect(os.Geteuid() + 1)
	require.NoError(t, err)
	require.Contains(t, entry.Warnings, Warning{entry.Dir, "owned by another user"})
}

func TestLinkTargetWithParentTraversal(t *testing.T) {
	root := resolvedTempDir(t)
	require.NoError(t, os.MkdirAll(filepath.Join(root, "tools", "version"), 0700))
	require.NoError(t, os.Symlink("tools/version", filepath.Join(root, "current")))
	require.NoError(t, os.Symlink("current/..", filepath.Join(root, "alias")))
	result, err := Check([]string{filepath.Join(root, "tools"), filepath.Join(root, "alias")})
	require.NoError(t, err)
	require.Equal(t, 1, result.Entries[1].DuplicateOf)
}

func TestImportOptions(t *testing.T) {
	root := resolvedTempDir(t)
	bin, alias := root+"/bin", root+"/alias"
	require.NoError(t, os.Mkdir(bin, 0700))
	require.NoError(t, os.Symlink("bin", alias))
	options, err := ImportOptions([]string{bin}, ":"+alias+":$HOME:"+root+"/future:"+root+"/future/")
	require.NoError(t, err)
	require.Len(t, options, 5)
	require.True(t, options[0].Invalid)
	require.Equal(t, 1, options[1].DuplicateOf)
	require.Equal(t, alias, options[1].Dir)
	require.True(t, options[2].Invalid)
	require.NoError(t, options[3].Err)
	require.Equal(t, 5, options[4].DuplicateOf)
	require.NoDirExists(t, root+"/future")
	require.NoError(t, os.Chmod(bin, 0777))
	options, err = ImportOptions(nil, alias)
	require.NoError(t, err)
	require.ErrorContains(t, options[0].Err, "world-writable")
	require.False(t, options[0].Invalid)
	_, err = ImportOptions([]string{bin}, alias)
	require.ErrorContains(t, err, "draft entry 1")
}

func FuzzParse(f *testing.F) {
	for _, input := range []string{"/a/b:~/bin", "${HOME}/My Tools", "/a::/b", "/a/../b", "/\x00", "/一/二"} {
		f.Add(input, "/home/example")
	}
	f.Fuzz(func(t *testing.T, input, home string) {
		dirs, err := Parse(input, home)
		if err != nil {
			return
		}
		require.Len(t, dirs, strings.Count(input, ":")+1)
		for _, dir := range dirs {
			require.True(t, filepath.IsAbs(dir))
			require.Equal(t, filepath.Clean(dir), dir)
			require.False(t, strings.ContainsAny(dir, ":\x00\r\n"))
		}
		again, err := Parse(strings.Join(dirs, ":"), "")
		require.NoError(t, err)
		require.Equal(t, dirs, again)
	})
}
