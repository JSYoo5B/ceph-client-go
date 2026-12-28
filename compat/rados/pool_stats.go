package rados

import (
	"context"

	"github.com/JSYoo5B/ceph-client-go/internal/errutil"
	"github.com/JSYoo5B/ceph-msgr-go/ceph/mon"
	"github.com/JSYoo5B/ceph-msgr-go/wire"
)

// PoolStat mirrors the counters returned by go-ceph. KB fields use KiB.
type PoolStat struct {
	Num_bytes                      uint64
	Num_kb                         uint64
	Num_objects                    uint64
	Num_object_clones              uint64
	Num_object_copies              uint64
	Num_objects_missing_on_primary uint64
	Num_objects_unfound            uint64
	Num_objects_degraded           uint64
	Num_rd                         uint64
	Num_rd_kb                      uint64
	Num_wr                         uint64
	Num_wr_kb                      uint64
}

// GetPoolStats reads the latest reported statistics for the entire pool.
// Monitor statistics may lag completed object operations.
func (io *IOContext) GetPoolStats() (PoolStat, error) {
	s, err := io.session()
	if err != nil {
		return PoolStat{}, err
	}
	c, ok := s.(interface {
		PoolStats(context.Context, []string) (mon.PoolStatsResult, error)
	})
	if !ok {
		return PoolStat{}, ErrInvalidIOContext
	}
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	name, err := io.poolName(ctx, s)
	if err != nil {
		return PoolStat{}, err
	}
	r, err := c.PoolStats(ctx, []string{name})
	if err != nil {
		return PoolStat{}, convertError(err)
	}
	// The monitor keys replies by name. Check for a rename or replacement.
	current, err := io.poolName(ctx, s)
	if err != nil {
		return PoolStat{}, err
	}
	if name != current {
		return PoolStat{}, ErrNotFound
	}
	p, ok := r.Pools[name]
	if !ok {
		return PoolStat{}, nil // librados defaults an absent report to zero.
	}
	stat, err := poolCounters(p.Raw, r.PerPool)
	if err != nil {
		return PoolStat{}, &localError{-errutil.EIO, err}
	}
	return stat, nil
}

// poolCounters projects an already validated mon.PoolStat.Raw onto the
// counters used by Tentacle librados_c.cc rados_ioctx_pool_stat. The session
// checks the full nested records, including the unused category map.
func poolCounters(raw []byte, perPool bool) (PoolStat, error) {
	d := wire.NewDecoder(raw)
	legacy := len(raw) > 0 && raw[0] == 4
	p := d
	if legacy {
		d.U8()
	} else {
		v, child := d.Struct(7)
		if v < 7 {
			return PoolStat{}, wire.ErrVersion
		}
		p = child
		if err := d.Done(); err != nil {
			return PoolStat{}, err
		}
	}
	cv, collection := p.Struct(2)
	sv, sum := collection.Struct(20)
	if cv < 2 || sv != 20 {
		return PoolStat{}, wire.ErrVersion
	}
	s := PoolStat{
		Num_bytes:                      sum.U64(),
		Num_objects:                    sum.U64(),
		Num_object_clones:              sum.U64(),
		Num_object_copies:              sum.U64(),
		Num_objects_missing_on_primary: sum.U64(),
		Num_objects_degraded:           sum.U64(),
		Num_objects_unfound:            sum.U64(),
		Num_rd:                         sum.U64(),
		Num_rd_kb:                      sum.U64(),
		Num_wr:                         sum.U64(),
		Num_wr_kb:                      sum.U64(),
	}
	sum.Raw(10 * 8)                     // scrub, recovery, dirty and hit set counters
	s.Num_objects_degraded += sum.U64() // misplaced
	s.Num_bytes += sum.U64()            // hit set archive
	sum.Raw(5*8 + 4*4 + 5*8)            // cache activity, mode flags and object counts
	s.Num_bytes += sum.U64()            // estimated omap bytes
	if err := sum.Err(); err != nil {
		return PoolStat{}, err
	}
	p.Raw(16) // log sizes
	if !legacy {
		p.Raw(8) // up and acting
		v, store := p.Struct(1)
		if v < 1 {
			return PoolStat{}, wire.ErrVersion
		}
		store.Raw(3 * 8)
		allocated := store.U64()
		store.Raw(4 * 8)
		omap := store.U64()
		if err := store.Err(); err != nil {
			return PoolStat{}, err
		}
		p.U32() // number of store statistics
		if perPool {
			s.Num_bytes = allocated + omap
		}
	} else if perPool {
		// Version 4 has no store statistics.
		s.Num_bytes = 0
	}
	if err := p.Err(); err != nil {
		return PoolStat{}, err
	}
	s.Num_kb = (s.Num_bytes + 1023) >> 10
	return s, nil
}
