package compare_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"

	compat "github.com/JSYoo5B/ceph-client-go/compat/rados"
	"github.com/JSYoo5B/ceph-client-go/integration/internal/fixture"
	"github.com/JSYoo5B/ceph-testcontainers-go/ceph"
	native "github.com/ceph/go-ceph/rados"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type connection interface {
	SetConfigOption(string, string) error
	Connect() error
	Shutdown()
	GetFSID() (string, error)
	WaitForLatestOSDMap() error
}

type objects interface {
	SetNamespace(string)
	SetLocator(string)
	WriteFull(string, []byte) error
	Write(string, []byte, uint64) error
	Append(string, []byte) error
	Truncate(string, uint64) error
	Read(string, []byte, uint64) (int, error)
	Delete(string) error
	SetOmap(string, map[string][]byte) error
	GetOmapValues(string, string, string, int64) (map[string][]byte, error)
	GetAllOmapValues(string, string, string, int64) (map[string][]byte, error)
	RmOmapKeys(string, []string) error
	CleanOmap(string) error
	SetXattr(string, string, []byte) error
	GetXattr(string, string, []byte) (int, error)
	RmXattr(string, string) error
	ListXattrs(string) (map[string][]byte, error)
}

func expectCode(t *testing.T, err error, want int) {
	t.Helper()
	var coded interface{ ErrorCode() int }
	if !errors.As(err, &coded) || coded.ErrorCode() != want {
		t.Fatalf("want code %d, got %v", want, err)
	}
}

func expectRead(t *testing.T, o objects, offset uint64, want []byte) {
	t.Helper()
	buf := bytes.Repeat([]byte{0xaa}, len(want)+3)
	n, err := o.Read("object", buf, offset)
	check(t, err)
	if n != len(want) || !bytes.Equal(buf[:n], want) || !bytes.Equal(buf[n:], []byte{0xaa, 0xaa, 0xaa}) {
		t.Fatalf("read offset %d: %d %x, want %x", offset, n, buf, want)
	}
}

func TestRADOS(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	t.Cleanup(cancel)
	// Squid librados before 19.2.6 cannot parse Tentacle's default key type.
	cluster := fixture.Legacy(t, ctx, ceph.AuthConfig{KeyType: ceph.CipherAES})
	observer, err := ceph.Observe(cluster)
	check(t, err)
	hosts, err := observer.MonitorBootstrapAddresses(ctx)
	check(t, err)
	cfg, err := cluster.ConnectionConfig(ctx)
	check(t, err)
	path := filepath.Join(t.TempDir(), "client.admin.keyring")
	check(t, os.WriteFile(path, cfg.Keyring, 0600))

	pure, err := compat.NewConn()
	check(t, err)
	ref, err := native.NewConn()
	check(t, err)
	connect(t, hosts, path, pure, ref)
	a, err := pure.GetFSID()
	check(t, err)
	b, err := ref.GetFSID()
	check(t, err)
	if a == "" || a != b {
		t.Fatal("cluster identity mismatch")
	}
	const pool = "compare"
	check(t, pure.MakePool(pool))
	check(t, pure.WaitForLatestOSDMap())
	check(t, ref.WaitForLatestOSDMap())
	goIO, err := pure.OpenIOContext(pool)
	check(t, err)
	t.Cleanup(goIO.Destroy)
	nativeIO, err := ref.OpenIOContext(pool)
	check(t, err)
	t.Cleanup(nativeIO.Destroy)
	if goIO.GetPoolID() != nativeIO.GetPoolID() {
		t.Fatal("pool ID mismatch")
	}
	expectCode(t, pure.MakePool(pool), -17)
	expectCode(t, ref.MakePool(pool), -17)
	for _, tc := range []struct {
		name           string
		writer, reader objects
	}{{"GoToNative", goIO, nativeIO}, {"NativeToGo", nativeIO, goIO}} {
		t.Run(tc.name, func(t *testing.T) {
			w, r := tc.writer, tc.reader
			for _, o := range []objects{w, r} {
				o.SetNamespace(tc.name)
				o.SetLocator("group")
			}
			check(t, goIO.Create("object", compat.CreateExclusive))
			expectCode(t, nativeIO.Create("object", native.CreateExclusive), -17)
			expectCode(t, goIO.Create("object", compat.CreateExclusive), -17)
			check(t, w.WriteFull("object", []byte{1, 0, 3, 4}))
			check(t, r.Write("object", []byte{9}, 2))
			check(t, w.Append("object", []byte{5, 6}))
			check(t, goIO.Create("object", compat.CreateIdempotent))
			check(t, nativeIO.Create("object", native.CreateIdempotent))
			expectRead(t, r, 0, []byte{1, 0, 9, 4, 5, 6})
			expectRead(t, w, 3, []byte{4, 5, 6})
			expectRead(t, r, 6, nil)
			check(t, r.Truncate("object", 3))
			check(t, w.Truncate("object", 5))
			expectRead(t, r, 0, []byte{1, 0, 9, 0, 0})
			gs, err := goIO.Stat("object")
			check(t, err)
			ns, err := nativeIO.Stat("object")
			check(t, err)
			if gs.Size != 5 || gs.Size != ns.Size || !gs.ModTime.Equal(ns.ModTime) {
				t.Fatalf("stat mismatch: %+v %+v", gs, ns)
			}
			value := []byte{0, 255, 1}
			check(t, w.SetXattr("object", "binary", value))
			check(t, r.SetXattr("object", "empty", nil))
			for _, o := range []objects{w, r} {
				small := []byte{42}
				n, err := o.GetXattr("object", "binary", small)
				expectCode(t, err, -34)
				if n != 0 || small[0] != 42 {
					t.Fatal("short buffer changed")
				}
				buf := make([]byte, 8)
				n, err = o.GetXattr("object", "binary", buf)
				check(t, err)
				if n != len(value) || !bytes.Equal(buf[:n], value) {
					t.Fatal("attribute bytes")
				}
				attrs, err := o.ListXattrs("object")
				check(t, err)
				empty, ok := attrs["empty"]
				if len(attrs) != 2 || !ok || len(empty) != 0 || !bytes.Equal(attrs["binary"], value) {
					t.Fatalf("attributes: %v", attrs)
				}
			}
			check(t, r.RmXattr("object", "binary"))
			_, err = w.GetXattr("object", "binary", make([]byte, 8))
			expectCode(t, err, -61)
			check(t, goIO.SetAllocationHint("object", 1<<20, 4096, compat.AllocHintSequentialWrite))
			pairs := map[string][]byte{"p/a": {1}, "p/b": {0, 255}, "p/c": {}, "q/a": {3}}
			check(t, w.SetOmap("object", pairs))
			page, err := r.GetOmapValues("object", "p/a", "p/", 1)
			check(t, err)
			if len(page) != 1 || !bytes.Equal(page["p/b"], pairs["p/b"]) {
				t.Fatal(page)
			}
			all, err := r.GetAllOmapValues("object", "", "", 1)
			check(t, err)
			if !maps.EqualFunc(all, pairs, bytes.Equal) {
				t.Fatal(all)
			}
			check(t, r.RmOmapKeys("object", []string{"p/b", "p/a", "p/b"}))
			left, err := w.GetAllOmapValues("object", "", "p/", 2)
			check(t, err)
			if _, ok := left["p/c"]; !ok || len(left) != 1 {
				t.Fatal(left)
			}
			check(t, w.CleanOmap("object"))
			left, err = r.GetOmapValues("object", "", "", 2)
			check(t, err)
			if len(left) != 0 {
				t.Fatal(left)
			}
			check(t, r.Delete("object"))
			expectCode(t, w.Delete("object"), -2)
			_, err = goIO.Stat("object")
			expectCode(t, err, -2)
			_, err = nativeIO.Stat("object")
			expectCode(t, err, -2)
		})
	}

	t.Run("Snapshot", func(t *testing.T) {
		goIO.SetLocator("")
		nativeIO.SetLocator("")
		goIO.SetNamespace("snap")
		nativeIO.SetNamespace("snap")
		check(t, goIO.WriteFull("object", []byte("before")))
		expectRead(t, nativeIO, 0, []byte("before"))
		version, err := goIO.GetLastVersion()
		check(t, err)
		refVersion, err := nativeIO.GetLastVersion()
		check(t, err)
		if version == 0 || version != refVersion {
			t.Fatalf("versions %d %d", version, refVersion)
		}
		check(t, goIO.CreateSnap("point"))
		check(t, ref.WaitForLatestOSDMap())
		id, err := goIO.LookupSnap("point")
		check(t, err)
		nativeID, err := nativeIO.LookupSnap("point")
		check(t, err)
		if uint64(id) != uint64(nativeID) {
			t.Fatal("snapshot ID mismatch")
		}
		check(t, nativeIO.WriteFull("object", []byte("after")))
		check(t, goIO.SetReadSnap(id))
		expectRead(t, goIO, 0, []byte("before"))
		expectCode(t, goIO.WriteFull("object", []byte("ignored")), -30)
		check(t, goIO.SetReadSnap(compat.SnapHead))
		expectRead(t, goIO, 0, []byte("after"))
		check(t, goIO.RollbackSnap("object", "point"))
		expectRead(t, nativeIO, 0, []byte("before"))
		check(t, nativeIO.RemoveSnap("point"))
		check(t, goIO.Delete("object"))

	})
	t.Run("Commands", func(t *testing.T) {
		var version string
		pg := fmt.Sprintf("%d.0", goIO.GetPoolID())
		query := [][]byte{[]byte(fmt.Sprintf(`{"prefix":"query","pgid":"%s","format":"json"}`, pg))}
		versionCmd := [][]byte{[]byte(`{"prefix":"version","format":"json"}`)}
		for _, target := range []interface {
			OsdCommand(int, [][]byte) ([]byte, string, error)
			PGCommand([]byte, [][]byte) ([]byte, string, error)
		}{pure, ref} {
			data, _, err := target.OsdCommand(0, versionCmd)
			check(t, err)
			var v struct{ Version string }
			check(t, json.Unmarshal(data, &v))
			if v.Version == "" {
				t.Fatal("missing daemon version")
			}
			if version != "" && version != v.Version {
				t.Fatalf("different daemon versions %q, %q", version, v.Version)
			}
			version = v.Version
			data, _, err = target.PGCommand([]byte(pg), query)
			check(t, err)
			var result struct {
				Info struct {
					PG string `json:"pgid"`
				}
			}
			check(t, json.Unmarshal(data, &result))
			if result.Info.PG != pg {
				t.Fatalf("query returned %q, want %q", result.Info.PG, pg)
			}
		}

	})
	t.Run("ReadOnly", func(t *testing.T) {
		reader, err := cluster.CreateClient(ctx, "reader", ceph.ClientCaps{Mon: "allow r", OSD: "allow r pool=compare"})
		check(t, err)
		cfg, err := reader.ConnectionConfig()
		check(t, err)
		keyring := filepath.Join(t.TempDir(), "reader.keyring")
		check(t, os.WriteFile(keyring, cfg.Keyring, 0600))
		goConn, err := compat.NewConnWithUser("reader")
		check(t, err)
		nativeConn, err := native.NewConnWithUser("reader")
		check(t, err)
		connect(t, hosts, keyring, goConn, nativeConn)
		goReader, err := goConn.OpenIOContext(pool)
		check(t, err)
		t.Cleanup(goReader.Destroy)
		nativeReader, err := nativeConn.OpenIOContext(pool)
		check(t, err)
		t.Cleanup(nativeReader.Destroy)
		goIO.SetNamespace("")
		goIO.SetLocator("")
		nativeIO.SetNamespace("")
		nativeIO.SetLocator("")
		original := []byte("original")
		check(t, nativeIO.WriteFull("object", original))
		for _, r := range []objects{nativeReader, goReader} {
			expectRead(t, r, 0, original)
			expectCode(t, r.WriteFull("object", []byte("denied")), -1)
			expectCode(t, r.Delete("object"), -1)
			expectRead(t, goIO, 0, original)
			expectRead(t, nativeIO, 0, original)
		}
		check(t, goIO.Delete("object"))
	})
	t.Run("PoolStats", func(t *testing.T) {
		before, err := nativeIO.GetPoolStats()
		check(t, err)
		data := bytes.Repeat([]byte("stats"), 1025)
		check(t, nativeIO.WriteFull("statistics", data))
		defer func() { check(t, nativeIO.Delete("statistics")) }()
		_, err = nativeIO.Read("statistics", make([]byte, len(data)), 0)
		check(t, err)
		deadline := time.Now().Add(60 * time.Second)
		for {
			want, err := nativeIO.GetPoolStats()
			check(t, err)
			got, err := goIO.GetPoolStats()
			check(t, err)
			if got.Num_objects > 0 && got.Num_bytes > 0 && got.Num_wr > before.Num_wr &&
				got.Num_rd > before.Num_rd && got == compat.PoolStat(want) {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("pool stats: got %+v, native %+v", got, want)
			}
			time.Sleep(time.Second)
		}
	})
	t.Run("PoolAlignment", func(t *testing.T) {
		compareAlignment(t, goIO, nativeIO, false)
		_, err := cluster.Ceph(ctx, "osd", "erasure-code-profile", "set", "compare-ec", "k=2", "m=1", "crush-failure-domain=osd")
		check(t, err)
		_, err = cluster.Ceph(ctx, "osd", "pool", "create", "compare-ec", "8", "8", "erasure", "compare-ec")
		check(t, err)
		check(t, ref.WaitForLatestOSDMap())
		ec, err := pure.OpenIOContext("compare-ec")
		check(t, err)
		defer ec.Destroy()
		n, err := ref.OpenIOContext("compare-ec")
		check(t, err)
		defer n.Destroy()
		compareAlignment(t, ec, n, true)
		_, err = cluster.Ceph(ctx, "osd", "pool", "set", "compare-ec", "allow_ec_overwrites", "true")
		check(t, err)
		check(t, ref.WaitForLatestOSDMap())
		compareAlignment(t, ec, n, false)
	})
}

type layout interface {
	Alignment() (uint64, error)
	RequiresAlignment() (bool, error)
}

func compareAlignment(t *testing.T, a, b layout, want bool) {
	t.Helper()
	x, err := a.Alignment()
	check(t, err)
	y, err := b.Alignment()
	check(t, err)
	p, err := a.RequiresAlignment()
	check(t, err)
	q, err := b.RequiresAlignment()
	check(t, err)
	if x != y || p != q || p != want || want && x == 0 {
		t.Fatalf("alignment: Go (%d, %t), native (%d, %t), want required=%t", x, p, y, q, want)
	}
}

func connect(t *testing.T, hosts, path string, clients ...connection) {
	t.Helper()
	for _, c := range clients {
		check(t, c.SetConfigOption("mon_host", hosts))
		check(t, c.SetConfigOption("keyring", path))
		check(t, c.Connect())
		t.Cleanup(c.Shutdown)
	}
}
