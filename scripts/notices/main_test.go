package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestModuleNotices(t *testing.T) {
	m := module{"example.org/lib", "v1.0.0", t.TempDir()}
	var out bytes.Buffer
	if err := os.Mkdir(filepath.Join(m.dir, "LICENSES"), 0700); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(m.dir, "README"), "ignore")
	if err := moduleNotices(&out, m); err == nil {
		t.Fatal("accepted a module without a notice")
	}
	path := filepath.Join(m.dir, "license.md")
	for _, invalid := range []string{"", "  \r\n\t", "\xff"} {
		put(t, path, invalid)
		if err := moduleNotices(&out, m); err == nil {
			t.Fatalf("accepted invalid notice %q", invalid)
		}
	}
	put(t, path, "First  \r\n  Second\t\r\n\r\n")
	if err := moduleNotices(&out, m); err != nil {
		t.Fatal(err)
	}
	const heading = "\n\n## example.org/lib v1.0.0"
	const body = "\n\n```text\nFirst\n  Second\n```"
	if out.String() != heading+body {
		t.Fatalf("unexpected single notice: %q", out.String())
	}

	out.Reset()
	put(t, filepath.Join(m.dir, "NOTICE.txt"), "Extra")
	put(t, filepath.Join(m.dir, "COPYRIGHT"), "Rights")
	put(t, filepath.Join(m.dir, "COPYING"), "Terms")
	if err := moduleNotices(&out, m); err != nil {
		t.Fatal(err)
	}
	want := heading + " (COPYING)\n\n```text\nTerms\n```" +
		heading + " (COPYRIGHT)\n\n```text\nRights\n```" +
		heading + " (NOTICE.txt)\n\n```text\nExtra\n```" +
		heading + " (license.md)" + body
	if out.String() != want {
		t.Fatalf("unexpected multiple notices: %q", out.String())
	}
}

func TestCheckNeverWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notices.md")
	content := []byte("current\n")
	if err := writeOrCheck(path, content, true); err == nil {
		t.Fatal("accepted missing output")
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected missing output, got %v", err)
	}
	put(t, path, "old")
	if err := writeOrCheck(path, content, true); err == nil {
		t.Fatal("accepted stale output")
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "old" {
		t.Fatalf("check changed output: %q, %v", got, err)
	}
	if err := writeOrCheck(path, content, false); err != nil {
		t.Fatal(err)
	}
	if err := writeOrCheck(path, content, true); err != nil {
		t.Fatal(err)
	}
}
