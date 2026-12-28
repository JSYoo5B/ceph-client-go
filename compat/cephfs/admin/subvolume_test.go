package admin_test

import (
	"errors"
	"testing"

	"github.com/JSYoo5B/ceph-client-go/compat/cephfs/admin"
)

func TestSubVolume(t *testing.T) {
	e := new(endpoint)
	a := admin.NewFromConn(e)
	if err := a.CreateSubVolumeGroup("v", "g", &admin.SubVolumeGroupOptions{Mode: 0750, PoolLayout: "layout"}); err != nil || e.req["mode"] != "750" || e.req["pool_layout"] != "layout" {
		t.Fatal(e.req, err)
	}
	if err := a.CreateSubVolume("v", admin.NoGroup, "sv", nil); err != nil || e.req["group_name"] != nil || e.req["namespace_isolated"] != false {
		t.Fatal(e.req, err)
	}
	if err := a.RemoveSubVolumeWithFlags("v", "g", "sv", admin.SubVolRmFlags{Force: true, RetainSnapshots: true}); err != nil || e.req["force"] != true || e.req["retain_snapshots"] != true {
		t.Fatal(e.req, err)
	}
	e.data = "/volumes/g/sv\n\n"
	if name, err := a.SubVolumePath("v", "g", "sv"); name != "/volumes/g/sv" || err != nil || e.req["format"] != nil {
		t.Fatal(name, e.req, err)
	}
	e.data = `[{"bytes_used":42,"bytes_quota":9007199254740993}]`
	if r, err := a.ResizeSubVolume("v", "g", "sv", admin.ByteCount(9007199254740993), true); err != nil || r.BytesQuota != 9007199254740993 || e.req["new_size"] != "9007199254740993" || e.req["no_shrink"] != true {
		t.Fatal(r, e.req, err)
	}
	e.data = "[]"
	if _, err := a.ResizeSubVolume("v", "g", "sv", admin.Infinite, false); err == nil || e.req["new_size"] != "infinite" {
		t.Fatal(e.req, err)
	}
}

func TestMetadata(t *testing.T) {
	e := new(endpoint)
	a := admin.NewFromConn(e)
	if err := a.SetMetadata("v", "g", "s", "k", ""); err != nil || e.req["value"] != "" || e.req["snap_name"] != nil {
		t.Fatal(e.req, err)
	}
	e.data = "value\n"
	if v, err := a.GetSnapshotMetadata("v", "", "s", "snap", "k"); err != nil || v != "value" || e.req["snap_name"] != "snap" || e.req["prefix"] != "fs subvolume snapshot metadata get" {
		t.Fatal(e.req, err)
	}
	e.data = `{"k":"value"}`
	if m, err := a.ListMetadata("v", "", "s"); err != nil || m["k"] != "value" || e.req["key_name"] != nil {
		t.Fatal(e.req, err)
	}
	if err := a.ForceRemoveSnapshotMetadata("v", "g", "s", "snap", "k"); !errors.Is(err, admin.ErrBodyNotEmpty) || e.req["force"] != true {
		t.Fatal(e.req, err)
	}
}
