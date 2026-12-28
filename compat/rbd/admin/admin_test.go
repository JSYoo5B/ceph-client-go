package admin_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/JSYoo5B/ceph-client-go/compat/rados"
	"github.com/JSYoo5B/ceph-client-go/compat/rbd/admin"
)

type mgr struct {
	*rados.Conn
	args         map[string]string
	data, status string
	err          error
}

func (m *mgr) MgrCommand(cmd [][]byte) ([]byte, string, error) {
	m.args = nil
	if len(cmd) != 1 || json.Unmarshal(cmd[0], &m.args) != nil {
		panic("invalid manager request")
	}
	return []byte(m.data), m.status, m.err
}

func TestTaskTargets(t *testing.T) {
	const record = `{"id":"u","refs":{"pool_namespace":"ns","image_id":"11"},"progress":0.5,"retry_attempts":2}`
	m := &mgr{data: record}
	tasks := admin.NewFromConn(m).Task()
	check := func(op, key, value string) func(admin.TaskResponse, error) {
		return func(r admin.TaskResponse, err error) {
			t.Helper()
			if err != nil || r.ID != "u" || r.Refs.PoolNamespace != "ns" || r.Progress != 0.5 || r.RetryAttempts != 2 || m.args["prefix"] != "rbd task "+op || m.args[key] != value || len(m.args) != 3 {
				t.Fatal(r, m.args, err)
			}
		}
	}
	check("add flatten", "image_spec", "pool/ns/img")(tasks.AddFlatten(admin.NewImageSpec("pool", "ns", "img")))
	check("add remove", "image_spec", "img")(tasks.AddRemove(admin.NewImageSpec("", "ns", "img")))
	check("add trash remove", "image_id_spec", "pool/11")(tasks.AddTrashRemove(admin.NewRawImageSpec("pool/11")))
	check("list", "task_id", "u")(tasks.GetTaskByID("u"))
	check("cancel", "task_id", "u")(tasks.Cancel("u"))
	m.data = "[" + record + "]"
	if list, err := tasks.List(); err != nil || len(list) != 1 || list[0].Refs.ImageID != "11" || len(m.args) != 2 {
		t.Fatal(list, err)
	}
	m.status = "denied"
	m.err = rados.ErrPermissionDenied
	if _, err := tasks.List(); !errors.Is(err, m.err) {
		t.Fatal(err)
	}
}

func TestMirrorSchedules(t *testing.T) {
	m := new(mgr)
	a := admin.NewFromConn(m).MirrorSnashotSchedule()
	scope := admin.NewLevelSpec("pool", "ns", "")
	if err := a.Add(scope, "2h", "01:00"); err != nil || m.args["level_spec"] != "pool/ns/" || m.args["start_time"] != "01:00" || m.args["interval"] != "2h" {
		t.Fatal(m.args, err)
	}
	if err := a.Remove(scope, admin.NoInterval, admin.NoStartTime); err != nil || len(m.args) != 3 || m.args["prefix"] != "rbd mirror snapshot schedule remove" {
		t.Fatal(m.args, err)
	}
	m.data = `{"7/ns":{"name":"pool/ns/","schedule":[{"interval":"2h","start_time":null}]}}`
	list, err := a.List(admin.NewRawLevelSpec(""))
	if err != nil || len(list) != 1 || list[0].LevelSpecID != "7/ns" || list[0].Schedule[0].Interval != "2h" || m.args["level_spec"] != "" {
		t.Fatal(list, err)
	}
	m.data = `{"scheduled_images":[{"image":"pool/ns/i","schedule_time":"tomorrow"}]}`
	pending, err := a.Status(scope)
	if err != nil || len(pending) != 1 || pending[0].Image != "pool/ns/i" || pending[0].ScheduleTime != "tomorrow" {
		t.Fatal(pending, err)
	}
	m.data = "malformed"
	if rows, err := a.List(scope); rows != nil || err == nil {
		t.Fatal(rows, err)
	}
}
