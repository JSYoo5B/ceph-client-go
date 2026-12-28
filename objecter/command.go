package objecter

import (
	"context"

	"github.com/JSYoo5B/ceph-crush-go/placement"
	"github.com/JSYoo5B/ceph-msgr-go/ceph"
	"github.com/JSYoo5B/ceph-msgr-go/client/osd"
)

// OSDCommand sends one command directly to the given OSD without replay.
func (e *Engine) OSDCommand(ctx context.Context, id placement.OSD, cmd ceph.Command) (osd.CommandResult, error) {
	s, err := e.Latest(ctx)
	if err != nil {
		return osd.CommandResult{}, err
	}
	c, err := e.open(ctx, s, id)
	if err != nil {
		return osd.CommandResult{}, err
	}
	return c.Command(ctx, cmd)
}

// PGCommand routes one command to the acting primary. The JSON must include
// a pgid matching pg. A changed primary can refuse the command.
func (e *Engine) PGCommand(ctx context.Context, pg placement.PG, cmd ceph.Command) (osd.CommandResult, error) {
	s, err := e.Latest(ctx)
	if err != nil {
		return osd.CommandResult{}, err
	}
	m, err := s.Placement().Map(pg)
	if err != nil {
		return osd.CommandResult{}, err
	}
	c, err := e.open(ctx, s, m.ActingPrimary)
	if err != nil {
		return osd.CommandResult{}, err
	}
	return c.PGCommand(ctx, osd.CommandPG{Pool: uint64(pg.Pool), Seed: pg.Seed, Primary: int32(m.ActingPrimary), MapEpoch: m.Epoch}, cmd)
}
