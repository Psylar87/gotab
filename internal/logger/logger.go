package logger

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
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
	stdoutFile, err := openLog(l.JobID, "stdout", os.O_CREATE|os.O_WRONLY)
	if err != nil {
		return "", err
	}
	defer safeClose(stdoutFile)

	// Lock before truncating either stream, including across gotab processes.
	if err := syscall.Flock(int(stdoutFile.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return "", errors.New("a manual run of this job is already in progress")
		}
		return "", fmt.Errorf("lock job log: %w", err)
	}
	stderrFile, err := openLog(l.JobID, "stderr", os.O_CREATE|os.O_WRONLY)
	if err != nil {
		return "", err
	}
	defer safeClose(stderrFile)
	for _, f := range []*os.File{stdoutFile, stderrFile} {
		if err := f.Truncate(0); err != nil {
			return "", err
		}
	}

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

func openLog(id, stream string, flags int) (*os.File, error) {
	if id == "" || filepath.Base(id) != id {
		return nil, errors.New("invalid job ID")
	}
	if err := config.CheckDir(config.LogPath); err != nil {
		return nil, err
	}
	path := filepath.Join(config.LogPath, id+"."+stream+".log")
	f, err := os.OpenFile(path, flags|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		safeClose(f)
		return nil, err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !info.Mode().IsRegular() || !ok || int(stat.Uid) != os.Geteuid() || stat.Nlink != 1 || info.Mode().Perm()&0077 != 0 {
		safeClose(f)
		return nil, fmt.Errorf("unsafe log file %q: expected a private regular file (0600) with one link", path)
	}
	return f, nil
}

func (l *JobLogger) LogPath() string {
	return filepath.Join(config.LogPath, l.JobID+".stdout.log")
}

const maxLogBytes = 64 * 1024

func readTail(jobID, stream string) (string, error) {
	f, err := openLog(jobID, stream, os.O_RDONLY)
	if err != nil {
		return "", err
	}
	defer safeClose(f)
	size, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return "", err
	}
	start := max(0, size-maxLogBytes)
	data, err := io.ReadAll(io.NewSectionReader(f, start, size-start))
	if start > 0 {
		return "[earlier output omitted]\n" + string(data), err
	}
	return string(data), err
}

func ReadLog(jobID string) (string, error) {
	var content string

	if data, err := readTail(jobID, "stdout"); err == nil {
		content += "=== STDOUT ===\n" + data + "\n"
	} else if !os.IsNotExist(err) {
		return "", err
	}

	if data, err := readTail(jobID, "stderr"); err == nil {
		content += "=== STDERR ===\n" + data
	} else if !os.IsNotExist(err) {
		return "", err
	}

	if content == "" {
		return "No logs available", nil
	}

	return content, nil
}
