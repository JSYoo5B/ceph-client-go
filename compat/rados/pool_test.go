package rados

import (
	"context"
	"slices"
	"testing"

	"github.com/JSYoo5B/ceph-msgr-go/ceph"
)

type poolSession struct {
	session
	reply string
	err   error
}

func (s *poolSession) MonCommand(_ context.Context, cmd ceph.Command) (ceph.Result, error) {
	if string(cmd.JSON) != `{"prefix":"osd lspools","format":"json"}` || len(cmd.Input) != 0 {
		panic("unexpected pool request")
	}
	return ceph.Result{Data: []byte(s.reply)}, s.err
}

func TestPoolDirectory(t *testing.T) {
	c := &Conn{}
	if _, err := c.ListPools(); err != ErrNotConnected {
		t.Fatal(err)
	}
	s := &poolSession{reply: `[{"poolnum":3,"poolname":"one"},{"poolnum":4294967297,"poolname":"two"}]`}
	c.client = s
	if names, err := c.ListPools(); err != nil || !slices.Equal(names, []string{"one", "two"}) {
		t.Fatal(names, err)
	}
	if id, err := c.GetPoolByName("two"); err != nil || id != 4294967297 {
		t.Fatal(id, err)
	}
	if name, err := c.GetPoolByID(4294967297); err != nil || name != "two" {
		t.Fatal(name, err)
	}
	s.reply = "[]"
	if name, err := c.GetPoolByID(4294967297); name != "" || err != ErrNotFound {
		t.Fatal(name, err)
	}
	if id, err := c.GetPoolByName("two"); id != 0 || err != ErrNotFound {
		t.Fatal(id, err)
	}
	for _, s.reply = range []string{"null", "[", `[{"poolname":"a"}]`, `[{"poolnum":1,"poolname":"a"},{"poolnum":1,"poolname":"b"}]`, `[{"poolnum":1,"poolname":"a"},{"poolnum":2,"poolname":"a"}]`} {
		if names, err := c.ListPools(); names != nil || code(t, err) != -5 {
			t.Fatal(names, err)
		}
	}
	s.err = &ceph.CommandError{Code: -1}
	if _, err := c.GetPoolByName("a"); err != ErrPermissionDenied {
		t.Fatal(err)
	}
}
