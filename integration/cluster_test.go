package integration_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	fs "github.com/JSYoo5B/ceph-client-go/compat/cephfs/admin"
	"github.com/JSYoo5B/ceph-client-go/compat/common/admin/manager"
	"github.com/JSYoo5B/ceph-client-go/compat/common/admin/osd"
	"github.com/JSYoo5B/ceph-client-go/compat/common/commands/builder"
	"github.com/JSYoo5B/ceph-client-go/compat/rados"
	rbd "github.com/JSYoo5B/ceph-client-go/compat/rbd/admin"
	msgr "github.com/JSYoo5B/ceph-msgr-go/ceph"
	"github.com/JSYoo5B/ceph-testcontainers-go/ceph"
	"github.com/JSYoo5B/ceph-testcontainers-go/cephfs"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func connect(t *testing.T, ctx context.Context, cluster *ceph.Container) (*rados.Conn, string) {
	t.Helper()
	observer, err := ceph.Observe(cluster)
	check(t, err)
	q, err := observer.QuorumStatus(ctx)
	check(t, err)
	hosts, err := observer.MonitorBootstrapAddresses(ctx)
	check(t, err)
	config, err := cluster.ConnectionConfig(ctx)
	check(t, err)
	dir := t.TempDir()
	keyring := filepath.Join(dir, "client.keyring")
	check(t, os.WriteFile(keyring, config.Keyring, 0600))
	conf := fmt.Sprintf("[global]\nfsid = %s\nmon host = %s\n[client.admin]\nkeyring = %s\n", q.MonMap.FSID, hosts, keyring)
	path := filepath.Join(dir, "ceph.conf")
	check(t, os.WriteFile(path, []byte(conf), 0600))
	c, err := rados.NewConn()
	check(t, err)
	check(t, c.ReadConfigFile(path))
	check(t, c.Connect())
	stop := context.AfterFunc(ctx, c.Shutdown)
	t.Cleanup(func() { stop(); c.Shutdown() })
	id, err := c.GetFSID()
	check(t, err)
	if id != q.MonMap.FSID || c.GetInstanceID() == 0 {
		t.Fatal("client identity disagrees with native quorum")
	}
	return c, q.MonMap.Mons[0].Name
}

func TestTentacle(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	t.Cleanup(cancel)
	cluster, err := ceph.Run(ctx, "quay.io/ceph/ceph:v20.2.4",
		ceph.WithClusterConfig(ceph.ClusterConfig{}.WithMonitorCount(1).WithManagerCount(1).WithOSDCount(1)),
		cephfs.WithFilesystems(cephfs.Config{Name: "shared"}))
	if cluster != nil {
		t.Cleanup(func() {
			stop, end := context.WithTimeout(context.Background(), 60*time.Second)
			defer end()
			if err := cluster.Terminate(stop); err != nil {
				t.Error(err)
			}
		})
	}
	check(t, err)
	c, mon := connect(t, ctx, cluster)
	t.Run("Control", func(t *testing.T) {
		ping, err := c.PingMonitor(mon)
		check(t, err)
		if ping == "" {
			t.Fatal("empty ping")
		}
		version, _, err := c.MonCommandTarget(mon, [][]byte{[]byte(`{"prefix":"version","format":"json"}`)})
		check(t, err)
		if !json.Valid(version) {
			t.Fatal("invalid version reply")
		}
		_, err = c.GetClusterStats()
		check(t, err)
		mods, err := manager.NewFromConn(c).ListModules()
		check(t, err)
		if len(mods.AlwaysOnModules) == 0 {
			t.Fatal("empty module list")
		}
	})
	t.Run("Commands", func(t *testing.T) {
		catalog, err := builder.QueryMonDescriptions(c)
		check(t, err)
		matches := catalog.Find("status")
		if len(matches) == 0 {
			t.Fatal("missing status")
		}
		b := builder.NewBuilder(matches[0])
		b.Values["format"] = "json"
		req, err := b.MarshalJSON()
		check(t, err)
		body, _, err := c.MonCommand(req)
		check(t, err)
		var status ceph.Status
		check(t, json.Unmarshal(body, &status))
		id, err := c.GetFSID()
		check(t, err)
		if id != status.FSID {
			t.Fatal("status FSID mismatch")
		}
		mgr, err := builder.QueryMgrDescriptions(c)
		check(t, err)
		if len(mgr.Find("pg", "stat")) == 0 {
			t.Fatal("missing pg stat")
		}
	})
	t.Run("Pools", func(t *testing.T) {
		data, err := cluster.Ceph(ctx, "osd", "pool", "ls", "detail", "--format", "json")
		check(t, err)
		var pools []struct {
			ID   int64  `json:"pool_id"`
			Name string `json:"pool_name"`
		}
		check(t, json.Unmarshal(data, &pools))
		names, err := c.ListPools()
		check(t, err)
		if len(names) != len(pools) || len(names) == 0 {
			t.Fatal("pool count mismatch")
		}
		for _, p := range pools {
			id, err := c.GetPoolByName(p.Name)
			check(t, err)
			name, err := c.GetPoolByID(p.ID)
			check(t, err)
			if id != p.ID || name != p.Name || !slices.Contains(names, name) {
				t.Fatal("pool mapping mismatch", p)
			}
		}
		if _, err := c.GetPoolByName("missing"); err != rados.ErrNotFound {
			t.Fatal("missing pool", err)
		}
	})
	t.Run("PoolSnapshots", func(t *testing.T) {
		const pool = "snapshot-test"
		check(t, c.MakePool(pool))
		if err := c.MakePool(pool); err != rados.ErrObjectExists {
			t.Fatalf("duplicate create: %v", err)
		}
		io, err := c.OpenIOContext(pool)
		check(t, err)
		defer io.Destroy()
		name, err := io.GetPoolName()
		check(t, err)
		if name != pool {
			t.Fatal(name)
		}
		verify := func(want bool) {
			t.Helper()
			data, err := cluster.Ceph(ctx, "osd", "pool", "ls", "detail", "--format", "json")
			check(t, err)
			var pools []struct {
				ID    int64 `json:"pool_id"`
				Snaps []struct {
					Name string `json:"name"`
				} `json:"pool_snaps"`
			}
			check(t, json.Unmarshal(data, &pools))
			for _, p := range pools {
				if p.ID != io.GetPoolID() {
					continue
				}
				if want && len(p.Snaps) == 1 && p.Snaps[0].Name == "point" || !want && len(p.Snaps) == 0 {
					return
				}
				t.Fatalf("unexpected pool snapshots: %v", p.Snaps)
			}
			t.Fatal("missing pool")
		}
		// Probe the default CRUSH profile without changing the cluster.
		if _, err := io.Stat("missing"); errors.Is(err, msgr.ErrFeatures) {
			t.Logf("default OSD admission refused: %v", err)
		} else if err != rados.ErrNotFound {
			t.Fatalf("default pool stat: %v", err)
		}
		check(t, io.CreateSnap("point"))
		verify(true)
		id, err := io.LookupSnap("point")
		check(t, err)
		stamp, err := io.GetSnapStamp(id)
		check(t, err)
		if stamp.Unix() <= 0 || stamp.Nanosecond() != 0 {
			t.Fatal(stamp)
		}
		snap, err := io.GetSnapName(id)
		check(t, err)
		ids, err := io.ListSnaps()
		check(t, err)
		if snap != "point" || !slices.Equal(ids, []rados.SnapID{id}) {
			t.Fatal(snap, ids)
		}
		check(t, io.RemoveSnap("point"))
		verify(false)
		if _, err := io.LookupSnap("point"); err != rados.ErrNotFound {
			t.Fatal(err)
		}
	})
	t.Run("Blocklist", func(t *testing.T) {
		a := osd.NewFromConn(c)
		e := osd.AddressEntry{Addr: "192.0.2.111", Expire: 60}
		before, err := a.OSDBlocklist()
		check(t, err)
		check(t, a.OSDBlocklistAdd(e))
		during, err := a.OSDBlocklist()
		check(t, err)
		check(t, a.OSDBlocklistRemove(e))
		after, err := a.OSDBlocklist()
		check(t, err)
		if len(*during) != len(*before)+1 || len(*after) != len(*before) {
			t.Fatal("blocklist did not round trip")
		}
	})
	t.Run("RBD", func(t *testing.T) {
		a := rbd.NewFromConn(c)
		_, err := a.Task().List()
		check(t, err)
		_, err = a.MirrorSnashotSchedule().List(rbd.NewRawLevelSpec(""))
		check(t, err)
	})
	t.Run("CephFS", func(t *testing.T) {
		a := fs.NewFromConn(c)
		systems, err := a.ListFileSystems()
		check(t, err)
		if len(systems) != 1 || systems[0].Name != "shared" {
			t.Fatal(systems)
		}
		volumes, err := a.ListVolumes()
		check(t, err)
		if !slices.Contains(volumes, "shared") {
			t.Fatal(volumes)
		}
		check(t, a.CreateSubVolumeGroup("shared", "group", nil))
		check(t, a.CreateSubVolume("shared", "group", "sub", &fs.SubVolumeOptions{Size: 1 << 25}))
		info, err := a.SubVolumeInfo("shared", "group", "sub")
		check(t, err)
		if info.BytesQuota != fs.ByteCount(1<<25) {
			t.Fatal("quota mismatch")
		}
		check(t, a.SetMetadata("shared", "group", "sub", "test", "one"))
		value, err := a.GetMetadata("shared", "group", "sub", "test")
		check(t, err)
		if value != "one" {
			t.Fatal("metadata mismatch")
		}
		check(t, a.CreateSubVolumeSnapshot("shared", "group", "sub", "snapshot"))
		snaps, err := a.ListSubVolumeSnapshots("shared", "group", "sub")
		check(t, err)
		if !slices.Contains(snaps, "snapshot") {
			t.Fatal(snaps)
		}
		check(t, a.RemoveSubVolumeSnapshot("shared", "group", "sub", "snapshot"))
		check(t, a.RemoveSubVolume("shared", "group", "sub"))
		check(t, a.RemoveSubVolumeGroup("shared", "group"))
	})
}
