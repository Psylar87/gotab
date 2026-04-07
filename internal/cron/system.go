package cron

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

func ImportFromCrontab() ([]*CronJob, error) {
	cmd := exec.Command("crontab", "-l")
	var out bytes.Buffer
	cmd.Stdout = &out

	err := cmd.Run()
	if err != nil {
		if strings.Contains(err.Error(), "no crontab") {
			return []*CronJob{}, nil
		}
		return nil, fmt.Errorf("failed to read crontab: %w", err)
	}

	lines := strings.Split(out.String(), "\n")
	var jobs []*CronJob
	prefix := fmt.Sprintf("%d_", time.Now().Unix())

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := splitCrontabLine(line)
		if len(parts) < 2 {
			continue
		}

		schedule := parts[0]
		command := parts[1]

		if err := ValidateSchedule(schedule); err != nil {
			continue
		}

		job := &CronJob{
			Name:      prefix + fmt.Sprintf("%d", len(jobs)),
			Command:   command,
			Schedule:  schedule,
			Stopped:   false,
			CreatedAt: time.Now(),
		}
		jobs = append(jobs, job)
	}

	return jobs, nil
}

func SaveToCrontab(jobs []*CronJob) error {
	var content strings.Builder

	for _, job := range jobs {
		if job.Stopped {
			continue
		}
		content.WriteString(job.Schedule)
		content.WriteString(" ")
		content.WriteString(job.Command)
		content.WriteString("\n")
	}

	cmd := exec.Command("crontab", "-")
	cmd.Stdin = strings.NewReader(content.String())

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to save crontab: %w", err)
	}

	return nil
}

func splitCrontabLine(line string) []string {
	line = strings.TrimSpace(line)

	parts := strings.Fields(line)
	if len(parts) < 2 {
		return nil
	}

	schedule := parts[0]
	command := strings.Join(parts[1:], " ")

	return []string{schedule, command}
}
