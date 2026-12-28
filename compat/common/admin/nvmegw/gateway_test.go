package nvmegw_test

import (
	"errors"
	"github.com/JSYoo5B/ceph-client-go/compat/common/admin/nvmegw"
	"github.com/JSYoo5B/ceph-client-go/compat/rados"
	"testing"
)

type monitor struct {
	*rados.Conn
	command, reply string
	err            error
}

func (m *monitor) MonCommand(cmd []byte) ([]byte, string, error) {
	m.command = string(cmd)
	return []byte(m.reply), "", m.err
}

func TestGateway(t *testing.T) {
	m := new(monitor)
	a := nvmegw.NewFromConn(m)
	if err := a.CreateGateway("gw1", "rbd", "g"); err != nil || m.command != `{"format":"json","group":"g","id":"gw1","pool":"rbd","prefix":"nvme-gw create"}` {
		t.Fatal(m.command, err)
	}
	m.reply = `{"epoch":2,"GW-epoch":3,"Anagrp list":"1","Created Gateways:":[{"gw-id":"gw1","anagrp-id":1,"performed-full-startup":1,"Availability":"available","ana states":"optimized"}]}`
	got, err := a.ShowGateways("rbd", "g")
	if err != nil || m.command != `{"format":"json","group":"g","pool":"rbd","prefix":"nvme-gw show"}` || got.Epoch != 2 || got.GatewayEpoch != 3 || got.ANAGroupList != "1" || len(got.Gateways) != 1 || got.Gateways[0].ID != "gw1" || got.Gateways[0].ANAStates != "optimized" {
		t.Fatal(m.command, got, err)
	}
	m.err = rados.ErrPermissionDenied
	if err := a.DeleteGateway("gw1", "rbd", "g"); !errors.Is(err, m.err) || m.command != `{"format":"json","group":"g","id":"gw1","pool":"rbd","prefix":"nvme-gw delete"}` {
		t.Fatal(m.command, err)
	}
	m.err = nil
	m.reply = "{"
	if v, err := a.ShowGateways("rbd", "g"); v != nil || err == nil {
		t.Fatal(v, err)
	}
}
