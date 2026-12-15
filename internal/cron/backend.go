package cron

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Backend operates on complete user crontabs, including non-job lines.
type Backend interface {
	Read() (string, error)
	Install(string) error
}

type System struct{}

func (System) Read() (string, error) {
	return runCrontab("-l", "")
}

func (System) Install(content string) error {
	_, err := runCrontab("-", content)
	return err
}

func runCrontab(arg, input string) (string, error) {
	cmd := exec.Command("crontab", arg)
	cmd.Env = append(cmd.Environ(), "LC_ALL=C")
	cmd.Stdin = strings.NewReader(input)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		message := strings.TrimSpace(stderr.String())
		if arg == "-l" && cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 1 &&
			strings.HasPrefix(strings.TrimPrefix(message, "crontab: "), "no crontab for ") {
			return "", nil
		}
		if message != "" {
			return "", fmt.Errorf("crontab %s: %s (%w)", arg, message, err)
		}
		return "", fmt.Errorf("crontab %s: %w", arg, err)
	}
	return string(out), nil
}
