package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

var (
	DataPath   string
	BackupPath string
	LogPath    string
)

func EnsureDirs() error {
	_, err := PrepareLaunchDirs()
	return err
}

// PrepareLaunchDirs reports whether the standard data directories already
// existed. An empty, user-created GOTAB_HOME alone is not an upgrade.
func PrepareLaunchDirs() (bool, error) {
	DataPath = os.Getenv("GOTAB_HOME")
	repair := DataPath == ""
	if repair {
		home, err := os.UserHomeDir()
		if err != nil {
			return false, fmt.Errorf("set GOTAB_HOME to a private directory: %w", err)
		}
		if !filepath.IsAbs(home) {
			return false, errors.New("HOME must be an absolute path or set GOTAB_HOME to a private directory")
		}
		DataPath = filepath.Join(home, ".gotab")
	}
	DataPath = filepath.Clean(DataPath)
	BackupPath = filepath.Join(DataPath, "backups")
	LogPath = filepath.Join(DataPath, "logs")
	if !repair {
		// Explicit data paths may include missing parent directories.
		if err := os.MkdirAll(filepath.Dir(DataPath), 0700); err != nil {
			return false, fmt.Errorf("cannot create parent of %q: %w", DataPath, underlying(err))
		}
	}
	root, err := prepareDir(unix.AT_FDCWD, DataPath, DataPath, repair)
	if err != nil {
		return false, err
	}
	existing := true
	for _, path := range []string{BackupPath, LogPath} {
		var st unix.Stat_t
		if unix.Fstatat(int(root.Fd()), filepath.Base(path), &st, unix.AT_SYMLINK_NOFOLLOW) != nil || st.Mode&unix.S_IFMT != unix.S_IFDIR {
			existing = false
		}
		// Resolve children relative to the verified directory, even if its
		// pathname is replaced while startup is in progress.
		child, err := prepareDir(int(root.Fd()), filepath.Base(path), path, repair)
		if err != nil {
			return false, errors.Join(err, closeDir(root))
		}
		if err := closeDir(child); err != nil {
			return false, errors.Join(err, closeDir(root))
		}
	}
	return existing, errors.Join(verifyPath(root), closeDir(root))
}

func closeDir(dir *os.File) error {
	if err := dir.Close(); err != nil {
		return fmt.Errorf("cannot close %q: %w", dir.Name(), underlying(err))
	}
	return nil
}

// Keep the path quoted exactly once, even for filesystem errors.
func underlying(err error) error {
	var pe *os.PathError
	if errors.As(err, &pe) {
		return pe.Err
	}
	return err
}

func prepareDir(parent int, name, path string, repair bool) (*os.File, error) {
	if err := unix.Mkdirat(parent, name, 0700); err != nil && !errors.Is(err, unix.EEXIST) {
		return nil, fmt.Errorf("cannot create directory %q: %w", path, err)
	}
	info, err := ownedDir(path, os.Geteuid())
	if err != nil {
		return nil, err
	}
	mode := info.Mode().Perm()
	if mode != 0700 && (!repair || mode&0700 != 0700) {
		return nil, permissionError(path, mode)
	}
	fd, err := unix.Openat(parent, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("cannot open directory %q: %w", path, err)
	}
	dir := os.NewFile(uintptr(fd), path)
	if err := secureDir(dir, info); err != nil {
		return nil, errors.Join(err, closeDir(dir))
	}
	return dir, nil
}

type directory interface {
	Name() string
	Stat() (os.FileInfo, error)
	Chmod(os.FileMode) error
}

// Only chmod the directory we inspected. Never follow a replacement path.
func secureDir(dir directory, original os.FileInfo) error {
	info, err := dir.Stat()
	if err != nil {
		return fmt.Errorf("cannot inspect %q: %w", dir.Name(), underlying(err))
	}
	if !os.SameFile(original, info) || info.Mode() != original.Mode() || !ownedBy(info, os.Geteuid()) {
		return fmt.Errorf("directory %q changed during startup; retry", dir.Name())
	}
	if info.Mode().Perm() != 0700 {
		if err := dir.Chmod(0700); err != nil {
			return fmt.Errorf("cannot secure %q (mode %04o, need 0700): %w; set GOTAB_HOME to a private directory", dir.Name(), info.Mode().Perm(), underlying(err))
		}
	}
	return verifyPath(dir)
}

func verifyPath(dir directory) error {
	info, err := dir.Stat()
	if err != nil {
		return fmt.Errorf("cannot inspect %q: %w", dir.Name(), underlying(err))
	}
	current, err := ownedDir(dir.Name(), os.Geteuid())
	if err != nil {
		return err
	}
	if !os.SameFile(info, current) {
		return fmt.Errorf("directory %q changed during startup; retry", dir.Name())
	}
	if mode := current.Mode().Perm(); mode != 0700 {
		return permissionError(dir.Name(), mode)
	}
	return nil
}

func ownedDir(path string, uid int) (os.FileInfo, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("cannot inspect %q: %w", path, underlying(err))
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("%q is a symbolic link; use a private directory instead", path)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%q is not a directory", path)
	}
	if !ownedBy(info, uid) {
		return nil, fmt.Errorf("%q must be owned by the current user", path)
	}
	return info, nil
}

func ownedBy(info os.FileInfo, uid int) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(stat.Uid) == uid
}

func permissionError(path string, mode os.FileMode) error {
	hint := "choose a private directory with GOTAB_HOME"
	printable := utf8.ValidString(path) && strings.IndexFunc(path, func(r rune) bool { return !unicode.IsPrint(r) }) < 0
	if printable && filepath.IsAbs(path) && path != "/" && path != filepath.Clean(os.Getenv("HOME")) {
		hint = "if dedicated to gotab, run: chmod 700 '" + strings.ReplaceAll(path, "'", "'\\''") + "'"
	}
	return fmt.Errorf("%q must be a private directory (mode %04o, need 0700); %s", path, mode, hint)
}

// CheckDir never repairs permissions during backup or logging.
func CheckDir(path string) error {
	info, err := ownedDir(path, os.Geteuid())
	if err != nil {
		return err
	}
	if mode := info.Mode().Perm(); mode != 0700 {
		return permissionError(path, mode)
	}
	return nil
}
