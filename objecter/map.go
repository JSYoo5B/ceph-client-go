// Package objecter binds cluster map selection to object placement.
package objecter

import (
	"context"
	"fmt"
	"math"
	"sync"

	"github.com/JSYoo5B/ceph-crush-go/osdmap"
	"github.com/JSYoo5B/ceph-crush-go/placement"
	"github.com/JSYoo5B/ceph-msgr-go/ceph"
	"github.com/JSYoo5B/ceph-msgr-go/client/control"
)

type monitor interface {
	Snapshot() control.State
	MapVersion(context.Context, control.MapKind) (control.MapVersionResult, error)
	MonCommand(context.Context, ceph.Command) (ceph.Result, error)
}

// maps caches immutable full maps for a single authenticated session.
type maps struct {
	mon    monitor
	mu     sync.Mutex
	latest *osdmap.Snapshot
}

func newMaps(mon monitor) *maps { return &maps{mon: mon} }

// Latest asks the monitor for a committed epoch and returns at least that
// epoch. Concurrent fetches cannot roll the cached map backwards.
func (m *maps) Latest(ctx context.Context) (*osdmap.Snapshot, error) {
	v, err := m.mon.MapVersion(ctx, control.OSDMapKind)
	if err != nil {
		return nil, err
	}
	if v.Newest == 0 || v.Newest > math.MaxUint32 {
		return nil, fmt.Errorf("invalid OSDMap epoch %d", v.Newest)
	}
	id := osdmap.Identity{FSID: osdmap.FSID(m.mon.Snapshot().FSID), Epoch: uint32(v.Newest)}
	if cached := m.selectMap(id, nil); cached != nil {
		return cached, nil
	}
	cmd := fmt.Sprintf(`{"prefix":"osd getmap","epoch":%d}`, id.Epoch)
	r, err := m.mon.MonCommand(ctx, ceph.Command{JSON: []byte(cmd)})
	if err != nil {
		return nil, err
	}
	next, err := osdmap.Decode(r.Data, id)
	if err != nil {
		return nil, fmt.Errorf("decode OSDMap epoch %d: %w", id.Epoch, err)
	}
	return m.selectMap(id, next), nil
}

func (m *maps) selectMap(id osdmap.Identity, next *osdmap.Snapshot) *osdmap.Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.latest != nil && m.latest.Identity().FSID == id.FSID && m.latest.Identity().Epoch >= id.Epoch {
		return m.latest
	}
	if next != nil {
		m.latest = next
	}
	return next
}

// Place resolves the actual PG and acting set at one map epoch.
func Place(s *osdmap.Snapshot, loc placement.Locator, name string) (placement.Mapping, error) {
	pg, err := s.Placement().ObjectToPG(loc, name)
	if err != nil {
		return placement.Mapping{}, err
	}
	return s.Placement().Map(pg)
}
