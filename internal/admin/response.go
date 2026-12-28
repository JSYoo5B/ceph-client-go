package admin

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrStatusNotEmpty = errors.New("response status not empty")
	ErrBodyNotEmpty   = errors.New("response body not empty")
)

// Response preserves server output when command execution or decoding fails.
type Response struct {
	body   []byte
	status string
	cause  error
}

func Reply(data []byte, status string, err error) Response { return Response{data, status, err} }
func (r Response) Body() []byte                            { return r.body }
func (r Response) Status() string                          { return r.status }
func (r Response) Ok() bool                                { return r.cause == nil }
func (r Response) Unwrap() error                           { return r.cause }
func (r Response) Error() string {
	if r.status != "" {
		return fmt.Sprintf("%v: %q", r.cause, r.status)
	}
	return fmt.Sprint(r.cause)
}

// NotImplementedError identifies a command missing from the target daemon.
type NotImplementedError struct{ Response }

func (e NotImplementedError) Error() string {
	return "API call not implemented server-side: " + e.Status()
}
func (r Response) End() error {
	if r.Ok() {
		return nil
	}
	var coded interface{ ErrorCode() int }
	if strings.HasPrefix(r.status, "No handler found") && errors.As(r.cause, &coded) && coded.ErrorCode() == -22 {
		return NotImplementedError{r}
	}
	return r
}
func (r Response) NoStatus() Response {
	if r.Ok() && r.status != "" {
		r.cause = ErrStatusNotEmpty
	}
	return r
}
func (r Response) NoBody() Response {
	if r.Ok() && len(r.body) != 0 {
		r.cause = ErrBodyNotEmpty
	}
	return r
}
func (r Response) NoData() Response { return r.NoStatus().NoBody() }
func (r Response) EmptyBody() Response {
	if r.Ok() && len(r.body) > 0 {
		var obj map[string]json.RawMessage
		r.cause = json.Unmarshal(r.body, &obj)
		if r.Ok() && len(obj) > 0 {
			r.cause = ErrBodyNotEmpty
		}
	}
	return r
}
func (r Response) FilterPrefix(prefix string) Response {
	if r.Ok() && strings.HasPrefix(r.status, prefix) {
		r.status = ""
	}
	return r
}
func (r Response) FilterSuffix(suffix string) Response {
	if r.Ok() && strings.HasSuffix(r.status, suffix) {
		r.status = ""
	}
	return r
}
func (r Response) FilterDeprecated() Response {
	return r.FilterSuffix("call is deprecated and will be removed in a future release")
}
func (r Response) FilterBodyPrefix(prefix string) Response {
	if r.Ok() && bytes.HasPrefix(r.body, []byte(prefix)) {
		r.body = []byte{}
	}
	return r
}
func (r Response) Unmarshal(out any) Response {
	if r.Ok() {
		r.cause = json.Unmarshal(r.body, out)
	}
	return r
}
