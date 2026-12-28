// Package builder discovers Ceph command signatures and prepares JSON requests
// for go-ceph compatible monitor and manager connections.
package builder

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// SignatureVar describes a named argument. Repeat "N" denotes a list.
type SignatureVar struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Req     *bool  `json:"req"`
	Choices string `json:"strings"`
	Repeat  string `json:"n"`
}

// Required defaults to true when the daemon omits req.
func (s SignatureVar) Required() bool { return s.Req == nil || *s.Req }

// SignatureElement holds either a literal prefix word or an argument.
type SignatureElement struct {
	Static   string
	Variable *SignatureVar
}

// UnmarshalJSON handles both strings and argument objects.
func (e *SignatureElement) UnmarshalJSON(raw []byte) error {
	var next SignatureElement
	if len(raw) > 0 && raw[0] == '"' {
		if err := json.Unmarshal(raw, &next.Static); err != nil {
			return err
		}
	} else {
		// Older negotiated feature sets expose the daemon's literal req
		// string. Tentacle also emits "fasle" for one optional argument.
		var arg struct {
			SignatureVar
			Required json.RawMessage `json:"req"`
		}
		if err := json.Unmarshal(raw, &arg); err != nil {
			return err
		}
		switch string(arg.Required) {
		case "", "null":
		case "true", `"true"`, `"True"`:
			arg.Req = new(bool)
			*arg.Req = true
		case "false", `"false"`, `"False"`, `"fasle"`:
			arg.Req = new(bool)
		default:
			return fmt.Errorf("unsupported req marker for %s", arg.Name)
		}
		next.Variable = &arg.SignatureVar
	}
	*e = next
	return nil
}

// Description is a single command advertised by a daemon.
type Description struct {
	Key    string
	Sig    []*SignatureElement `json:"sig"`
	Help   string              `json:"help"`
	Module string              `json:"module"`
	Perm   string              `json:"perm"`
	Flags  uint64              `json:"flags"`
}

// Prefix returns the leading literal words in order.
func (d Description) Prefix() []string {
	words := make([]string, 0, len(d.Sig))
	for _, s := range d.Sig {
		if s == nil || s.Variable != nil {
			break
		}
		words = append(words, s.Static)
	}
	return words
}

// PrefixString joins the prefix words for use in command JSON.
func (d Description) PrefixString() string { return strings.Join(d.Prefix(), " ") }

// Variables returns the argument descriptors in declaration order.
func (d Description) Variables() []*SignatureVar {
	args := make([]*SignatureVar, 0)
	for _, s := range d.Sig {
		if s != nil && s.Variable != nil {
			args = append(args, s.Variable)
		}
	}
	return args
}

// CommandDescriptions is a searchable catalog of daemon commands.
type CommandDescriptions struct{ Entries []Description }

// UnmarshalJSON appends commands in lexical key order after decoding the catalog.
func (c *CommandDescriptions) UnmarshalJSON(raw []byte) error {
	var catalog map[string]Description
	if err := json.Unmarshal(raw, &catalog); err != nil {
		return err
	}
	for _, id := range slices.Sorted(maps.Keys(catalog)) {
		cmd := catalog[id]
		cmd.Key = id
		c.Entries = append(c.Entries, cmd)
	}
	return nil
}

// Match returns commands starting with all the given words.
func (c *CommandDescriptions) Match(terms []string) []Description {
	if len(terms) == 0 {
		return c.Entries
	}
	matches := make([]Description, 0)
next:
	for _, cmd := range c.Entries {
		if len(cmd.Sig) < len(terms) {
			continue
		}
		for i, word := range terms {
			s := cmd.Sig[i]
			if s == nil || s.Variable != nil || s.Static != word {
				continue next
			}
		}
		matches = append(matches, cmd)
	}
	return matches
}

// Find is the variadic form of Match.
func (c *CommandDescriptions) Find(words ...string) []Description { return c.Match(words) }
