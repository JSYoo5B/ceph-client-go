package rados

import (
	"context"

	"github.com/JSYoo5B/ceph-crush-go/osdmap"
	"github.com/JSYoo5B/ceph-crush-go/placement"
)

func (io *IOContext) poolLayout() (osdmap.Pool, error) {
	s, err := io.session()
	if err != nil {
		return osdmap.Pool{}, err
	}
	c, ok := s.(*clusterSession)
	if !ok {
		return osdmap.Pool{}, ErrInvalidIOContext
	}
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	snapshot, err := c.objects.Latest(ctx)
	if err != nil {
		return osdmap.Pool{}, convertError(err)
	}
	p, ok := snapshot.Pool(placement.PoolID(io.pool))
	if !ok {
		return osdmap.Pool{}, ErrNotFound
	}
	return p, nil
}

// Alignment returns the stripe width in bytes from the current OSDMap.
func (io *IOContext) Alignment() (uint64, error) {
	p, err := io.poolLayout()
	return uint64(p.StripeWidth), err
}

// RequiresAlignment reports whether appends require full stripes. This
// metadata query also works on erasure-coded pools without object I/O.
func (io *IOContext) RequiresAlignment() (bool, error) {
	p, err := io.poolLayout()
	return p.Type == placement.Erasure && p.Flags&osdmap.PoolECOverwrites == 0, err
}
