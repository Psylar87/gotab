package config

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"golang.org/x/sys/unix"
)

const stateFile = "state.toml"

func stableVersion(value string) []uint64 {
	parts := strings.Split(value, ".")
	if len(parts) != 3 {
		return nil
	}
	var version [3]uint64
	for i, part := range parts {
		n, err := strconv.ParseUint(part, 10, 64)
		if err != nil || strconv.FormatUint(n, 10) != part {
			return nil
		}
		version[i] = n
	}
	return version[:]
}

// RecordLaunch records the highest stable release opened, even when automatic
// highlights are disabled. Existing installations predating state.toml can
// only be identified by their data directories before startup.
func RecordLaunch(path, build string, existing bool) (upgraded bool, err error) {
	value := strings.TrimPrefix(build, "v")
	current := stableVersion(value)
	if current == nil {
		return false, nil
	}
	dir, err := preferenceDir(path)
	if err != nil {
		return false, err
	}
	defer func() { err = errors.Join(err, closeDir(dir)) }()
	fd := int(dir.Fd())
	// Serialize simultaneous launches across atomic state file replacements.
	// Closing the directory releases the lock. Never delay the editor.
	if err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return false, err
	}
	p, err := readPrivateFile(fd, stateFile, nil)
	if err != nil {
		return false, err
	}
	upgraded = existing
	if p.original.Nlink != 0 {
		var state struct {
			LastSeen string `toml:"last_seen_version"`
		}
		decoder := toml.NewDecoder(bytes.NewReader(p.data)).DisallowUnknownFields()
		if err := decoder.Decode(&state); err != nil {
			return false, errors.New("invalid or unsupported state.toml")
		}
		previous := stableVersion(state.LastSeen)
		if previous == nil {
			return false, errors.New("invalid last_seen_version in state.toml")
		}
		if slices.Compare(current, previous) <= 0 {
			return false, nil
		}
		if p.original.Mode&0200 == 0 {
			return false, errors.New("read-only state.toml")
		}
		upgraded = true
	}
	data := fmt.Appendf(nil, "last_seen_version = %q\n", value)
	if err := replacePrivateFile(dir, stateFile, p.original, data); err != nil {
		return false, err
	}
	return upgraded, nil
}
