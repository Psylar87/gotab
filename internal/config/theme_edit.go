package config

import (
	"bytes"
	"errors"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2/unstable"
)

func nodeKey(n *unstable.Node) []string {
	var keys []string
	for it := n.Key(); it.Next(); {
		keys = append(keys, string(it.Node().Data))
	}
	return keys
}

func updateTheme(data []byte, id string) ([]byte, error) {
	if !themeID.MatchString(id) {
		return nil, errors.New("invalid theme ID")
	}
	return updateAppearance(data, "theme", `"`+id+`"`)
}

// Patch only the parsed value token, preserving comments and other tables.
func updateAppearance(data []byte, key, value string) ([]byte, error) {
	if _, err := decodeSettings(data); err != nil {
		return nil, err
	}
	nl := "\n"
	if bytes.Contains(data, []byte("\r\n")) {
		nl = "\r\n"
	}
	assignment := key + " = " + value
	// An implicit appearance table (e.g. appearance.font) accepts a dotted key.
	start, end := 0, 0
	replacement := "appearance." + assignment + nl
	if bytes.HasPrefix(data, []byte("\xef\xbb\xbf")) {
		start, end = 3, 3
	}
	var table []string
	var parser unstable.Parser
	parser.Reset(data)
	for parser.NextExpression() {
		node := parser.Expression()
		switch node.Kind {
		case unstable.Table, unstable.ArrayTable:
			table = nodeKey(node)
			if slices.Equal(table, []string{"appearance"}) {
				start = int(node.Child().Raw.Offset)
				if i := bytes.IndexByte(data[start:], '\n'); i >= 0 {
					start += i + 1
					replacement = assignment + nl
				} else {
					start = len(data)
					replacement = nl + assignment
				}
				end = start
			}
		case unstable.KeyValue:
			path := slices.Concat(table, nodeKey(node))
			v := node.Value()
			if slices.Equal(path, []string{"appearance"}) && v.Kind == unstable.InlineTable {
				start = int(v.Raw.Offset) + 1
				end = start
				replacement = assignment
				if v.Child() != nil {
					replacement += ", "
				}
				for it := v.Children(); it.Next(); {
					if slices.Equal(nodeKey(it.Node()), []string{key}) {
						v = it.Node().Value()
						path = []string{"appearance", key}
						break
					}
				}
			}
			if slices.Equal(path, []string{"appearance", key}) {
				start = int(v.Raw.Offset)
				end = start + int(v.Raw.Length)
				replacement = value
				if key != "theme" {
					continue
				}
				quote := string(data[start : start+1])
				if strings.HasPrefix(string(data[start:end]), strings.Repeat(quote, 3)) {
					quote = strings.Repeat(quote, 3)
				}
				replacement = quote + strings.Trim(value, `"`) + quote
			}
		}
	}
	if parser.Error() != nil {
		return nil, errors.New("cannot safely edit config.toml")
	}
	out := slices.Concat(data[:start], []byte(replacement), data[end:])
	if s, err := decodeSettings(out); err != nil ||
		(key == "theme" && s.Theme != strings.Trim(value, `"`)) ||
		(key == "show_whats_new" && s.ShowWhatsNew) {
		return nil, errors.New("cannot safely edit config.toml")
	}
	return out, nil
}
