package rados

import (
	"context"
	"errors"
	"testing"

	"github.com/JSYoo5B/ceph-msgr-go/ceph"
	"github.com/JSYoo5B/ceph-msgr-go/messenger"
)

// The signatures of go-ceph v0.43.0.
var (
	_ func() (*Conn, error)                       = NewConn
	_ func(string) (*Conn, error)                 = NewConnWithUser
	_ func(*Conn, string, string) error           = (*Conn).SetConfigOption
	_ func(*Conn) error                           = (*Conn).Connect
	_ func(*Conn)                                 = (*Conn).Shutdown
	_ func(*Conn, []byte) ([]byte, string, error) = (*Conn).MonCommand
)

func code(t *testing.T, err error) int {
	t.Helper()
	var c interface{ ErrorCode() int }
	if !errors.As(err, &c) {
		t.Fatalf("%v has no error code", err)
	}
	return c.ErrorCode()
}

func TestUnconnected(t *testing.T) {
	conn, err := NewConn()
	if err != nil {
		t.Fatal(err)
	}
	conn.Shutdown()
	conn.Shutdown()
	if _, _, err := conn.MonCommand([]byte(`{"prefix":"status"}`)); err != ErrNotConnected {
		t.Errorf("MonCommand: %v", err)
	}
	if err := conn.SetConfigOption("no_such_option", "1"); code(t, err) != -2 {
		t.Errorf("unknown option: %v", err)
	}
	if err := conn.Connect(); code(t, err) != -2 {
		t.Errorf("Connect without monitors: %v", err)
	}
	if err := conn.SetConfigOption("mon_host", "192.0.2.1:3300"); err != nil {
		t.Fatal(err)
	}
	if err := conn.Connect(); code(t, err) != -22 {
		t.Errorf("Connect without a key: %v", err)
	}
}

func TestConvertError(t *testing.T) {
	if err := convertError(&ceph.CommandError{Code: -22}); err != getError(-22) {
		t.Errorf("server code: %v", err)
	}
	if got := getError(-107).Error(); got != "rados: ret=-107, Transport endpoint is not connected" {
		t.Errorf("text: %s", got)
	}
	if err := convertError(&ceph.AuthenticationError{Code: -13}); code(t, err) != -13 {
		t.Errorf("rejected key: %v", err)
	}
	for cause, want := range map[error]int{
		context.DeadlineExceeded:             -110,
		messenger.ErrClosed:                  -107,
		&ceph.AuthenticationError{Code: -13}: -5,
	} {
		err := convertError(&messenger.OutcomeUnknownError{Cause: cause})
		var unknown *messenger.OutcomeUnknownError
		if code(t, err) != want || !errors.As(err, &unknown) || !errors.Is(err, getError(want)) {
			t.Errorf("unknown outcome of %v: %v", cause, err)
		}
	}
}
