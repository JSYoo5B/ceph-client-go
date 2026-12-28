package rbd

import (
	"errors"
	"fmt"

	"github.com/JSYoo5B/ceph-client-go/internal/errutil"
)

// Argument and image state errors.
var (
	ErrNoIOContext     = errors.New("IOContext is missing")
	ErrNoName          = errors.New("RBD image does not have a name")
	ErrSnapshotNoName  = errors.New("RBD snapshot does not have a name")
	ErrImageNotOpen    = errors.New("RBD image not open")
	ErrImageIsOpen     = errors.New("RBD image is open")
	ErrNoNamespaceName = errors.New("Namespace value is missing")
)

// RBD resource errors preserve the Linux error code for errors.Is and errors.As.
var (
	ErrNotFound       = fmt.Errorf("RBD image not found: %w", errutil.GetError("rbd", -errutil.ENOENT))
	ErrNotExist       = ErrNotFound
	ErrExist          = errutil.GetError("rbd", -errutil.EEXIST)
	ErrNotImplemented = errutil.GetError("rbd", -errutil.ENOSYS)
	// Deprecated: use ErrImageNotOpen.
	RbdErrorImageNotOpen = ErrImageNotOpen
	// Deprecated: use ErrNotFound.
	RbdErrorNotFound = ErrNotFound
)
