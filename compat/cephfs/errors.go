package cephfs

import (
	"errors"
	"github.com/JSYoo5B/ceph-client-go/internal/errutil"
)

// Filesystem errors for argument validation, connection state and server replies.
var (
	ErrEmptyArgument  = errors.New("Argument must contain at least one item")
	ErrNotConnected   = errutil.GetError("cephfs", -errutil.ENOTCONN)
	ErrNotExist       = errutil.GetError("cephfs", -errutil.ENOENT)
	ErrOpNotSupported = errutil.GetError("cephfs", -errutil.EOPNOTSUPP)
	ErrNotImplemented = errutil.GetError("cephfs", -errutil.ENOSYS)
)
