package rados

import (
	"context"
	"math"
	"strings"
	"sync"

	"github.com/JSYoo5B/ceph-client-go/internal/errutil"
	"github.com/JSYoo5B/ceph-msgr-go/client/control"
)

// IOContext binds a numeric pool ID to the original control session.
// It supports pool snapshots and namespace selection. Object I/O uses the acting primary.
type IOContext struct {
	mu        sync.RWMutex
	client    session
	pool      int64
	namespace string
	locator   string
	readSnap  SnapID
	version   uint64
}

// OpenIOContext resolves a pool with osd lspools. Reconnecting the Conn does
// not redirect existing handles to the new session.
func (c *Conn) OpenIOContext(pool string) (*IOContext, error) {
	s, err := c.connected()
	if err != nil {
		return nil, err
	}
	entries, err := fetchPools(context.Background(), s)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.Name == pool {
			return &IOContext{client: s, pool: *e.ID}, nil
		}
	}
	return nil, ErrNotFound
}

// Destroy releases this handle. Already submitted calls can still complete.
func (io *IOContext) Destroy() {
	io.mu.Lock()
	defer io.mu.Unlock()
	io.client = nil
	io.namespace = ""
	io.locator = ""
}

func (io *IOContext) session() (session, error) {
	if io == nil {
		return nil, ErrInvalidIOContext
	}
	io.mu.RLock()
	defer io.mu.RUnlock()
	if io.client == nil {
		return nil, ErrInvalidIOContext
	}
	return io.client, nil
}

// GetPoolID returns the numeric ID resolved by OpenIOContext.
func (io *IOContext) GetPoolID() int64 { return io.pool }

// GetPoolName looks up the current name by ID, including after a rename.
func (io *IOContext) GetPoolName() (string, error) {
	s, err := io.session()
	if err != nil {
		return "", err
	}
	return io.poolName(context.Background(), s)
}

func (io *IOContext) poolName(ctx context.Context, s session) (string, error) {
	entries, err := fetchPools(ctx, s)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if *e.ID == io.pool {
			return e.Name, nil
		}
	}
	return "", ErrNotFound
}

// SetNamespace selects the object namespace. Pool snapshots span all namespaces.
func (io *IOContext) SetNamespace(namespace string) {
	io.mu.Lock()
	defer io.mu.Unlock()
	if io.client != nil {
		io.namespace, _, _ = strings.Cut(namespace, "\x00")
	}
}

// GetNamespace returns the current namespace, initially empty.
func (io *IOContext) GetNamespace() (string, error) {
	if io == nil {
		return "", ErrInvalidIOContext
	}
	io.mu.RLock()
	defer io.mu.RUnlock()
	if io.client == nil {
		return "", ErrInvalidIOContext
	}
	return io.namespace, nil
}

// CreateSnap asks the monitor to create a named pool-wide snapshot.
// Success acknowledges the monitor change without waiting for OSD map propagation.
func (io *IOContext) CreateSnap(name string) error {
	return io.snapshot(context.Background(), control.PoolSnapshotCreate, name)
}

// RemoveSnap asks the monitor to remove a named pool-wide snapshot.
func (io *IOContext) RemoveSnap(name string) error {
	return io.snapshot(context.Background(), control.PoolSnapshotRemove, name)
}

func (io *IOContext) snapshot(ctx context.Context, op control.PoolOpKind, name string) error {
	s, err := io.session()
	if err != nil {
		return err
	}
	if strings.IndexByte(name, 0) >= 0 {
		return ErrNulInString
	}
	if io.pool > math.MaxInt32 || name == "" || len(name) > control.MaxPoolSnapshotName {
		return getError(-errutil.EINVAL)
	}
	_, err = s.PoolOp(ctx, control.PoolOpRequest{Pool: uint32(io.pool), Op: op, Name: name})
	if reply, ok := err.(*control.PoolOpError); ok {
		return getError(int(reply.Code))
	}
	return convertError(err)
}
