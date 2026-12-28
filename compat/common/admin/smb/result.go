package smb

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Result retains both the parsed outcome and all response fields for one resource.
type Result struct {
	resource       Resource
	success        bool
	message, state string
	fields         map[string]any
}

// UnmarshalJSON decodes a typed result.
func (r *Result) UnmarshalJSON(data []byte) error { return r.decode(data, false) }
func (r *Result) decode(data []byte, generic bool) error {
	var row struct {
		Resource json.RawMessage `json:"resource"`
		Success  bool            `json:"success"`
		Message  string          `json:"msg"`
		State    string          `json:"state"`
	}
	if err := json.Unmarshal(data, &row); err != nil {
		return err
	}
	resource, err := decodeResource(row.Resource, generic)
	if err != nil {
		return err
	}
	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	*r = Result{resource: resource, success: row.Success, message: row.Message, state: row.State, fields: fields}
	return nil
}

// Ok reports whether the server accepted this resource.
func (r *Result) Ok() bool { return r != nil && r.success }

// Resource returns the resource as reported by the server.
func (r *Result) Resource() Resource { return r.resource }

// Message returns the server's explanation.
func (r *Result) Message() string { return r.message }

// State returns the state reported by the manager.
func (r *Result) State() string { return r.state }

// Dump returns the underlying JSON fields, which may contain sensitive values.
func (r *Result) Dump() map[string]any { return r.fields }

// Error identifies a failed resource or returns an empty string on success.
func (r *Result) Error() string {
	if r.Ok() {
		return ""
	}
	if r == nil || r.resource == nil {
		return "missing resource result"
	}
	return r.resource.Identity().String() + ": " + r.message
}

// ResultGroup contains the manager's overall decision and per-resource results.
type ResultGroup struct {
	Success bool      `json:"success"`
	Results []*Result `json:"results"`
}

// Ok returns the group success flag.
func (g ResultGroup) Ok() bool { return g.Success }

// ErrorResults returns failed resources in response order.
func (g ResultGroup) ErrorResults() []*Result {
	failed := make([]*Result, 0)
	for _, r := range g.Results {
		if !r.Ok() {
			failed = append(failed, r)
		}
	}
	return failed
}

// Error summarizes resource failures.
func (g ResultGroup) Error() string {
	failed := g.ErrorResults()
	if len(failed) == 0 {
		return ""
	}
	messages := make([]string, len(failed))
	for i, r := range failed {
		messages[i] = r.Error()
	}
	return fmt.Sprintf("%d resource errors: %s", len(messages), strings.Join(messages, "; "))
}
