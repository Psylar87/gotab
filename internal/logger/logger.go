package logger

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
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
	details, err := openLog(l.JobID, "run", os.O_CREATE|os.O_WRONLY)
	if err != nil {
		return "", err
	}
	defer safeClose(details)
	// Invalidate the old result before changing either stream.
	for _, f := range []*os.File{details, stdoutFile, stderrFile} {
		if err := f.Truncate(0); err != nil {
			return "", err
		}
	}

	cmd := exec.Command("sh", "-c", l.Command)
	cmd.Stdout = stdoutFile
	cmd.Stderr = stderrFile

	run := Execution{Started: time.Now()}
	err = cmd.Run()
	run.Duration = time.Since(run.Started)
	if err != nil {
		run.Error = err.Error()
	}
	run.Success = err == nil
	if writeErr := json.NewEncoder(details).Encode(run); writeErr != nil {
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

func readTail(f *os.File) (string, error) {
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

type Execution struct {
	Started  time.Time     `json:"started"`
	Duration time.Duration `json:"duration_ns"`
	Success  bool          `json:"success"`
	Error    string        `json:"error"`
}

func (e Execution) ExitCode() (int, bool) {
	value, ok := strings.CutPrefix(e.Error, "exit status ")
	code, err := strconv.Atoi(value)
	return code, ok && err == nil && code > 0
}

type Log struct {
	Stdout, Stderr string
	Run            *Execution
	Available      bool
	Running        bool
}

func readExecution(f *os.File) (*Execution, error) {
	record := Execution{Duration: -1} // Distinguish a missing duration from zero.
	data, err := io.ReadAll(io.LimitReader(f, maxLogBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxLogBytes || json.Unmarshal(data, &record) != nil ||
		record.Started.IsZero() || record.Duration < 0 || record.Success != (record.Error == "") {
		return nil, nil
	}
	return &record, nil
}

func ReadLog(jobID string) (Log, error) {
	var result Log
	var latest time.Time
	missingStream := false
	for _, stream := range []string{"stdout", "stderr", "run"} {
		f, err := openLog(jobID, stream, os.O_RDONLY)
		if os.IsNotExist(err) {
			if stream != "run" {
				missingStream = true
			} else if !result.Running {
				result.readLegacy()
			}
			continue
		}
		if err != nil {
			return Log{}, err
		}
		defer safeClose(f)
		result.Available = true
		if stream == "stdout" {
			// Hold a shared lock for a consistent snapshot, or show partial
			// output without claiming a result while the writer owns it.
			err := syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB)
			if err != nil && !errors.Is(err, syscall.EWOULDBLOCK) {
				return Log{}, err
			}
			result.Running = err != nil
		}
		info, err := f.Stat()
		if err != nil {
			return Log{}, err
		}
		if stream == "run" {
			// Missing, interrupted or stale metadata must never imply success.
			if !missingStream && !result.Running && !info.ModTime().Before(latest) {
				result.Run, err = readExecution(f)
				if err != nil {
					return Log{}, err
				}
			}
			continue
		}
		if info.ModTime().After(latest) {
			latest = info.ModTime()
		}
		data, err := readTail(f)
		if err != nil {
			return Log{}, err
		}
		if stream == "stdout" {
			result.Stdout = data
		} else {
			result.Stderr = data
		}
	}
	return result, nil
}

// v0.2.1 appended a fixed trailer to stderr. Only remove a complete,
// recognizable trailer from the display; never rewrite the original.
func (l *Log) readLegacy() {
	const marker = "\n=== Job Execution ===\nTime: "
	i := strings.LastIndex(l.Stderr, marker)
	if i < 0 {
		return
	}
	stamp, rest, _ := strings.Cut(l.Stderr[i+len(marker):], "\nDuration: ")
	elapsed, rest, _ := strings.Cut(rest, "\nError: ")
	message, ok := strings.CutSuffix(rest, "\n")
	started, timeErr := time.Parse(time.RFC3339, stamp)
	duration, durationErr := time.ParseDuration(elapsed)
	if !ok || timeErr != nil || durationErr != nil || duration < 0 || message == "" || strings.Contains(message, "\n") {
		return
	}
	if message == "<nil>" {
		message = ""
	}
	l.Run = &Execution{Started: started, Duration: duration, Error: message, Success: message == ""}
	l.Stderr = l.Stderr[:i]
}
