package rados

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/JSYoo5B/ceph-client-go/internal/errutil"
	"github.com/JSYoo5B/ceph-msgr-go/ceph"
	cephosd "github.com/JSYoo5B/ceph-msgr-go/ceph/osd"
	"github.com/JSYoo5B/ceph-msgr-go/client/osd"
)

// SnapID identifies a RADOS snapshot in one pool.
type SnapID uint64

type poolSnapshot struct {
	ID    SnapID `json:"snapid"`
	Name  string `json:"name"`
	Stamp string `json:"stamp"`
}

func (io *IOContext) snapshots(ctx context.Context) ([]poolSnapshot, error) {
	s, err := io.session()
	if err != nil {
		return nil, err
	}
	result, err := s.MonCommand(ctx, ceph.Command{JSON: []byte(`{"prefix":"osd pool ls","detail":"detail","format":"json"}`)})
	if err != nil {
		return nil, convertError(err)
	}
	var pools []struct {
		ID        *int64         `json:"pool_id"`
		Snapshots []poolSnapshot `json:"pool_snaps"`
	}
	invalid := getError(-errutil.EIO)
	if err := json.Unmarshal(result.Data, &pools); err != nil {
		return nil, &localError{-errutil.EIO, err}
	}
	if pools == nil {
		return nil, invalid
	}
	var found []poolSnapshot
	for _, p := range pools {
		if p.ID == nil {
			return nil, invalid
		}
		if *p.ID != io.pool {
			continue
		}
		if found != nil || p.Snapshots == nil {
			return nil, invalid
		}
		found = p.Snapshots
	}
	if found == nil {
		return nil, ErrNotFound
	}
	ids := make(map[SnapID]bool, len(found))
	names := make(map[string]bool, len(found))
	for _, snap := range found {
		if snap.ID == 0 || snap.Name == "" || ids[snap.ID] || names[snap.Name] {
			return nil, invalid
		}
		ids[snap.ID] = true
		names[snap.Name] = true
	}
	return found, nil
}

// ListSnaps returns named snapshot IDs in ascending order. Snapshot queries
// require monitor access to osd pool ls detail.
func (io *IOContext) ListSnaps() ([]SnapID, error) {
	snaps, err := io.snapshots(context.Background())
	if err != nil {
		return nil, err
	}
	ids := make([]SnapID, len(snaps))
	for i, s := range snaps {
		ids[i] = s.ID
	}
	slices.Sort(ids)
	return ids, nil
}

// LookupSnap looks up a named snapshot in this pool.
func (io *IOContext) LookupSnap(name string) (SnapID, error) {
	snaps, err := io.snapshots(context.Background())
	if err != nil {
		return 0, err
	}
	for _, s := range snaps {
		if s.Name == name {
			return s.ID, nil
		}
	}
	return 0, ErrNotFound
}

// GetSnapName returns the name of a pool snapshot by ID.
func (io *IOContext) GetSnapName(id SnapID) (string, error) {
	snaps, err := io.snapshots(context.Background())
	if err != nil {
		return "", err
	}
	for _, s := range snaps {
		if s.ID == id {
			return s.Name, nil
		}
	}
	return "", ErrNotFound
}

// GetSnapStamp returns the creation time at the whole-second precision of
// librados. A timestamp without a UTC offset cannot identify a unique instant.
func (io *IOContext) GetSnapStamp(id SnapID) (time.Time, error) {
	epoch := time.Unix(0, 0)
	snaps, err := io.snapshots(context.Background())
	if err != nil {
		return epoch, err
	}
	for _, s := range snaps {
		if s.ID != id {
			continue
		}
		for _, layout := range []string{"2006-01-02T15:04:05-0700", time.RFC3339Nano} {
			if stamp, err := time.Parse(layout, s.Stamp); err == nil {
				return time.Unix(stamp.Unix(), 0), nil
			}
		}
		return epoch, getError(-errutil.EIO)
	}
	return epoch, ErrNotFound
}

// SnapHead restores reads from the current object.
const SnapHead = SnapID(cephosd.NoSnap)

// SetReadSnap selects a snapshot for subsequent reads. Select SnapHead before writing.
func (io *IOContext) SetReadSnap(id SnapID) error {
	if io == nil {
		return ErrInvalidIOContext
	}
	io.mu.Lock()
	defer io.mu.Unlock()
	if io.client == nil {
		return ErrInvalidIOContext
	}
	io.readSnap = id
	return nil
}

// RollbackSnap restores a single object from a named pool snapshot.
func (io *IOContext) RollbackSnap(oid, snapName string) error {
	id, err := io.LookupSnap(snapName)
	if err != nil {
		return err
	}
	_, err = io.submit(oid, osd.Operation{Code: osd.Rollback, Snapshot: uint64(id)})
	return err
}
