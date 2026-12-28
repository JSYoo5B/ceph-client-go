package nfs_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/JSYoo5B/ceph-client-go/compat/common/admin/nfs"
	"github.com/JSYoo5B/ceph-client-go/compat/rados"
)

type manager struct {
	*rados.Conn
	req           map[string]any
	input         []byte
	reply, status string
	err           error
}

func (m *manager) MgrCommand(args [][]byte) ([]byte, string, error) {
	return m.MgrCommandWithInputBuffer(args, nil)
}
func (m *manager) MgrCommandWithInputBuffer(args [][]byte, input []byte) ([]byte, string, error) {
	m.input = input
	m.req = nil
	if len(args) != 1 {
		panic("expected one command")
	}
	if err := json.Unmarshal(args[0], &m.req); err != nil {
		panic(err)
	}
	return []byte(m.reply), m.status, m.err
}
func TestExports(t *testing.T) {
	m := &manager{reply: `{"bind":"/x","fs":"vol","mode":"RW"}`}
	a := nfs.NewFromConn(m)
	got, err := a.CreateCephFSExport(nfs.CephFSExportSpec{FileSystemName: "vol", ClusterID: "svc", PseudoPath: "/x", Squash: nfs.RootSquash, SecType: []nfs.SecType{nfs.SysSec}})
	if err != nil || got.Bind != "/x" || got.FileSystemName != "vol" || m.req["prefix"] != "nfs export create cephfs" || m.req["readonly"] != false || m.req["squash"] != "Root" || m.req["path"] != nil {
		t.Fatal(got, err, m.req)
	}
	const item = `{"export_id":55,"pseudo":"/x","fsal":{"fs_name":"vol"},"clients":[{"squash":"RootId"}],"sectype":["krb5p"]}`
	m.reply = "[" + item + "]"
	list, err := a.ListDetailedExports("svc")
	if err != nil || len(list) != 1 || list[0].FSAL.FileSystemName != "vol" || list[0].Clients[0].Squash != nfs.RootIDSquash || m.req["detailed"] != "true" {
		t.Fatal(list, err, m.req)
	}
	m.reply = item
	info, err := a.ExportInfo("svc", "/x")
	if err != nil || info.SecType[0] != nfs.Krb5pSec || info.ExportID != 55 || m.req["pseudo_path"] != "/x" {
		t.Fatal(info, err)
	}
	m.reply = `[{"pseudo":"/x","state":"updated"}]`
	if err := a.ApplyExportInfo("svc", info); err != nil {
		t.Fatal(err)
	}
	var sent nfs.ExportInfo
	if json.Unmarshal(m.input, &sent) != nil || sent.PseudoPath != "/x" || m.req["prefix"] != "nfs export apply" || m.req["cluster_id"] != "svc" {
		t.Fatal(m.req)
	}
	m.reply = "Successfully deleted export /x"
	if err := a.RemoveExport("svc", "/x"); err != nil || m.req["prefix"] != "nfs export rm" || m.input != nil {
		t.Fatal(m.req, err)
	}
}
func TestExportErrors(t *testing.T) {
	m := new(manager)
	a := nfs.NewFromConn(m)
	for _, reply := range []string{"", "{}", "null", "broken"} {
		m.reply = reply
		if _, err := a.ExportInfo("svc", "/x"); err == nil {
			t.Fatal(reply)
		}
	}
	m.reply = `[{"state":"added"},{"state":"failed","pseudo":"/bad"}]`
	if err := a.ApplyExportInfo("svc", nfs.ExportInfo{}); err == nil {
		t.Fatal("partial failure accepted")
	}
	m.status = "denied"
	m.err = rados.ErrPermissionDenied
	if err := a.RemoveExport("svc", "/x"); !errors.Is(err, m.err) {
		t.Fatal(err)
	}
}
