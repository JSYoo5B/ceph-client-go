package rados

import (
	"context"
	"errors"
	"testing"

	"github.com/JSYoo5B/ceph-msgr-go/client/control"
	"github.com/JSYoo5B/ceph-msgr-go/messenger"
)

type snapshotSession struct {
	poolSession
	calls  []control.PoolOpRequest
	result error
}

func (s *snapshotSession) PoolOp(_ context.Context, req control.PoolOpRequest) (control.PoolOpResult, error) {
	s.calls = append(s.calls, req)
	return control.PoolOpResult{}, s.result
}

func TestPoolHandle(t *testing.T) {
	s := &snapshotSession{}
	s.reply = `[{"poolnum":5,"poolname":"a"}]`
	c := &Conn{client: s}
	if _, err := c.OpenIOContext("other"); err != ErrNotFound {
		t.Fatal(err)
	}
	io, err := c.OpenIOContext("a")
	if err != nil || io.GetPoolID() != 5 {
		t.Fatal(err)
	}
	io.SetNamespace("blue")
	if ns, err := io.GetNamespace(); ns != "blue" || err != nil {
		t.Fatal(ns, err)
	}
	s.reply = `[{"poolnum":5,"poolname":"b"},{"poolnum":6,"poolname":"a"}]`
	c.client = &snapshotSession{}
	if name, err := io.GetPoolName(); name != "b" || err != nil {
		t.Fatal(name, err)
	}
	if err := io.CreateSnap("s"); err != nil {
		t.Fatal(err)
	}
	if len(s.calls) != 1 || s.calls[0] != (control.PoolOpRequest{Pool: 5, Op: control.PoolSnapshotCreate, Name: "s"}) {
		t.Fatal(s.calls)
	}
	s.result = &control.PoolOpError{Code: -1}
	if err := io.RemoveSnap("s"); err != ErrPermissionDenied || s.calls[1].Op != control.PoolSnapshotRemove {
		t.Fatal(err)
	}
	s.result = &messenger.OutcomeUnknownError{Cause: messenger.ErrClosed}
	var unknown *messenger.OutcomeUnknownError
	if err := io.RemoveSnap("s"); !errors.As(err, &unknown) || len(s.calls) != 3 {
		t.Fatal(err, s.calls)
	}
	io.Destroy()
	io.Destroy()
	if err := io.RemoveSnap("s"); err != ErrInvalidIOContext {
		t.Fatal(err)
	}
	if _, err := io.GetNamespace(); err != ErrInvalidIOContext {
		t.Fatal(err)
	}
}

func TestSnapshotValidation(t *testing.T) {
	s := &snapshotSession{}
	io := &IOContext{client: s, pool: 1 << 32}
	if err := io.CreateSnap("s"); code(t, err) != -22 {
		t.Fatal(err)
	}
	io.pool = 5
	if err := io.RemoveSnap("s\x00x"); err != ErrNulInString {
		t.Fatal(err)
	}
	if err := io.CreateSnap(""); code(t, err) != -22 || len(s.calls) != 0 {
		t.Fatal(err)
	}
}
