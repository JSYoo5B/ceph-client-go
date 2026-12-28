package admin_test

import (
	"errors"
	"math"
	"testing"

	"github.com/JSYoo5B/ceph-client-go/compat/cephfs/admin"
)

func TestMirrorReports(t *testing.T) {
	e := &endpoint{data: "{}"}
	m := admin.NewFromConn(e).SnapshotMirror()
	if err := m.Add("fs", "/volumes"); err != nil || e.req["path"] != "/volumes" || e.req["fs_name"] != "fs" {
		t.Fatal(e.req, err)
	}
	e.data = `{"id":{"site_name":"site"}}`
	if peers, err := m.PeerList("fs"); err != nil || peers["id"].SiteName != "site" {
		t.Fatal(peers, err)
	}
	if err := m.Disable("fs"); !errors.Is(err, admin.ErrBodyNotEmpty) {
		t.Fatal(err)
	}
	e.data = `[{"daemon_id":8,"filesystems":[{"filesystem_id":5,"peers":[{"uuid":"id","stats":{"failure_count":9}}]}]}]`
	rows, err := m.DaemonStatus("fs")
	if err != nil || rows[0].FileSystems[0].Peers[0].Stats.FailureCount != 9 {
		t.Fatal(rows, err)
	}
	e.data = `{"token":"sample"}`
	token, err := m.CreatePeerBootstrapToken("fs", "client.test", "")
	if err != nil || token != "sample" || e.req["site_name"] != nil {
		t.Fatal("bootstrap creation")
	}
	e.data = ""
	if err := m.ImportPeerBoostrapToken("fs", token); err != nil || e.req["token"] != token {
		t.Fatal("bootstrap import")
	}
}
func TestQuiesce(t *testing.T) {
	e := &endpoint{data: `{"epoch":1,"sets":{"test":{"members":{"sv":{"state":{"name":"QUIESCED"}}}}}}`}
	a := admin.NewFromConn(e)
	r, err := a.FSQuiesce("v", "g", []string{"sv"}, "test", &admin.FSQuiesceOptions{Await: true, Timeout: 10.125, IfVersion: 4})
	if err != nil || r.Sets["test"].Members["sv"].State.Name != "QUIESCED" || e.req["timeout"] != 10.12 || e.req["await"] != true || e.req["release"] != nil {
		t.Fatal(r, err, e.req)
	}
	e.req = nil
	if _, err := a.FSQuiesce("v", "", nil, "", &admin.FSQuiesceOptions{Timeout: math.NaN()}); err == nil || e.req != nil {
		t.Fatal("invalid timeout sent")
	}
}
