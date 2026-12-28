package objecter

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/JSYoo5B/ceph-crush-go/osdmap"
	"github.com/JSYoo5B/ceph-crush-go/placement"
	cephosd "github.com/JSYoo5B/ceph-msgr-go/ceph/osd"
	"github.com/JSYoo5B/ceph-msgr-go/client/control"
	"github.com/JSYoo5B/ceph-msgr-go/client/osd"
)

var (
	// ErrUnavailable reports that the map does not permit immediate I/O.
	ErrUnavailable = errors.New("objecter: primary unavailable or I/O paused")
	// ErrUnsupported identifies an unsupported pool layout or operation.
	ErrUnsupported = errors.New("objecter: unsupported pool or operation")
)

// Engine shares its caller's authenticated control session and OSD connections.
type Engine struct {
	client *control.Client
	maps   *maps
}

// New borrows a client dialed with EnableOSD, EnableOSDCachePools and
// OSDProfileReplicatedPGReplyV8. The caller closes the control client after
// all operations finish. No sessions are opened until needed.
func New(client *control.Client) *Engine { return &Engine{client: client, maps: newMaps(client)} }

// Latest returns an immutable map at least as new as the monitor version query.
func (e *Engine) Latest(ctx context.Context) (*osdmap.Snapshot, error) { return e.maps.Latest(ctx) }

func checkPool(flags osdmap.Flags, p osdmap.Pool, write bool) error {
	if p.Type != placement.Replicated || p.TierOf != osdmap.NoPool || p.ReadTier != osdmap.NoPool || p.WriteTier != osdmap.NoPool || p.Flags&osdmap.PoolSelfManagedSnap != 0 {
		return ErrUnsupported
	}
	if p.Flags&(osdmap.PoolCreating|osdmap.PoolEIO) != 0 || p.PGNumPending != p.PGNum {
		return ErrUnavailable
	}
	if write {
		if flags&(osdmap.FlagPauseWrite|osdmap.FlagFull) != 0 || p.Flags&(osdmap.PoolFull|osdmap.PoolFullQuota) != 0 {
			return ErrUnavailable
		}
	} else if flags&osdmap.FlagPauseRead != 0 {
		return ErrUnavailable
	}
	return nil
}

// Object constructs the wire locator, retaining all 32 bits of the hash.
func Object(loc placement.Locator, name string) osd.Object {
	key := loc.Key
	if key == "" {
		key = name
	}
	return osd.Object{Pool: int64(loc.Pool), Namespace: loc.Namespace, Name: name, Key: loc.Key, Hash: objectHash(loc.Namespace, key)}
}

// Do submits a single supported data, metadata or extended attribute operation
// to the acting primary of a replicated pool. Use a deadline.
// A map change can leave a request without
// a reply. A lost reply can mean a completed mutation and is never replayed.
// The caller must keep the operation's buffers unchanged until Do returns.
func (e *Engine) Do(ctx context.Context, loc placement.Locator, name string, op osd.Operation) (osd.OperationResult, error) {
	reply, err := e.Execute(ctx, loc, name, 0, op)
	if err != nil {
		return osd.OperationResult{}, err
	}
	return reply.Operations[0], nil
}

// ErrReadOnly reports a mutation attempted while reading a snapshot.
var ErrReadOnly = errors.New("objecter: snapshot is read-only")

// Execute is like Do but selects a read snapshot and returns the full OSD
// reply, including UserVersion. Zero or cephosd.NoSnap selects the head.
func (e *Engine) Execute(ctx context.Context, loc placement.Locator, name string, snap uint64, op osd.Operation) (osd.Reply, error) {
	var zero osd.Reply
	var write bool
	switch op.Code {
	case osd.WriteFull, osd.Write, osd.Delete, osd.Create, osd.Append, osd.Truncate, osd.SetXattr, osd.RemoveXattr, osd.SetOmapValues, osd.RemoveOmapKeys, osd.ClearOmap, osd.SetAllocHint, osd.Rollback:
		write = true
	case osd.Read, osd.Stat, osd.GetXattr, osd.GetXattrs, osd.GetOmapValues:
	default:
		return zero, ErrUnsupported
	}
	if snap == cephosd.NoSnap {
		snap = 0
	}
	if write && snap != 0 {
		return zero, ErrReadOnly
	}
	s, err := e.Latest(ctx)
	if err != nil {
		return zero, err
	}
	p, ok := s.Pool(loc.Pool)
	if !ok {
		return zero, placement.ErrNoPool
	}
	for p.Flags&osdmap.PoolCreating != 0 {
		select {
		case <-ctx.Done():
			return zero, ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
		s, err = e.Latest(ctx)
		if err != nil {
			return zero, err
		}
		p, ok = s.Pool(loc.Pool)
		if !ok {
			return zero, placement.ErrNoPool
		}
	}
	if err := checkPool(s.Flags(), p, write); err != nil {
		return zero, err
	}
	m, err := Place(s, loc, name)
	if err != nil {
		return zero, err
	}
	if len(m.Acting) < int(p.MinSize) {
		return zero, fmt.Errorf("%w: no acting quorum", ErrUnavailable)
	}
	conn, err := e.open(ctx, s, m.ActingPrimary)
	if err != nil {
		return zero, err
	}
	req := osd.Request{ReadSnapshot: snap, MapEpoch: m.Epoch, Object: Object(loc, name), Operations: []osd.Operation{op}}
	req.Placement = &osd.Placement{PG: osd.PG{Pool: uint64(loc.Pool), Seed: m.PG.Seed}, Primary: int32(m.ActingPrimary)}
	if write {
		now := time.Now()
		req.ModificationTime = osd.Time{Seconds: uint32(now.Unix()), Nanoseconds: uint32(now.Nanosecond())}
	}
	reply, err := conn.Request(ctx, req)
	if err != nil {
		return reply, err
	}
	if len(reply.Operations) != 1 || reply.Operations[0].Code != op.Code {
		return zero, errors.New("objecter: unexpected operation reply")
	}
	result := reply.Operations[0]
	if result.Result < 0 {
		return reply, &osd.Error{Code: result.Result}
	}
	return reply, nil
}

func (e *Engine) open(ctx context.Context, s *osdmap.Snapshot, id placement.OSD) (*osd.Connection, error) {
	target, ok := s.OSD(id)
	if !ok || !target.Up || !target.Exists {
		return nil, fmt.Errorf("%w: osd.%d is unavailable", ErrUnavailable, id)
	}
	for _, a := range target.Addrs {
		if a.Type == osdmap.AddrMsgr2 && a.AddrPort.IsValid() && !a.AddrPort.Addr().IsUnspecified() && a.AddrPort.Port() != 0 {
			address := fmt.Sprintf("v2:%s/%d", a.AddrPort, a.Nonce)
			return osd.Open(ctx, e.client, osd.Target{ID: int32(id), Address: address})
		}
	}
	return nil, fmt.Errorf("%w: no v2 address", ErrUnavailable)
}
