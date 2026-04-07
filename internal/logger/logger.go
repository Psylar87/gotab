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
	l.writeHeader(stderrFile, startTime, duration, err)

	return l.LogPath(), nil
}

func (l *JobLogger) createLogFile(suffix string) (*os.File, error) {
	filename := fmt.Sprintf("%s.%s.log", l.JobID, suffix)
	path := filepath.Join(config.LogPath, filename)
	return os.Create(path)
}

func (l *JobLogger) writeHeader(f *os.File, startTime time.Time, duration time.Duration, err error) {
	header := fmt.Sprintf("=== Job Execution ===\nTime: %s\nDuration: %v\nError: %v\n=== Output ===\n\n",
		startTime.Format(time.RFC3339), duration, err)

	if _, err := f.WriteAt([]byte(header), 0); err != nil {
		log.Printf("Failed to write log header: %v", err)
	}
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
	}

	if data, err := os.ReadFile(stderrPath); err == nil {
		content += "=== STDERR ===\n" + string(data)
	}

	if content == "" {
		return "No logs available", nil
	}

	return content, nil
}
