// Command notices collects license notices for gotab's release binaries.
package main

import (
	"bytes"
	"cmp"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const regenerate = "go run ./scripts/notices"

type module struct {
	name, version, dir string
}

func modules() ([]module, error) {
	const format = "{{with .Module}}{{if not .Main}}{{.Path}}\t{{.Version}}\t{{.Dir}}{{end}}{{end}}"
	seen := make(map[module]bool)
	var result []module
	for _, system := range []string{"darwin", "linux"} {
		for _, arch := range []string{"amd64", "arm64"} {
			cmd := exec.Command("go", "list", "-deps", "-f", format, "./cmd/gotab")
			cmd.Env = append(os.Environ(), "GOOS="+system, "GOARCH="+arch, "CGO_ENABLED=0")
			cmd.Stderr = os.Stderr
			out, err := cmd.Output()
			if err != nil {
				return nil, fmt.Errorf("go list for %s/%s: %w", system, arch, err)
			}
			for line := range strings.Lines(string(out)) {
				line = strings.TrimSuffix(line, "\n")
				if line == "" {
					continue
				}
				fields := strings.Split(line, "\t")
				if len(fields) != 3 || slices.Contains(fields, "") {
					return nil, fmt.Errorf("incomplete module information: %q", line)
				}
				m := module{fields[0], fields[1], fields[2]}
				if !seen[m] {
					seen[m] = true
					result = append(result, m)
				}
			}
		}
	}
	slices.SortFunc(result, func(a, b module) int {
		return cmp.Or(cmp.Compare(a.name, b.name), cmp.Compare(a.version, b.version))
	})
	return result, nil
}

func section(out *bytes.Buffer, title, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !utf8.Valid(data) {
		return fmt.Errorf("invalid UTF-8 in %s", path)
	}
	text := strings.TrimRightFunc(string(data), unicode.IsSpace)
	if text == "" {
		return fmt.Errorf("empty notice: %s", path)
	}
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	fmt.Fprintf(out, "\n\n## %s\n\n```text\n", title)
	for line := range strings.Lines(text) {
		fmt.Fprintln(out, strings.TrimRightFunc(line, unicode.IsSpace))
	}
	out.WriteString("```")
	return nil
}

func moduleNotices(out *bytes.Buffer, m module) error {
	entries, err := os.ReadDir(m.dir) // Sorted by filename.
	if err != nil {
		return err
	}
	var names []string
	for _, entry := range entries {
		upper := strings.ToUpper(entry.Name())
		if !strings.HasPrefix(upper, "LICENSE") && !strings.HasPrefix(upper, "NOTICE") &&
			!strings.HasPrefix(upper, "COPYING") && !strings.HasPrefix(upper, "COPYRIGHT") {
			continue
		}
		info, err := os.Stat(filepath.Join(m.dir, entry.Name()))
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			names = append(names, entry.Name())
		}
	}
	if len(names) == 0 {
		return fmt.Errorf("review licensing for %s: no notice found", m.name)
	}
	for _, name := range names {
		title := m.name + " " + m.version
		if len(names) > 1 {
			title += " (" + name + ")"
		}
		if err := section(out, title, filepath.Join(m.dir, name)); err != nil {
			return err
		}
	}
	return nil
}

func generate() ([]byte, error) {
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return nil, fmt.Errorf("go env GOROOT: %w", err)
	}
	dir := strings.TrimSpace(string(root))
	license := filepath.Join(dir, "LICENSE")
	if _, err := os.Stat(license); errors.Is(err, os.ErrNotExist) {
		license = filepath.Join(filepath.Dir(dir), "LICENSE") // Homebrew's libexec layout.
	}
	var out bytes.Buffer
	out.WriteString("# Third-party notices\n\nThese notices cover the macOS and Linux release builds of gotab.\n")
	fmt.Fprintf(&out, "Regenerate with `%s`.", regenerate)
	if err := section(&out, "Go runtime, standard library and bundled Go packages", license); err != nil {
		return nil, err
	}
	if err := section(&out, "[Unicode data](https://www.unicode.org/license.txt)", "scripts/Unicode.txt"); err != nil {
		return nil, err
	}
	if err := section(&out, "Theme palettes", "scripts/themes.txt"); err != nil {
		return nil, err
	}
	deps, err := modules()
	if err != nil {
		return nil, err
	}
	for _, m := range deps {
		if err := moduleNotices(&out, m); err != nil {
			return nil, err
		}
	}
	out.WriteByte('\n')
	return out.Bytes(), nil
}

func writeOrCheck(path string, content []byte, check bool) error {
	if !check {
		return os.WriteFile(path, content, 0644)
	}
	current, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err != nil || !bytes.Equal(current, content) {
		return fmt.Errorf("%s is missing or outdated; run `%s` and review the changes", path, regenerate)
	}
	return nil
}

func main() {
	log.SetFlags(0)
	check := flag.Bool("check", false, "verify the checked-in notices without writing")
	flag.Parse()
	if flag.NArg() != 0 {
		log.Fatalf("usage: %s [--check]", regenerate)
	}
	content, err := generate()
	if err != nil {
		log.Fatal(err)
	}
	if err := writeOrCheck("THIRD_PARTY_NOTICES.md", content, *check); err != nil {
		log.Fatal(err)
	}
}
