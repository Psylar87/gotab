package config

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"os"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

const (
	preferencesFile = "config.json"
	maxPreferences  = 64 << 10
)

type preferences struct {
	fields   map[string]json.RawMessage
	theme    string
	original unix.Stat_t
}

func LoadTheme(path string) (string, error) {
	dir, err := preferenceDir(path)
	if err != nil {
		return "", err
	}
	p, err := readPreferences(int(dir.Fd()))
	return p.theme, errors.Join(err, closeDir(dir))
}

func SaveTheme(path, id string) (err error) {
	dir, err := preferenceDir(path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, closeDir(dir)) }()
	// Re-read on every save to preserve settings edited since startup.
	p, err := readPreferences(int(dir.Fd()))
	if err != nil {
		return err
	}
	if p.original.Nlink != 0 && p.original.Mode&0200 == 0 {
		return errors.New("read-only config.json")
	}
	p.fields["theme"], err = json.Marshal(id)
	if err != nil {
		return err
	}
	data, err := json.Marshal(p.fields)
	if err != nil {
		return err
	}
	if len(data)+1 > maxPreferences {
		return errors.New("config.json exceeds 64 KiB")
	}
	return replacePreferences(dir, p.original, append(data, '\n'))
}

// Pin all file operations to the same verified private directory.
func preferenceDir(path string) (*os.File, error) {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	dir := os.NewFile(uintptr(fd), path)
	if err := verifyPath(dir); err != nil {
		return nil, errors.Join(err, closeDir(dir))
	}
	return dir, nil
}

func preferenceStat(fd int) (unix.Stat_t, error) {
	var st unix.Stat_t
	err := unix.Fstatat(fd, preferencesFile, &st, unix.AT_SYMLINK_NOFOLLOW)
	if errors.Is(err, unix.ENOENT) {
		return unix.Stat_t{}, nil
	}
	if err != nil {
		return unix.Stat_t{}, err
	}
	return st, checkPreferences(st, os.Geteuid())
}

func checkPreferences(st unix.Stat_t, uid int) error {
	if st.Mode&unix.S_IFMT != unix.S_IFREG || st.Nlink != 1 {
		return errors.New("config.json must be a regular file without links")
	}
	if int(st.Uid) != uid {
		return errors.New("config.json must be owned by you")
	}
	if st.Mode&0400 == 0 {
		return errors.New("config.json needs owner read permission")
	}
	return nil
}

func readPreferences(fd int) (p preferences, err error) {
	st, err := preferenceStat(fd)
	if err != nil {
		return p, err
	}
	if st.Nlink == 0 {
		p.fields = make(map[string]json.RawMessage)
		return p, nil
	}
	n, err := unix.Openat(fd, preferencesFile, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return p, err
	}
	f := os.NewFile(uintptr(n), preferencesFile)
	defer func() { err = errors.Join(err, f.Close()) }()
	if err := unix.Fstat(n, &p.original); err != nil {
		return p, err
	}
	if !samePreferences(st, p.original) {
		return p, errors.New("config.json changed; retry")
	}
	// Remove excess permissions without granting write access to a read-only file.
	if st.Mode&07777 != st.Mode&0600 {
		if err := f.Chmod(os.FileMode(st.Mode & 0600)); err != nil {
			return p, err
		}
		if err := unix.Fstat(n, &p.original); err != nil {
			return p, err
		}
	}
	data, err := io.ReadAll(io.LimitReader(f, maxPreferences+1))
	if err != nil {
		return p, err
	}
	if len(data) > maxPreferences {
		return p, errors.New("config.json exceeds 64 KiB")
	}
	if !utf8.Valid(data) || json.Unmarshal(data, &p.fields) != nil || p.fields == nil {
		return p, errors.New("invalid config.json; expected a JSON object")
	}
	if raw, ok := p.fields["theme"]; ok {
		if json.Unmarshal(raw, &p.theme) != nil || p.theme == "" {
			return preferences{}, errors.New("invalid theme in config.json")
		}
	}
	return p, nil
}

func samePreferences(a, b unix.Stat_t) bool {
	return a.Dev == b.Dev && a.Ino == b.Ino && a.Mode == b.Mode && a.Uid == b.Uid &&
		a.Nlink == b.Nlink && a.Size == b.Size && a.Ctim == b.Ctim && a.Mtim == b.Mtim
}

func replacePreferences(dir *os.File, original unix.Stat_t, data []byte) (err error) {
	fd := int(dir.Fd())
	name := ".config-" + rand.Text()
	n, err := unix.Openat(fd, name, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC, 0600)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, unix.Unlinkat(fd, name, 0))
		}
	}()
	f := os.NewFile(uintptr(n), name)
	if err = f.Chmod(0600); err == nil {
		_, err = f.Write(data)
	}
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err := verifyPath(dir); err != nil {
		return err
	}
	current, err := preferenceStat(fd)
	if err != nil {
		return err
	}
	if !samePreferences(original, current) {
		return errors.New("config.json changed; retry")
	}
	return unix.Renameat(fd, name, fd, preferencesFile)
}
