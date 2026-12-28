package osd_test

import (
	"errors"
	"math"
	"testing"

	"github.com/JSYoo5B/ceph-client-go/compat/common/admin/osd"
	"github.com/JSYoo5B/ceph-client-go/compat/rados"
)

type monitor struct {
	*rados.Conn
	sent, body string
	err        error
}

func (m *monitor) MonCommand(p []byte) ([]byte, string, error) {
	m.sent = string(p)
	return []byte(m.body), "monitor response", m.err
}
func TestBlocklistChanges(t *testing.T) {
	m := new(monitor)
	a := osd.NewFromConn(m)
	if err := a.OSDBlocklistAdd(osd.AddressEntry{}); err != osd.ErrEmptyArgument {
		t.Fatal(err)
	}
	for _, e := range []osd.AddressEntry{{Addr: "bad"}, {Addr: "192.0.2.1", Expire: -1}, {Addr: "::1", Expire: math.NaN()}, {Addr: "192.0.2.1/42"}} {
		if err := a.OSDBlocklistAdd(e); err != osd.ErrInvalidArgument || m.sent != "" {
			t.Fatal(e, err, m.sent)
		}
	}
	e := osd.AddressEntry{Addr: "2001:db8::/64", Expire: 10}
	if err := a.OSDBlocklistAdd(e); err != nil || m.sent != `{"addr":"2001:db8::/64","blocklistop":"add","expire":10.0,"prefix":"osd blocklist","range":"range"}` {
		t.Fatal(m.sent, err)
	}
	m.err = rados.ErrPermissionDenied
	if err := a.OSDBlocklistRemove(osd.AddressEntry{Addr: "192.0.2.3", Expire: 3}); !errors.Is(err, m.err) || m.sent != `{"addr":"192.0.2.3","blocklistop":"rm","prefix":"osd blocklist"}` {
		t.Fatal(m.sent, err)
	}
}
func TestBlocklistReplies(t *testing.T) {
	const ip = `[{"addr":"192.0.2.2:0/0","until":"2027-01-01T12:00:00.100000+0000"}]`
	const network = `[{"range":"2001:db8::/64","until":"2027-01-01T13:00:00.100000+0100"}]`
	m := new(monitor)
	a := osd.NewFromConn(m)
	for _, body := range []string{ip + network, `{"blocklist":` + ip + `,"range_blocklist":` + network + "}"} {
		m.body = body
		v, err := a.OSDBlocklist()
		if err != nil || len(*v) != 2 || (*v)[0].Addr != "192.0.2.2:0/0" || (*v)[1].Addr != "2001:db8::/64" || !(*v)[0].Until.Equal((*v)[1].Until) {
			t.Fatal(v, err)
		}
	}
	for _, body := range []string{ip + network + "[]", ip + "[", `[{"addr":"x","until":"bad"}]`} {
		m.body = body
		if v, err := a.OSDBlocklist(); v != nil || err == nil {
			t.Fatal(v, err)
		}
	}
}
