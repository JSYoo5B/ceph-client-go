package manager_test

import (
	"encoding/json"
	"errors"
	"github.com/JSYoo5B/ceph-client-go/compat/common/admin/manager"
	"github.com/JSYoo5B/ceph-client-go/compat/rados"
	"maps"
	"testing"
)

type monitor struct {
	*rados.Conn
	args         map[string]string
	body, status string
	err          error
}

func (m *monitor) MonCommand(data []byte) ([]byte, string, error) {
	m.args = nil
	if err := json.Unmarshal(data, &m.args); err != nil {
		return nil, "", err
	}
	return []byte(m.body), m.status, m.err
}
func TestModuleCommands(t *testing.T) {
	m := &monitor{body: `{"always_on_modules":["status"],"enabled_modules":["balancer"],"disabled_modules":[{"name":"x","can_run":true,"error_string":"reason"}]}`}
	a := manager.NewFromConn(m)
	info, err := a.ListModules()
	if err != nil || info.AlwaysOnModules[0] != "status" || info.EnabledModules[0] != "balancer" || info.DisabledModules[0] != (manager.DisabledModule{Name: "x", CanRun: true, ErrorString: "reason"}) {
		t.Fatal(info, err)
	}
	if !maps.Equal(m.args, map[string]string{"prefix": "mgr module ls", "format": "json"}) {
		t.Fatal(m.args)
	}
	m.body = ""
	args := map[string]string{"prefix": "mgr module enable", "module": "x", "format": "json"}
	if err := a.EnableModule("x", false); err != nil || !maps.Equal(m.args, args) {
		t.Fatal(m.args, err)
	}
	args["force"] = "--force"
	if err := a.EnableModule("x", true); err != nil || !maps.Equal(m.args, args) {
		t.Fatal(m.args, err)
	}
	delete(args, "force")
	args["prefix"] = "mgr module disable"
	if err := a.DisableModule("x"); err != nil || !maps.Equal(m.args, args) {
		t.Fatal(m.args, err)
	}
	m.body = "bad"
	if info, err := a.ListModules(); info != nil || err == nil {
		t.Fatal(info, err)
	}
	if err := a.DisableModule("x"); err == nil {
		t.Fatal("unexpected body accepted")
	}
	m.status = "denied"
	m.err = rados.ErrPermissionDenied
	if err := a.EnableModule("x", true); !errors.Is(err, rados.ErrPermissionDenied) {
		t.Fatal(err)
	}
}
