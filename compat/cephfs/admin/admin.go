// Package admin exposes go-ceph CephFS administration through MON and MGR commands.
package admin

import (
	"encoding/json"
	"strings"

	"github.com/JSYoo5B/ceph-client-go/compat/common/admin/manager"
	"github.com/JSYoo5B/ceph-client-go/compat/common/commands"
	"github.com/JSYoo5B/ceph-client-go/compat/rados"
	"github.com/JSYoo5B/ceph-client-go/internal/admin"
)

// RadosCommander accepts both monitor and manager commands.
type RadosCommander = commands.RadosCommander

// NotImplementedError exposes the response from a daemon without the requested command.
type NotImplementedError = admin.NotImplementedError

var (
	// ErrBodyNotEmpty means the command returned unexpected output.
	ErrBodyNotEmpty = admin.ErrBodyNotEmpty
	// ErrStatusNotEmpty means the command reported unexpected status text.
	ErrStatusNotEmpty = admin.ErrStatusNotEmpty
)

// FSAdmin administers filesystems using an existing cluster connection.
type FSAdmin struct{ conn RadosCommander }

// NewFromConn borrows conn. Its owner remains responsible for shutdown.
func NewFromConn(conn RadosCommander) *FSAdmin { return &FSAdmin{conn: conn} }

type args map[string]any

func (a *FSAdmin) mgr(req args) admin.Response {
	if a.conn == nil {
		return admin.Reply(nil, "", rados.ErrNotConnected)
	}
	data, err := json.Marshal(req)
	if err != nil {
		return admin.Reply(nil, "", err)
	}
	return admin.Reply(a.conn.MgrCommand([][]byte{data}))
}

func (a *FSAdmin) mon(prefix string) admin.Response {
	if a.conn == nil {
		return admin.Reply(nil, "", rados.ErrNotConnected)
	}
	data, err := json.Marshal(args{"prefix": prefix, "format": "json"})
	if err != nil {
		return admin.Reply(nil, "", err)
	}
	return admin.Reply(a.conn.MonCommand(data))
}

func names(r admin.Response) ([]string, error) {
	var entries []struct {
		Name string `json:"name"`
	}
	if err := r.NoStatus().Unmarshal(&entries).End(); err != nil {
		return nil, err
	}
	result := make([]string, len(entries))
	for i, entry := range entries {
		result[i] = entry.Name
	}
	return result, nil
}

func text(r admin.Response) (string, error) {
	if err := r.NoStatus().End(); err != nil {
		return "", err
	}
	return strings.TrimRight(string(r.Body()), "\n"), nil
}

// EnableMirroringModule enables the mirroring manager module.
func (a *FSAdmin) EnableMirroringModule(force bool) error {
	if a.conn == nil {
		return rados.ErrNotConnected
	}
	return manager.NewFromConn(a.conn).EnableModule("mirroring", force)
}

// DisableMirroringModule disables the mirroring manager module.
func (a *FSAdmin) DisableMirroringModule() error {
	if a.conn == nil {
		return rados.ErrNotConnected
	}
	return manager.NewFromConn(a.conn).DisableModule("mirroring")
}
