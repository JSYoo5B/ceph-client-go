package admin_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/JSYoo5B/ceph-client-go/compat/cephfs/admin"
	"github.com/JSYoo5B/ceph-client-go/compat/rados"
)

type endpoint struct {
	route        string
	req          map[string]any
	data, status string
	err          error
}

func (e *endpoint) submit(route string, b []byte) ([]byte, string, error) {
	e.req = nil
	if err := json.Unmarshal(b, &e.req); err != nil {
		panic(err)
	}
	e.route = route
	return []byte(e.data), e.status, e.err
}
func (e *endpoint) MonCommand(b []byte) ([]byte, string, error)      { return e.submit("mon", b) }
func (e *endpoint) MgrCommand(args [][]byte) ([]byte, string, error) { return e.submit("mgr", args[0]) }

func TestVolumeCommands(t *testing.T) {
	e := &endpoint{data: `[{"name":"data"}]`}
	a := admin.NewFromConn(e)
	if names, err := a.ListVolumes(); err != nil || len(names) != 1 || names[0] != "data" || e.route != "mgr" || e.req["prefix"] != "fs volume ls" {
		t.Fatal(names, err, e.req)
	}
	e.data = `[{"name":"data","metadata_pool_id":11,"data_pool_ids":[12]}]`
	if fs, err := a.ListFileSystems(); err != nil || fs[0].MetadataPoolID != 11 || fs[0].DataPoolIDs[0] != 12 || e.route != "mon" {
		t.Fatal(fs, err)
	}
	e.data = `{"filesystems":[{"id":4294967297,"mdsmap":{"fs_name":"data"}}]}`
	e.status = "dumped fsmap epoch 12"
	if ids, err := a.EnumerateVolumes(); err != nil || ids[0] != (admin.VolumeIdent{Name: "data", ID: 4294967297}) {
		t.Fatal(ids, err)
	}
	e.status = ""
	e.data = `{"pending_subvolume_deletions":3,"pools":{"data":[{"name":"p"}]}}`
	if info, err := a.FetchVolumeInfo("data"); err != nil || info.PendingSubvolDels != 3 || info.Pools.DataPool[0].Name != "p" || e.req["vol_name"] != "data" {
		t.Fatal(info, err)
	}
	for _, version := range []string{`"v1"`, `[{"version":"v1"},{"version":"v2"}]`} {
		e.data = `{"mds_version":` + version + `,"pools":[{"avail":5000000000}]}`
		if s, err := a.VolumeStatus("data"); err != nil || s.MDSVersion != "v1" || s.Pools[0].Available != 5000000000 {
			t.Fatal(s, err)
		}
	}
}

func TestVolumeFailures(t *testing.T) {
	e := &endpoint{data: "ceph legacy status"}
	a := admin.NewFromConn(e)
	var unsupported admin.NotImplementedError
	if _, err := a.VolumeStatus("fs"); !errors.As(err, &unsupported) || string(unsupported.Body()) != e.data {
		t.Fatal(err)
	}
	e.status = "unexpected"
	if _, err := a.ListFileSystems(); !errors.Is(err, admin.ErrStatusNotEmpty) {
		t.Fatal(err)
	}
	e.err = rados.ErrPermissionDenied
	if _, err := a.VolumeStatus("fs"); !errors.Is(err, e.err) {
		t.Fatal(err)
	}
	if _, err := admin.NewFromConn(nil).ListVolumes(); !errors.Is(err, rados.ErrNotConnected) {
		t.Fatal(err)
	}
}
