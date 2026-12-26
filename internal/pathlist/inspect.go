package pathlist

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

type identity struct {
	device uint64
	inode  uint64
}

func (e *Entry) warn(path, reason string) {
	e.Warnings = append(e.Warnings, Warning{Path: path, Reason: reason})
}

func (e *Entry) lookupError(path string, err error) (*identity, error) {
	switch {
	case errors.Is(err, unix.ENOENT):
		e.warn(path, Missing)
	case errors.Is(err, unix.EACCES), errors.Is(err, unix.EPERM):
		e.warn(path, Inaccessible)
	default:
		return nil, fmt.Errorf("cannot inspect %q: %w", path, err)
	}
	return nil, nil
}

// Walk both the named path and any link targets. Checking just the resolved
// directory would miss a writable parent where a link could be replaced.
func (e *Entry) inspect(uid int) (*identity, error) {
	const maxLinks = 40
	links := 0
	current := "/"
	remaining := strings.TrimPrefix(e.Dir, "/")
	var parentSticky bool
	for {
		var st unix.Stat_t
		if err := unix.Lstat(current, &st); err != nil {
			if parentSticky && errors.Is(err, unix.ENOENT) {
				return nil, fmt.Errorf("%q could be created by anyone in a shared directory", current)
			}
			return e.lookupError(current, err)
		}
		if st.Uid != 0 && int(st.Uid) != uid {
			e.warn(current, ForeignOwner)
		}
		switch st.Mode & unix.S_IFMT {
		case unix.S_IFLNK:
			links++
			if links > maxLinks {
				return nil, fmt.Errorf("too many symbolic links at %q", current)
			}
			target, err := os.Readlink(current)
			if err != nil {
				return e.lookupError(current, err)
			}
			current = filepath.Dir(current)
			if filepath.IsAbs(target) {
				current = "/"
			}
			remaining = strings.TrimLeft(target+"/"+remaining, "/")
			parentSticky = false
			continue
		case unix.S_IFDIR:
			// Continue below; symlink mode bits do not describe the target.
		default:
			return nil, fmt.Errorf("%q is not a directory", current)
		}

		// Sticky directories such as /tmp can contain existing private trees.
		// Never accept the shared directory itself as an executable search path.
		parentSticky = st.Mode&0002 != 0 && st.Mode&unix.S_ISVTX != 0
		if st.Mode&0002 != 0 && (!parentSticky || remaining == "") {
			return nil, fmt.Errorf("world-writable directory %q", current)
		}
		if st.Mode&0020 != 0 && !parentSticky {
			e.warn(current, GroupWritable)
		}
		if remaining == "" {
			mode := uint32(st.Mode) & 07777
			e.Permissions = &mode
			// Check the original spelling too: the OS may impose a lower
			// symlink limit or deny traversal through an intermediate link.
			if err := unix.Access(e.Dir, unix.X_OK); err != nil {
				return e.lookupError(current, err)
			}
			var actual unix.Stat_t
			if err := unix.Stat(e.Dir, &actual); err != nil {
				return e.lookupError(current, err)
			}
			if actual.Dev != st.Dev || actual.Ino != st.Ino || actual.Mode != st.Mode || actual.Uid != st.Uid {
				return nil, errors.New("directory changed during validation; retry")
			}
			return &identity{device: uint64(st.Dev), inode: st.Ino}, nil
		}
		var next string
		next, remaining, _ = strings.Cut(remaining, "/")
		remaining = strings.TrimLeft(remaining, "/")
		current = filepath.Join(current, next)
	}
}
