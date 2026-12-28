package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/JSYoo5B/ceph-client-go/compat/rados"
	"github.com/JSYoo5B/ceph-client-go/integration/internal/fixture"
	"github.com/JSYoo5B/ceph-client-go/internal/config"
	"github.com/JSYoo5B/ceph-client-go/objecter"
	"github.com/JSYoo5B/ceph-crush-go/placement"
	msgr "github.com/JSYoo5B/ceph-msgr-go/ceph"
	"github.com/JSYoo5B/ceph-msgr-go/client/control"
	"github.com/JSYoo5B/ceph-msgr-go/client/osd"
	"github.com/JSYoo5B/ceph-testcontainers-go/ceph"
)

func TestObjecter(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	cluster := fixture.Legacy(t, ctx, ceph.AuthConfig{})
	observer, err := ceph.Observe(cluster)
	check(t, err)
	hosts, err := observer.MonitorBootstrapAddresses(ctx)
	check(t, err)
	cfg, err := cluster.ConnectionConfig(ctx)
	check(t, err)
	path := filepath.Join(t.TempDir(), "client.keyring")
	check(t, os.WriteFile(path, cfg.Keyring, 0600))
	options, err := config.Read(path, "client.admin", true)
	check(t, err)
	key, err := msgr.ParseKey(options["key"])
	check(t, err)
	client, err := control.Dial(ctx, control.Options{Identity: "client.admin", Key: key, Monitors: config.Monitors(hosts), EnableOSD: true, EnableOSDCachePools: true, OSDProfile: control.OSDProfileReplicatedPGReplyV8})
	check(t, err)
	defer client.Close()
	const pool = "objecter-test"
	controlNode, err := cluster.ControlContainer(ctx)
	check(t, err)
	_, err = cluster.Ceph(ctx, "osd", "pool", "create", pool, "8")
	check(t, err)
	_, err = cluster.Ceph(ctx, "osd", "pool", "set", pool, "size", "3")
	check(t, err)
	conn, err := rados.NewConn()
	check(t, err)
	check(t, conn.SetConfigOption("mon_host", hosts))
	check(t, conn.SetConfigOption("keyring", path))
	check(t, conn.Connect())
	check(t, conn.WaitForLatestOSDMap())
	defer conn.Shutdown()
	ioctx, err := conn.OpenIOContext(pool)
	check(t, err)
	defer ioctx.Destroy()
	maps := objecter.New(client)
	canceled, stop := context.WithCancel(ctx)
	stop()
	if _, err := maps.Latest(canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled map: %v", err)
	}
	for _, probe := range []struct{ ns, name string }{{"", "sample"}, {"blue", "sample"}, {"blue", "a-longer-object-name"}, {"", "record"}} {
		ns, name := probe.ns, probe.name
		matched := false
		for range 4 {
			snapshot, err := maps.Latest(ctx)
			check(t, err)
			p, ok := snapshot.PoolByName(pool)
			if !ok {
				t.Fatal("pool missing")
			}
			loc := placement.Locator{Pool: p.ID, Namespace: ns}
			m, err := objecter.Place(snapshot, loc, name)
			check(t, err)
			args := []string{"osd", "map", pool, name}
			if ns != "" {
				args = append(args, ns)
			}
			data, err := cluster.Ceph(ctx, append(args, "--format", "json")...)
			check(t, err)
			var ref struct {
				Raw     string          `json:"raw_pgid"`
				Epoch   uint32          `json:"epoch"`
				PG      string          `json:"pgid"`
				Acting  []placement.OSD `json:"acting"`
				Primary placement.OSD   `json:"acting_primary"`
			}
			check(t, json.Unmarshal(data, &ref))
			if m.Epoch != ref.Epoch {
				continue
			}
			if ref.Raw != fmt.Sprintf("%d.%x", p.ID, objecter.Object(loc, name).Hash) || ref.PG != fmt.Sprintf("%d.%x", p.ID, m.PG.Seed) || ref.Primary != m.ActingPrimary || !slices.Equal(ref.Acting, m.Acting) || len(m.Acting) == 0 {
				t.Fatalf("placement mismatch: %+v vs %+v", m, ref)
			}
			t.Logf("epoch=%d namespace=%q PG=%s acting=%v primary=%d", m.Epoch, ns, ref.PG, m.Acting, m.ActingPrimary)
			t.Logf("name=%q raw=%s", name, ref.Raw)
			payload := []byte("data-" + ns)
			_, err = maps.Do(ctx, loc, name, osd.Operation{Code: osd.WriteFull, Data: payload, Length: uint64(len(payload))})
			check(t, err)
			read, err := maps.Do(ctx, loc, name, osd.Operation{Code: osd.Read, Length: 64})
			check(t, err)
			if !bytes.Equal(read.Data, payload) {
				t.Fatal("read mismatch")
			}
			_, err = maps.Do(ctx, loc, name, osd.Operation{Code: osd.Delete})
			check(t, err)
			_, err = maps.Do(ctx, loc, name, osd.Operation{Code: osd.Stat})
			var missing *osd.Error
			if !errors.As(err, &missing) || missing.Code != -2 {
				t.Fatalf("stat after delete: %v", err)
			}
			matched = true
			break
		}
		if !matched {
			t.Fatal("no stable map epoch")
		}
	}

	ioctx.SetNamespace("blue")
	check(t, ioctx.WriteFull("record", []byte("abcdefgh")))
	check(t, ioctx.Write("record", []byte("XY"), 2))
	stat, err := ioctx.Stat("record")
	check(t, err)
	if stat.Size != 8 || stat.ModTime.Unix() <= 0 {
		t.Fatal(stat)
	}
	buf := make([]byte, 16)
	n, err := ioctx.Read("record", buf, 1)
	check(t, err)
	if string(buf[:n]) != "bXYefgh" {
		t.Fatal(buf, n)
	}
	n, err = ioctx.Read("record", buf, 8)
	check(t, err)
	if n != 0 {
		t.Fatal(n)
	}
	code, _, err := controlNode.Exec(ctx, []string{"sh", "-ec", `rados -p objecter-test -N blue get record /tmp/record && test "$(cat /tmp/record)" = abXYefgh`})
	check(t, err)
	if code != 0 {
		t.Fatalf("native rados get exit %d", code)
	}
	ioctx.SetNamespace("")
	if _, err := ioctx.Stat("record"); err != rados.ErrNotFound {
		t.Fatalf("namespace isolation: %v", err)
	}
	ioctx.SetNamespace("blue")
	check(t, ioctx.Delete("record"))
	if _, err := ioctx.Stat("record"); err != rados.ErrNotFound {
		t.Fatalf("after delete: %v", err)
	}

	ioctx.SetLocator("group")
	check(t, ioctx.WriteFull("keyed", []byte("value")))
	n, err = ioctx.Read("keyed", buf, 0)
	check(t, err)
	if string(buf[:n]) != "value" {
		t.Fatal("locator read mismatch")
	}
	check(t, ioctx.Delete("keyed"))
}
