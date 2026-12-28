package rados

import (
	"context"
	"errors"

	"github.com/JSYoo5B/ceph-client-go/internal/errutil"
	"github.com/JSYoo5B/ceph-msgr-go/ceph"
	"github.com/JSYoo5B/ceph-msgr-go/messenger"
)

// ErrNotConnected is returned when functions are called without a RADOS
// connection.
var ErrNotConnected = getError(-errutil.ENOTCONN)

func getError(code int) error { return errutil.GetError("rados", code) }

// localError is a failure that no server code describes. It has an ErrorCode
// like any other error of this package and keeps the cause, so errors.As can
// still find a messenger.OutcomeUnknownError.
type localError struct {
	code  int
	cause error
}

func (e *localError) Error() string   { return getError(e.code).Error() + ": " + e.cause.Error() }
func (e *localError) ErrorCode() int  { return e.code }
func (e *localError) Unwrap() []error { return []error{getError(e.code), e.cause} }

// convertError maps a failure of the communication layer to a return code.
func convertError(err error) error {
	var (
		unknown *messenger.OutcomeUnknownError
		command *ceph.CommandError
		auth    *ceph.AuthenticationError
	)
	switch {
	case err == nil:
		return nil
	case errors.As(err, &command):
		return getError(int(command.Code))
	case errors.As(err, &unknown):
		// The command may have run. The cause must stay visible even when it
		// is a rejected renewal or a closed connection.
	case errors.As(err, &auth) && auth.Code < 0:
		return &localError{int(auth.Code), err}
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return &localError{-errutil.ETIMEDOUT, err}
	case errors.Is(err, messenger.ErrClosed):
		return &localError{-errutil.ENOTCONN, err}
	}
	return &localError{-errutil.EIO, err}
}

var (
	// ErrNotFound reports a missing resource.
	ErrNotFound = getError(-errutil.ENOENT)
	// ErrPermissionDenied reports EPERM.
	ErrPermissionDenied = getError(-errutil.EPERM)
	// ErrObjectExists reports an exclusive creation conflict.
	ErrObjectExists = getError(-errutil.EEXIST)
	// ErrEmptyArgument reports a required nonempty collection.
	ErrEmptyArgument = errors.New("Argument must contain at least one item")
	// ErrInvalidIOContext identifies an unusable I/O context.
	ErrInvalidIOContext = errors.New("IOContext is not ready for use")
	// ErrOperationIncomplete identifies a step with no result yet.
	ErrOperationIncomplete = errors.New("Operation has not been performed yet")
	// ErrNulInString reports embedded NUL in a string argument.
	ErrNulInString = errors.New("string must not contain a NUL byte")
	// RadosErrorNotFound aliases ErrNotFound.
	//
	// Deprecated: use ErrNotFound.
	RadosErrorNotFound = ErrNotFound
	// RadosErrorPermissionDenied aliases ErrPermissionDenied.
	//
	// Deprecated: use ErrPermissionDenied.
	RadosErrorPermissionDenied = ErrPermissionDenied
)
