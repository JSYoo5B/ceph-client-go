package rados

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/JSYoo5B/ceph-msgr-go/ceph"
)

type snapshotCatalog struct {
	session
	data string
}

func (s *snapshotCatalog) MonCommand(_ context.Context, cmd ceph.Command) (ceph.Result, error) {
	if string(cmd.JSON) != `{"prefix":"osd pool ls","detail":"detail","format":"json"}` {
		panic("unexpected request")
	}
	return ceph.Result{Data: []byte(s.data)}, nil
}

func TestSnapshotCatalog(t *testing.T) {
	s := &snapshotCatalog{data: `[{"pool_id":1,"pool_snaps":[{"snapid":1,"name":"first"}]},{"pool_id":3,"pool_snaps":[{"snapid":9007199254740993,"name":"second"},{"snapid":2,"name":"first"}]}]`}
	io := &IOContext{client: s, pool: 3}
	const large = 9007199254740993
	if ids, err := io.ListSnaps(); err != nil || !slices.Equal(ids, []SnapID{2, large}) {
		t.Fatal(ids, err)
	}
	if id, err := io.LookupSnap("first"); err != nil || id != 2 {
		t.Fatal(id, err)
	}
	if name, err := io.GetSnapName(large); err != nil || name != "second" {
		t.Fatal(name, err)
	}
	s.data = `[{"pool_id":3,"pool_snaps":[]}]`
	if ids, err := io.ListSnaps(); err != nil || ids == nil || len(ids) != 0 {
		t.Fatal(ids, err)
	}
	if _, err := io.LookupSnap("first"); err != ErrNotFound {
		t.Fatal(err)
	}
	if _, err := io.GetSnapName(large); err != ErrNotFound {
		t.Fatal(err)
	}
	for _, s.data = range []string{"null", `[{"pool_id":3}]`, `[{"pool_id":3,"pool_snaps":[{"snapid":2,"name":"x"},{"snapid":2,"name":"y"}]}]`} {
		if _, err := io.ListSnaps(); code(t, err) != -5 {
			t.Fatal(err)
		}
	}
}

func TestSnapStamp(t *testing.T) {
	s := &snapshotCatalog{}
	io := &IOContext{client: s, pool: 1}
	for _, stamp := range []string{"2025-01-01T09:00:00.999999+0900", "2024-12-31T22:00:00-02:00", "2025-01-01T00:00:00Z", "bad"} {
		s.data = `[{"pool_id":1,"pool_snaps":[{"snapid":7,"name":"a","stamp":"` + stamp + `"}]}]`
		got, err := io.GetSnapStamp(7)
		if stamp == "bad" {
			if code(t, err) != -5 || got != time.Unix(0, 0) {
				t.Fatal(got, err)
			}
		} else if err != nil || got != time.Unix(1735689600, 0) {
			t.Fatal(got, err)
		}
	}
	if got, err := io.GetSnapStamp(9); err != ErrNotFound || got != time.Unix(0, 0) {
		t.Fatal(got, err)
	}
}
