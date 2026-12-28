package admin_test

import (
	"errors"
	"testing"

	"github.com/JSYoo5B/ceph-client-go/compat/cephfs/admin"
	"github.com/JSYoo5B/ceph-client-go/compat/rados"
)

func TestQuotaAndPlacement(t *testing.T) {
	e := &endpoint{data: `{"bytes_quota":9007199254740993,"state":"complete","features":["snapshot-clone"],"created_at":"2026-12-01 11:12:13"}`}
	a := admin.NewFromConn(e)
	info, err := a.SubVolumeInfo("vol", "g", "s")
	if err != nil || info.BytesQuota != admin.ByteCount(9007199254740993) || info.State != admin.StateComplete || info.Features[0] != admin.SnapshotCloneFeature || info.CreatedAt.String() != "2026-12-01 11:12:13" {
		t.Fatal(info, err)
	}
	e.data = `{"bytes_quota":"infinite"}`
	if g, err := a.SubVolumeGroupInfo("vol", "g"); err != nil || g.BytesQuota != admin.Infinite {
		t.Fatal(g, err)
	}
	e.data = `{"bytes_quota":-1}`
	if _, err := a.SubVolumeInfo("vol", "", "s"); err == nil {
		t.Fatal("negative quota")
	}
	e.data = ""
	if _, err := a.PinSubVolumeInGroup("vol", "g", "s", "export", "1"); err != nil || e.req["group_name"] != "g" || e.req["pin_setting"] != "1" {
		t.Fatal(e.req, err)
	}
}
func TestCloneDestination(t *testing.T) {
	e := new(endpoint)
	a := admin.NewFromConn(e)
	if err := a.CloneSubVolumeSnapshot("vol", "source", "s", "snap", "copy", &admin.CloneOptions{TargetGroup: "dest"}); err != nil || e.req["group_name"] != "source" || e.req["target_group_name"] != "dest" {
		t.Fatal(e.req, err)
	}
	e.data = `{"status":{"state":"failed","source":{"snapshot":"snap"}},"failure":{"errno":"5","errstr":"failed"}}`
	if s, err := a.CloneStatus("vol", "dest", "copy"); err != nil || s.State != admin.CloneFailed || s.GetFailure().Errno != "5" || s.Source.Snapshot != "snap" {
		t.Fatal(s, err)
	}
	e.status = "snapshot is not protected"
	e.err = rados.ErrPermissionDenied
	var missing admin.NotProtectedError
	if err := a.CloneSubVolumeSnapshot("vol", "", "s", "snap", "copy", nil); !errors.As(err, &missing) || !errors.Is(err, e.err) {
		t.Fatal(err)
	}
}
func TestSnapshotProtection(t *testing.T) {
	e := &endpoint{status: "this call is deprecated and will be removed in a future release"}
	a := admin.NewFromConn(e)
	if err := a.ProtectSubVolumeSnapshot("v", "", "sub", "snap"); err != nil || e.req["snap_name"] != "snap" {
		t.Fatal(e.req, err)
	}
	e.err = rados.ErrPermissionDenied
	if err := a.UnprotectSubVolumeSnapshot("v", "", "sub", "snap"); !errors.Is(err, e.err) {
		t.Fatal(err)
	}
}
