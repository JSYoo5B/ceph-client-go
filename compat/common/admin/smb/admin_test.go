package smb_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/JSYoo5B/ceph-client-go/compat/common/admin/smb"
	"github.com/JSYoo5B/ceph-client-go/compat/rados"
)

type manager struct {
	*rados.Conn
	request map[string]any
	input   []byte
	body    string
}

func (m *manager) MgrCommand(cmd [][]byte) ([]byte, string, error) {
	return m.MgrCommandWithInputBuffer(cmd, nil)
}
func (m *manager) MgrCommandWithInputBuffer(cmd [][]byte, data []byte) ([]byte, string, error) {
	m.request = nil
	if len(cmd) != 1 || json.Unmarshal(cmd[0], &m.request) != nil {
		panic("malformed command")
	}
	m.input = data
	return []byte(m.body), "", nil
}

func TestApplyPartial(t *testing.T) {
	m := new(manager)
	a := smb.NewFromConn(m)
	if _, err := a.Apply([]smb.Resource{smb.NewShare("c", "s")}, nil); err == nil || m.request != nil {
		t.Fatal("invalid batch sent")
	}
	const resource = `{"resource_type":"ceph.smb.share","cluster_id":"c","share_id":"s","intent":"removed"}`
	m.body = `{"success":false,"results":[{"success":true,"resource":{"resource_type":"ceph.smb.cluster","cluster_id":"other"}},{"success":false,"resource":` + resource + `,"msg":"busy","state":"blocked"}]}`
	group, err := a.Apply([]smb.Resource{smb.NewClusterToRemove("other"), smb.NewShareToRemove("c", "s")}, &smb.ApplyOptions{PasswordFilterOut: smb.PasswordFilterHidden})
	if err != nil || group.Ok() || len(group.ErrorResults()) != 1 || !strings.Contains(group.Error(), "ceph.smb.share.c.s: busy") {
		t.Fatal(err, group)
	}
	if m.request["password_filter_out"] != "hidden" || !json.Valid(m.input) {
		t.Fatal("wrong request")
	}
	if err := a.RemoveShare("c", "s"); !errors.As(err, &group) {
		t.Fatal(err)
	}
}
func TestGenericShow(t *testing.T) {
	m := &manager{body: `{"resource_type":"ceph.smb.future","cluster_id":"c","item_id":"s","extra":true}`}
	a := smb.NewFromConn(m)
	if _, err := a.Show(nil, nil); !errors.Is(err, smb.ErrUnknownResourceType) {
		t.Fatal(err)
	}
	rows, err := a.Show(nil, new(smb.ShowOptions).SetGeneric(true))
	if err != nil || len(rows) != 1 || rows[0].Identity().String() != "ceph.smb.future.c.s" || rows[0].(*smb.GenericResource).Values["extra"] != true {
		t.Fatal(rows, err)
	}
	g, err := smb.ToGeneric(smb.NewShareToRemove("c", "s"))
	if err != nil {
		t.Fatal(err)
	}
	typed, err := g.Convert()
	if err != nil || typed.Intent() != smb.Removed || typed.Identity() != g.Identity() {
		t.Fatal(typed, err)
	}
}
