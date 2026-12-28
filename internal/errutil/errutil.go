// Package errutil builds the errors that carry a Ceph return code.
package errutil

import "fmt"

// Linux errno values used by this module. Ceph return codes are the negated
// Linux numbers on every platform.
const (
	EPERM      = 1
	EOPNOTSUPP = 95
	ENOSYS     = 38
	E2BIG      = 7
	EROFS      = 30
	ERANGE     = 34
	EEXIST     = 17
	EIO        = 5
	EINVAL     = 22
	EISCONN    = 106
	ENOTCONN   = 107
	ETIMEDOUT  = 110
	ENOENT     = 2
)

// cephError is a comparable value, so errors of the same source and code are
// equal and package variables can be compared with ==.
type cephError struct {
	source string
	code   int
}

func (e cephError) Error() string {
	n := e.code
	if n < 0 {
		n = -n
	}
	if text := messages[n]; text != "" {
		return fmt.Sprintf("%s: ret=%d, %s", e.source, e.code, text)
	}
	return fmt.Sprintf("%s: ret=%d", e.source, e.code)
}

// Is matches errors of the same code from any source.
func (e cephError) Is(err error) bool {
	other, ok := err.(cephError)
	return ok && e.code == other.code
}

// ErrorCode returns the code as Ceph reported it, normally negative.
func (e cephError) ErrorCode() int { return e.code }

// GetError returns the error of a return code, or nil for zero. Errors of
// different sources match with errors.Is when their codes are equal.
func GetError(source string, code int) error {
	if code == 0 {
		return nil
	}
	return cephError{source: source, code: code}
}
