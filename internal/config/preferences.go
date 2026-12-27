package config

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

const (
	preferencesFile = "config.toml"
	maxPreferences  = 64 << 10
)

type preferences struct {
	data     []byte
	original unix.Stat_t
}

func Load(path string) (Settings, error) {
	settings := Defaults()
	dir, err := preferenceDir(path)
	if err != nil {
		return settings, err
	}
	p, err := readPreferences(int(dir.Fd()))
	if err == nil {
		settings, err = decodeSettings(p.data)
		if err == nil && p.original.Nlink == 0 {
			err = replacePreferences(dir, p.original, p.data)
		}
	}
	return settings, errors.Join(err, closeDir(dir))
}

func SaveTheme(path, id string) error {
	return saveAppearance(path, func(data []byte) ([]byte, error) { return updateTheme(data, id) })
}

func DisableWhatsNew(path string) error {
	return saveAppearance(path, func(data []byte) ([]byte, error) {
		return updateAppearance(data, "show_whats_new", "false")
	})
}

func saveAppearance(path string, edit func([]byte) ([]byte, error)) (err error) {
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
		return errors.New("read-only config.toml")
	}
	data, err := edit(p.data)
	if err != nil {
		return err
	}
	if len(data) > maxPreferences {
		return errors.New("config.toml exceeds 64 KiB")
	}
	return replacePreferences(dir, p.original, data)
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

func preferenceStat(fd int, file string) (unix.Stat_t, error) {
	var st unix.Stat_t
	err := unix.Fstatat(fd, file, &st, unix.AT_SYMLINK_NOFOLLOW)
	if errors.Is(err, unix.ENOENT) {
		return unix.Stat_t{}, nil
	}
	if err != nil {
		return unix.Stat_t{}, err
	}
	if err := checkPreferences(st, os.Geteuid()); err != nil {
		return st, fmt.Errorf("%s %w", file, err)
	}
	return st, nil
}

func checkPreferences(st unix.Stat_t, uid int) error {
	if st.Mode&unix.S_IFMT != unix.S_IFREG || st.Nlink != 1 {
		return errors.New("must be a regular file without links")
	}
	if int(st.Uid) != uid {
		return errors.New("must be owned by you")
	}
	if st.Mode&0400 == 0 {
		return errors.New("needs owner read permission")
	}
	return nil
}

func readPreferences(fd int) (preferences, error) {
	return readPrivateFile(fd, preferencesFile, defaultDocument)
}

func readPrivateFile(fd int, file string, fallback []byte) (p preferences, err error) {
	st, err := preferenceStat(fd, file)
	if err != nil {
		return p, err
	}
	if st.Nlink == 0 {
		p.data = fallback
		return p, nil
	}
	n, err := unix.Openat(fd, file, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return p, err
	}
	f := os.NewFile(uintptr(n), file)
	defer func() { err = errors.Join(err, f.Close()) }()
	if err := unix.Fstat(n, &p.original); err != nil {
		return p, err
	}
	if !samePreferences(st, p.original) {
		return p, fmt.Errorf("%s changed; retry", file)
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
		return p, fmt.Errorf("%s exceeds 64 KiB", file)
	}
	if !utf8.Valid(data) {
		return p, fmt.Errorf("invalid %s; expected UTF-8", file)
	}
	p.data = data
	return p, nil
}

func samePreferences(a, b unix.Stat_t) bool {
	return a.Dev == b.Dev && a.Ino == b.Ino && a.Mode == b.Mode && a.Uid == b.Uid &&
		a.Nlink == b.Nlink && a.Size == b.Size && a.Ctim == b.Ctim && a.Mtim == b.Mtim
}

func replacePreferences(dir *os.File, original unix.Stat_t, data []byte) error {
	return replacePrivateFile(dir, preferencesFile, original, data)
}

func replacePrivateFile(dir *os.File, file string, original unix.Stat_t, data []byte) (err error) {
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
	current, err := preferenceStat(fd, file)
	if err != nil {
		return err
	}
	if !samePreferences(original, current) {
		return fmt.Errorf("%s changed; retry", file)
	}
	if original.Nlink == 0 {
		// Publish a complete first-run file without replacing a concurrent creation.
		if err := unix.Linkat(fd, name, fd, file, 0); err != nil {
			return err
		}
		return unix.Unlinkat(fd, name, 0)
	}
	return unix.Renameat(fd, name, fd, file)
}
