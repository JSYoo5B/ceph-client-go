// Package config reads the client bootstrap subset of Ceph configuration.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"strings"
)

// ErrSyntax deliberately omits source text, which may contain key material.
var ErrSyntax = errors.New("unsupported or malformed Ceph configuration")

// Read resolves options by section specificity, independent of file order.
// In keyring mode only the exact entity's key is eligible.
func Read(path, identity string, keyring bool) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return parse(f, identity, keyring)
}

func parse(r io.Reader, identity string, keyring bool) (map[string]string, error) {
	sections := map[string]map[string]string{"global": {}, "client": {}, identity: {}}
	current := "global"
	scanner := bufio.NewScanner(r)
	for n := 1; scanner.Scan(); n++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || line[0] == '#' || line[0] == ';' {
			continue
		}
		invalid := func() error { return fmt.Errorf("%w on line %d", ErrSyntax, n) }
		if strings.IndexByte(line, 0) >= 0 {
			return nil, invalid()
		}
		if line[0] == '[' {
			end := strings.IndexByte(line, ']')
			if end < 2 || !comment(line[end+1:]) {
				return nil, invalid()
			}
			current = strings.TrimSpace(line[1:end])
			continue
		}
		raw, v, ok := strings.Cut(line, "=")
		if !ok {
			return nil, invalid()
		}
		dst := sections[current]
		if dst == nil || keyring && current != identity {
			continue
		}
		name := strings.Join(strings.Fields(strings.ReplaceAll(raw, "-", "_")), "_")
		if keyring && name != "key" {
			continue
		}
		switch name {
		case "mon_host", "key", "fsid", "keyring":
		default:
			return nil, invalid()
		}
		v = strings.TrimSpace(v)
		if len(v) > 0 && (v[0] == '"' || v[0] == '\'') {
			end := strings.IndexByte(v[1:], v[0]) + 1
			if end == 0 || !comment(v[end+1:]) {
				return nil, invalid()
			}
			v = v[1:end]
		} else if end := strings.IndexAny(v, "#;"); end >= 0 {
			v = strings.TrimSpace(v[:end])
		}
		if strings.ContainsAny(v, "\\$") {
			return nil, invalid()
		}
		dst[name] = v
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	result := sections["global"]
	maps.Copy(result, sections["client"])
	maps.Copy(result, sections[identity])
	if keyring && result["key"] == "" {
		return nil, os.ErrNotExist
	}
	return result, nil
}

func comment(s string) bool {
	s = strings.TrimSpace(s)
	return s == "" || s[0] == '#' || s[0] == ';'
}

// Monitors extracts v2 endpoints from plain lists and Ceph address vectors.
// Brackets around IPv6 literals belong to the endpoint itself.
func Monitors(value string) []string {
	var out []string
	for _, field := range strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
		if strings.HasPrefix(field, "[v2:") || strings.HasPrefix(field, "[v1:") {
			field = field[1:]
		}
		field = strings.TrimSuffix(field, "]")
		if field != "" && !strings.HasPrefix(field, "v1:") {
			out = append(out, field)
		}
	}
	return out
}
