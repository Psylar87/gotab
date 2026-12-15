package cron

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// LocalEnvironment describes the host, not variables to inject into a job.
type LocalEnvironment struct {
	Home        string
	BrewPrefix  string
	BrewInPath  bool
	MissingTool string
}

func InspectLocal(command string, vars map[string]string) LocalEnvironment {
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	local := LocalEnvironment{Home: home, BrewPrefix: detectBrew()}
	if local.BrewPrefix == "" {
		return local
	}
	search, declared := vars["PATH"]
	bin := filepath.Join(local.BrewPrefix, "bin")
	for _, dir := range filepath.SplitList(search) {
		if filepath.Clean(dir) == bin {
			local.BrewInPath = true
		}
	}
	// Only reason about a literal, unqualified first command. Never run it.
	tool, _ := firstWord(command)
	if tool == "" || strings.ContainsAny(tool, "/=$`*?[]~%") {
		return local
	}
	if !declared {
		search = "/usr/bin:/bin"
	}
	for _, dir := range filepath.SplitList(search) {
		if filepath.IsAbs(dir) && executable(filepath.Join(dir, tool)) {
			return local
		}
	}
	for _, subdir := range []string{"bin", "sbin"} {
		candidate := filepath.Join(local.BrewPrefix, subdir, tool)
		if executable(candidate) {
			local.MissingTool = candidate
			break
		}
	}
	return local
}

func executable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0
}

// Probe the launcher and Homebrew library instead of running brew or assuming
// that the existence of a shared directory like /usr/local implies a brew install.
func detectBrew() string {
	prefixes := []string{os.Getenv("HOMEBREW_PREFIX")}
	if brew, err := exec.LookPath("brew"); err == nil {
		prefixes = append(prefixes, filepath.Dir(filepath.Dir(brew)))
		if target, err := filepath.EvalSymlinks(brew); err == nil {
			prefixes = append(prefixes, filepath.Dir(filepath.Dir(target)))
		}
	}
	for _, prefix := range append(prefixes, "/opt/homebrew", "/usr/local", "/home/linuxbrew/.linuxbrew") {
		if !filepath.IsAbs(prefix) || !executable(filepath.Join(prefix, "bin", "brew")) {
			continue
		}
		for _, repo := range []string{prefix, filepath.Join(prefix, "Homebrew")} {
			info, err := os.Stat(filepath.Join(repo, "Library", "Homebrew"))
			if err == nil && info.IsDir() {
				return filepath.Clean(prefix)
			}
		}
	}
	return ""
}
