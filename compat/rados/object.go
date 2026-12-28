package rados

import (
	"context"
	"encoding/binary"
	"errors"
	"strings"
	"time"

	"github.com/JSYoo5B/ceph-client-go/internal/errutil"
	"github.com/JSYoo5B/ceph-client-go/objecter"
	"github.com/JSYoo5B/ceph-crush-go/placement"
	"github.com/JSYoo5B/ceph-msgr-go/client/osd"
)

// ObjectStat reports the object length and modification time in whole seconds.
type ObjectStat struct {
	Size    uint64
	ModTime time.Time
}

// SetLocator selects a placement key. An empty key restores object-name placement.
func (io *IOContext) SetLocator(key string) {
	io.mu.Lock()
	defer io.mu.Unlock()
	if io.client != nil {
		io.locator, _, _ = strings.Cut(key, "\x00")
	}
}

func (io *IOContext) submit(name string, op osd.Operation) ([]byte, error) {
	if io == nil {
		return nil, ErrInvalidIOContext
	}
	io.mu.RLock()
	s, ok := io.client.(*clusterSession)
	snap := io.readSnap
	loc := placement.Locator{Pool: placement.PoolID(io.pool), Namespace: io.namespace, Key: io.locator}
	io.mu.RUnlock()
	if !ok {
		return nil, ErrInvalidIOContext
	}
	if strings.IndexByte(name, 0) >= 0 {
		return nil, ErrNulInString
	}
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	r, err := s.objects.Execute(ctx, loc, name, uint64(snap), op)
	if err != nil {
		if e, ok := err.(*osd.Error); ok {
			return nil, getError(int(e.Code))
		}
		if errors.Is(err, objecter.ErrReadOnly) {
			return nil, getError(-errutil.EROFS)
		}
		if errors.Is(err, placement.ErrNoPool) {
			return nil, ErrNotFound
		}
		return nil, convertError(err)
	}
	io.mu.Lock()
	io.version = r.UserVersion
	io.mu.Unlock()
	return r.Operations[0].Data, nil
}

// WriteFull replaces the entire object.
func (io *IOContext) WriteFull(oid string, data []byte) error {
	_, err := io.submit(oid, osd.Operation{Code: osd.WriteFull, Length: uint64(len(data)), Data: data})
	return err
}

// Write writes data at the byte offset without truncating the object.
func (io *IOContext) Write(oid string, data []byte, offset uint64) error {
	_, err := io.submit(oid, osd.Operation{Code: osd.Write, Offset: offset, Length: uint64(len(data)), Data: data})
	return err
}

// Read copies up to len(data) bytes. End of object returns zero and nil.
func (io *IOContext) Read(oid string, data []byte, offset uint64) (int, error) {
	b, err := io.submit(oid, osd.Operation{Code: osd.Read, Offset: offset, Length: uint64(len(data))})
	if err != nil {
		return 0, err
	}
	return copy(data, b), nil
}

// Delete removes one object.
func (io *IOContext) Delete(oid string) error {
	_, err := io.submit(oid, osd.Operation{Code: osd.Delete})
	return err
}

// Stat returns size and modification time.
func (io *IOContext) Stat(object string) (ObjectStat, error) {
	b, err := io.submit(object, osd.Operation{Code: osd.Stat})
	if err != nil {
		return ObjectStat{}, err
	}
	if len(b) != 16 {
		return ObjectStat{}, getError(-errutil.EIO)
	}
	return ObjectStat{Size: binary.LittleEndian.Uint64(b), ModTime: time.Unix(int64(binary.LittleEndian.Uint32(b[8:])), 0)}, nil
}

// WaitForLatestOSDMap obtains a local map at least as new as the monitor's
// committed epoch at the time of the query. It does not wait for OSDs.
func (c *Conn) WaitForLatestOSDMap() error {
	s, err := c.connected()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	cluster, ok := s.(*clusterSession)
	if !ok {
		return ErrNotConnected
	}
	_, err = cluster.objects.Latest(ctx)
	return convertError(err)
}

// CreateOption controls how Create handles an existing object.
type CreateOption int

const (
	// CreateIdempotent leaves an existing object intact.
	CreateIdempotent = 0
	// CreateExclusive fails with ErrObjectExists for an existing object.
	CreateExclusive = 1
)

// Create creates an empty object or applies the selected existence policy.
func (io *IOContext) Create(oid string, exclusive CreateOption) error {
	op := osd.Operation{Code: osd.Create}
	switch exclusive {
	case CreateExclusive:
		op.Flags = osd.ExclusiveCreate
	case CreateIdempotent:
	default:
		return getError(-errutil.EINVAL)
	}
	_, err := io.submit(oid, op)
	return err
}

// Append adds data to the end of the object in one request.
func (io *IOContext) Append(oid string, data []byte) error {
	_, err := io.submit(oid, osd.Operation{Code: osd.Append, Data: data, Length: uint64(len(data))})
	return err
}

// Truncate changes the length of an object, zero-filling extensions.
func (io *IOContext) Truncate(oid string, size uint64) error {
	_, err := io.submit(oid, osd.Operation{Code: osd.Truncate, Offset: size})
	return err
}

// SetAllocationHint sends advisory object and write sizes to the OSD.
func (io *IOContext) SetAllocationHint(oid string, expectedObjectSize, expectedWriteSize uint64, flags AllocHintFlags) error {
	_, err := io.submit(oid, osd.Operation{Code: osd.SetAllocHint, Flags: osd.FailOK, AllocHint: osd.AllocHint{ExpectedObjectSize: expectedObjectSize, ExpectedWriteSize: expectedWriteSize, Flags: osd.AllocHintFlags(flags)}})
	return err
}

// GetLastVersion returns the user version from the last successful object reply.
func (io *IOContext) GetLastVersion() (uint64, error) {
	if io == nil {
		return 0, ErrInvalidIOContext
	}
	io.mu.RLock()
	defer io.mu.RUnlock()
	if io.client == nil {
		return 0, ErrInvalidIOContext
	}
	return io.version, nil
}
