package rados

import (
	"errors"
	"strings"
	"sync"
	"testing"
)

var (
	_ func(string, string) (*Conn, error) = NewConnWithClusterAndUser
	_ func(*Conn, string) (string, error) = (*Conn).GetConfigOption
)

func TestNamedConnection(t *testing.T) {
	c, err := NewConnWithClusterAndUser("east", "client.reader")
	if err != nil || c.identity != "client.reader" || c.cluster != "east" {
		t.Fatal("named client", err)
	}
	for _, name := range []string{"reader", "osd.1", "client."} {
		if c, err := NewConnWithClusterAndUser("east", name); c != nil || code(t, err) != -22 {
			t.Fatal(name, err)
		}
	}
	if _, err := NewConnWithClusterAndUser("east", "client.a\x00b"); err != ErrNulInString {
		t.Fatal(err)
	}
	if v, err := c.GetConfigOption("mon_host"); err != nil || v != "" {
		t.Fatal(v, err)
	}
	if v, err := c.GetConfigOption("missing"); err != ErrNotFound || v != "" {
		t.Fatal(v, err)
	}
	var wg sync.WaitGroup
	for _, value := range []string{"one", "two", strings.Repeat("a", 5000)} {
		wg.Go(func() {
			if err := c.SetConfigOption("mon_host", value); err != nil {
				t.Error(err)
			}
			if v, err := c.GetConfigOption("mon_host"); err != nil || v == "" {
				t.Error(err)
			}
		})
	}
	wg.Wait()
}

func TestPublicErrors(t *testing.T) {
	for err, n := range map[error]int{ErrPermissionDenied: -1, ErrNotFound: -2, ErrObjectExists: -17} {
		if code(t, err) != n || !errors.Is(getError(n), err) {
			t.Fatal(err)
		}
	}
	if RadosErrorNotFound != ErrNotFound || RadosErrorPermissionDenied != ErrPermissionDenied {
		t.Fatal("deprecated aliases differ")
	}
}
