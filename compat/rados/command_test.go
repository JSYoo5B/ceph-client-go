package rados

import (
	"context"
	"github.com/JSYoo5B/ceph-client-go/compat/common/commands"
	"github.com/JSYoo5B/ceph-msgr-go/ceph"
	"github.com/JSYoo5B/ceph-msgr-go/client/control"
	"testing"
)

var _ commands.RadosBufferCommander = (*Conn)(nil)

type testSession struct {
	session
	route string
	cmd   ceph.Command
}

func (s *testSession) capture(route string, cmd ceph.Command) (ceph.Result, error) {
	s.route, s.cmd = route, cmd
	return ceph.Result{Data: []byte("partial"), Message: "denied", Code: -1}, &ceph.CommandError{Code: -1}
}
func (s *testSession) MonCommand(_ context.Context, cmd ceph.Command) (ceph.Result, error) {
	return s.capture("mon", cmd)
}
func (s *testSession) MgrCommand(_ context.Context, cmd ceph.Command) (ceph.Result, error) {
	return s.capture("mgr", cmd)
}
func (s *testSession) MonTellTo(_ context.Context, name string, cmd ceph.Command) (ceph.Result, error) {
	return s.capture(name, cmd)
}
func (s *testSession) PingMonitor(_ context.Context, name string) ([]byte, error) {
	return []byte(name + "\x00ok"), nil
}
func (s *testSession) Snapshot() control.State {
	return control.State{GlobalID: 43, FSID: ceph.FSID{1, 2, 3}, Manager: control.ManagerState{GlobalID: 10}}
}
func (s *testSession) Statfs(_ context.Context, pool *int64) (control.StatfsResult, error) {
	if pool != nil {
		return control.StatfsResult{}, ErrNotFound
	}
	return control.StatfsResult{KB: 1 << 42, KBUsed: 23, KBAvail: 77, Objects: 1 << 33}, nil
}
func TestCommandChannels(t *testing.T) {
	s := new(testSession)
	c := &Conn{client: s}
	args := [][]byte{[]byte(`{"prefix":`), []byte(`"status"}`)}
	const raw = `{"prefix":"status"}`
	input := []byte{0, 255}
	check := func(route string, want []byte) func([]byte, string, error) {
		return func(data []byte, status string, err error) {
			t.Helper()
			if err != ErrPermissionDenied || string(data) != "partial" || status != "denied" || s.route != route || string(s.cmd.JSON) != raw || string(s.cmd.Input) != string(want) {
				t.Fatalf("%s: %q %q %v %+v", route, data, status, err, s)
			}
		}
	}
	check("mon", nil)(c.MonCommand([]byte(raw)))
	check("mon", input)(c.MonCommandWithInputBuffer([]byte(raw), input))
	check("mgr", input)(c.MgrCommandWithInputBuffer(args, input))
	check("mgr", nil)(c.MgrCommand(args))
	check("a", nil)(c.MonCommandTarget("a", args))
	check("b", input)(c.MonCommandTargetWithInputBuffer("b", args, input))
	if reply, err := c.PingMonitor("a"); reply != "a\x00ok" || err != nil {
		t.Fatal(reply, err)
	}
}
func TestClusterInfo(t *testing.T) {
	c := &Conn{}
	if _, err := c.GetFSID(); err != ErrNotConnected || c.GetInstanceID() != 0 {
		t.Fatal(err)
	}
	if _, err := c.GetClusterStats(); err != ErrNotConnected {
		t.Fatal(err)
	}
	if _, err := c.PingMonitor("a"); err != ErrNotConnected {
		t.Fatal(err)
	}
	if _, _, err := c.MgrCommand(nil); err != ErrNotConnected {
		t.Fatal(err)
	}
	if _, _, err := c.MonCommandTarget("a", nil); err != ErrNotConnected {
		t.Fatal(err)
	}
	c.client = new(testSession)
	if id, err := c.GetFSID(); id != "01020300-0000-0000-0000-000000000000" || err != nil || c.GetInstanceID() != 43 {
		t.Fatal(id, err)
	}
	if stat, err := c.GetClusterStats(); stat != (ClusterStat{1 << 42, 23, 77, 1 << 33}) || err != nil {
		t.Fatal(stat, err)
	}
}

func TestOSDCommandValidation(t *testing.T) {
	c := &Conn{}
	for _, pg := range []string{"", "-1.1", "1", "1.0.3", "0.100000000", "1.0x02"} {
		if _, _, err := c.PGCommand([]byte(pg), nil); code(t, err) != -22 {
			t.Fatal(pg, err)
		}
	}
	if _, _, err := c.PGCommand([]byte("4.a"), nil); err != ErrNotConnected {
		t.Fatal(err)
	}
	if _, _, err := c.OsdCommand(-1, nil); code(t, err) != -22 {
		t.Fatal(err)
	}
	if _, _, err := c.OsdCommand(0, nil); err != ErrNotConnected {
		t.Fatal(err)
	}
}
