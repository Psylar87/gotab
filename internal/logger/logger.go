package logger

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/Psylar87/gotab/internal/config"
)

type JobLogger struct {
	JobID   string
	Command string
}

func NewJobLogger(jobID, command string) *JobLogger {
	return &JobLogger{
		JobID:   jobID,
		Command: command,
	}
}

func safeClose(f *os.File) {
	if err := f.Close(); err != nil {
		log.Printf("Failed to close log file: %v", err)
	}
}

func (l *JobLogger) Run() (string, error) {
	stdoutFile, err := l.createLogFile("stdout")
	if err != nil {
		return "", err
	}
	defer safeClose(stdoutFile)

	stderrFile, err := l.createLogFile("stderr")
	if err != nil {
		return "", err
	}
	defer safeClose(stderrFile)

	cmd := exec.Command("sh", "-c", l.Command)
	cmd.Stdout = stdoutFile
	cmd.Stderr = stderrFile

	startTime := time.Now()
	err = cmd.Run()
	endTime := time.Now()

	duration := endTime.Sub(startTime)
	if _, writeErr := fmt.Fprintf(stderrFile, "\n=== Job Execution ===\nTime: %s\nDuration: %v\nError: %v\n",
		startTime.Format(time.RFC3339), duration, err); writeErr != nil {
		return l.LogPath(), fmt.Errorf("write run details: %w", writeErr)
	}
	return l.LogPath(), err
}

func (l *JobLogger) createLogFile(suffix string) (*os.File, error) {
	filename := fmt.Sprintf("%s.%s.log", l.JobID, suffix)
	path := filepath.Join(config.LogPath, filename)
	return os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
}

func (l *JobLogger) LogPath() string {
	return filepath.Join(config.LogPath, l.JobID+".stdout.log")
}

func ReadLog(jobID string) (string, error) {
	stdoutPath := filepath.Join(config.LogPath, jobID+".stdout.log")
	stderrPath := filepath.Join(config.LogPath, jobID+".stderr.log")

	var content string

	if data, err := os.ReadFile(stdoutPath); err == nil {
		content += "=== STDOUT ===\n" + string(data) + "\n"
	} else if !os.IsNotExist(err) {
		return "", err
	}

	if data, err := os.ReadFile(stderrPath); err == nil {
		content += "=== STDERR ===\n" + string(data)
	} else if !os.IsNotExist(err) {
		return "", err
	}

	if content == "" {
		return "No logs available", nil
	}

	return content, nil
}
