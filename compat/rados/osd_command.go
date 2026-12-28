package rados

import (
	"bytes"
	"context"
	"errors"
	"math"
	"strconv"
	"strings"

	"github.com/JSYoo5B/ceph-client-go/internal/errutil"
	"github.com/JSYoo5B/ceph-crush-go/placement"
	"github.com/JSYoo5B/ceph-msgr-go/ceph"
	"github.com/JSYoo5B/ceph-msgr-go/client/osd"
)

// OsdCommand sends JSON command fragments to an OSD.
func (c *Conn) OsdCommand(id int, args [][]byte) ([]byte, string, error) {
	return c.OsdCommandWithInputBuffer(id, args, nil)
}

// OsdCommandWithInputBuffer includes a separate input payload.
func (c *Conn) OsdCommandWithInputBuffer(id int, args [][]byte, input []byte) ([]byte, string, error) {
	if id < 0 || id > math.MaxInt32 {
		return nil, "", getError(-errutil.EINVAL)
	}
	return c.targetedCommand(placement.OSD(id), nil, args, input)
}

// PGCommand sends a command to the current primary of a placement group.
func (c *Conn) PGCommand(pgid []byte, args [][]byte) ([]byte, string, error) {
	return c.PGCommandWithInputBuffer(pgid, args, nil)
}

// PGCommandWithInputBuffer requires the same decimal-pool.hex-seed PG ID in
// pgid and the command JSON. It does not retry after a primary change.
func (c *Conn) PGCommandWithInputBuffer(pgid []byte, args [][]byte, input []byte) ([]byte, string, error) {
	pool, seed, ok := strings.Cut(string(pgid), ".")
	id, e1 := strconv.ParseUint(pool, 10, 63)
	n, e2 := strconv.ParseUint(seed, 16, 32)
	if !ok || e1 != nil || e2 != nil {
		return nil, "", getError(-errutil.EINVAL)
	}
	return c.targetedCommand(0, &placement.PG{Pool: placement.PoolID(id), Seed: uint32(n)}, args, input)
}

func (c *Conn) targetedCommand(id placement.OSD, pg *placement.PG, args [][]byte, input []byte) ([]byte, string, error) {
	s, err := c.connected()
	if err != nil {
		return nil, "", err
	}
	cluster, ok := s.(*clusterSession)
	if !ok {
		return nil, "", ErrNotConnected
	}
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	cmd := ceph.Command{JSON: bytes.Join(args, nil), Input: input}
	var result osd.CommandResult
	if pg == nil {
		result, err = cluster.objects.OSDCommand(ctx, id, cmd)
	} else {
		result, err = cluster.objects.PGCommand(ctx, *pg, cmd)
	}
	if errors.Is(err, osd.ErrCommandTarget) {
		return nil, err.Error(), getError(-errutil.EINVAL)
	}
	if errors.Is(err, placement.ErrNoPool) {
		return nil, "", ErrNotFound
	}
	return commandReply(result.Result, err)
}
