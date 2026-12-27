package config

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

//go:embed default.toml
var defaultDocument []byte

type Settings struct {
	Theme         string
	Frequency     string
	Hour, Minute  int
	DisplayZone   *time.Location // nil follows the system
	CheckInterval time.Duration
}

func Defaults() Settings {
	return Settings{Theme: "catppuccin-mocha", Frequency: "daily", Hour: 2, CheckInterval: 30 * time.Second}
}

var themeID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
var zoneName = regexp.MustCompile(`^[A-Za-z0-9_+-]+(/[A-Za-z0-9_+-]+)*$`)

func migrateTheme(data []byte) ([]byte, error) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(data, &fields) != nil || fields == nil {
		return nil, errors.New("invalid config.json; expected a JSON object")
	}
	raw, ok := fields["theme"]
	if !ok {
		return defaultDocument, nil
	}
	var id string
	if json.Unmarshal(raw, &id) != nil || !themeID.MatchString(id) || len(id) > 128 {
		return nil, errors.New("invalid theme in config.json")
	}
	return updateTheme(defaultDocument, id)
}

// Decode per field so a bad setting doesn't disable unrelated preferences.
// Never print arbitrary file contents or parser diagnostics to the terminal.
func decodeSettings(data []byte) (Settings, error) {
	s := Defaults()
	var root map[string]any
	if err := toml.Unmarshal(data, &root); err != nil {
		var syntax *toml.DecodeError
		if errors.As(err, &syntax) {
			line, col := syntax.Position()
			return s, fmt.Errorf("invalid config.toml at line %d, column %d", line, col)
		}
		return s, errors.New("invalid config.toml")
	}
	var invalid []string
	section := func(name string) map[string]any {
		raw, exists := root[name]
		fields, ok := raw.(map[string]any)
		if exists && !ok {
			invalid = append(invalid, name)
		}
		return fields
	}
	if raw, ok := section("appearance")["theme"]; ok {
		if id, ok := raw.(string); ok && themeID.MatchString(id) {
			s.Theme = id
		} else {
			invalid = append(invalid, "appearance.theme")
		}
	}
	schedule := section("scheduling")
	if raw, ok := schedule["default_frequency"]; ok {
		if f, ok := raw.(string); ok && slices.Contains([]string{"daily", "hourly", "weekly", "monthly", "reboot", "custom"}, f) {
			s.Frequency = f
		} else {
			invalid = append(invalid, "default_frequency")
		}
	}
	if raw, ok := schedule["default_time"]; ok {
		value, isString := raw.(string)
		if clock, err := time.Parse("15:04", value); isString && err == nil && len(value) == 5 {
			s.Hour, s.Minute = clock.Hour(), clock.Minute()
		} else {
			invalid = append(invalid, "default_time")
		}
	}
	if raw, ok := schedule["timezone"]; ok && raw != "system" {
		if name, ok := raw.(string); ok && name != "Local" && zoneName.MatchString(name) {
			if loc, err := time.LoadLocation(name); err == nil {
				s.DisplayZone = loc
			}
		}
		if s.DisplayZone == nil {
			invalid = append(invalid, "timezone")
		}
	}
	if raw, ok := section("editor")["external_check_interval"]; ok {
		if n, ok := raw.(int64); ok && n >= 1 && n <= 86400 {
			s.CheckInterval = time.Duration(n) * time.Second
		} else {
			invalid = append(invalid, "external_check_interval")
		}
	}
	if len(invalid) > 0 {
		return s, fmt.Errorf("invalid config.toml: %s; using defaults", strings.Join(invalid, ", "))
	}
	return s, nil
}
