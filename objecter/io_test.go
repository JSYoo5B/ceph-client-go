package objecter

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/JSYoo5B/ceph-crush-go/osdmap"
	"github.com/JSYoo5B/ceph-crush-go/placement"
	"github.com/JSYoo5B/ceph-msgr-go/ceph"
	"github.com/JSYoo5B/ceph-msgr-go/client/control"
	"github.com/JSYoo5B/ceph-msgr-go/client/osd"
)

func TestPoolAdmission(t *testing.T) {
	p := osdmap.Pool{Pool: placement.Pool{Type: placement.Replicated, PGNum: 4}, PGNumPending: 4, TierOf: -1, ReadTier: -1, WriteTier: -1}
	for _, tc := range []struct {
		cluster     osdmap.Flags
		pool        osdmap.PoolFlags
		read, write error
	}{
		{0, 0, nil, nil},
		{osdmap.FlagPauseRead, 0, ErrUnavailable, nil},
		{osdmap.FlagPauseWrite, 0, nil, ErrUnavailable},
		{osdmap.FlagFull, 0, nil, ErrUnavailable},
		{0, osdmap.PoolFullQuota, nil, ErrUnavailable},
		{0, osdmap.PoolEIO, ErrUnavailable, ErrUnavailable},
		{0, osdmap.PoolSelfManagedSnap, ErrUnsupported, ErrUnsupported},
	} {
		p.Flags = tc.pool
		if checkPool(tc.cluster, p, false) != tc.read || checkPool(tc.cluster, p, true) != tc.write {
			t.Fatal(tc)
		}
	}
	p.Flags = 0
	p.ReadTier = 1
	if checkPool(0, p, false) != ErrUnsupported {
		t.Fatal("tier admitted")
	}
	p.ReadTier = -1
	p.Type = placement.Erasure
	if checkPool(0, p, true) != ErrUnsupported {
		t.Fatal("EC admitted")
	}
}

type fakeMonitor struct {
	epoch uint64
	calls int
}

func (m *fakeMonitor) Snapshot() control.State { return control.State{FSID: ceph.FSID{1}} }
func (m *fakeMonitor) MapVersion(ctx context.Context, k control.MapKind) (control.MapVersionResult, error) {
	if k != control.OSDMapKind {
		panic("wrong map")
	}
	return control.MapVersionResult{Newest: m.epoch}, ctx.Err()
}
func (m *fakeMonitor) MonCommand(_ context.Context, c ceph.Command) (ceph.Result, error) {
	m.calls++
	if string(c.JSON) != `{"prefix":"osd getmap","epoch":19}` {
		panic("wrong epoch")
	}
	return ceph.Result{Data: []byte("bad map")}, nil
}
func TestMapValidation(t *testing.T) {
	m := &fakeMonitor{}
	cache := newMaps(m)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := cache.Latest(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	for _, m.epoch = range []uint64{0, math.MaxUint32 + 1, 19, 19} {
		if s, err := cache.Latest(t.Context()); s != nil || err == nil {
			t.Fatal(m.epoch, s, err)
		}
	}
	if m.calls != 2 || cache.latest != nil {
		t.Fatal("bad map cached")
	}
}
func TestLocator(t *testing.T) {
	loc := placement.Locator{Pool: 4, Namespace: "blue", Key: "key"}
	obj := Object(loc, "name")
	if obj.Hash != Object(placement.Locator{Pool: 4, Namespace: "blue"}, "key").Hash || obj.Name != "name" || obj.Key != "key" || obj.Namespace != "blue" || obj.Pool != 4 {
		t.Fatal(obj)
	}
	if _, err := new(Engine).Do(t.Context(), loc, "name", osd.Operation{Code: osd.CopyFrom}); err != ErrUnsupported {
		t.Fatal(err)
	}
}

// Raw PG seeds reported by Tentacle's ceph osd map.
func TestWireHashes(t *testing.T) {
	for _, tc := range []struct {
		ns, name string
		hash     uint32
	}{
		{"", "sample", 0x782e0bc6}, {"blue", "sample", 0xe8672dde}, {"blue", "a-longer-object-name", 0x849d8a89}, {"", "record", 0xd9d71350},
	} {
		if got := Object(placement.Locator{Namespace: tc.ns}, tc.name).Hash; got != tc.hash {
			t.Errorf("%q/%q: %08x", tc.ns, tc.name, got)
		}
	}
}
