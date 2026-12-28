// Package manager provides go-ceph compatible management of Ceph manager modules.
package manager

import (
	"github.com/JSYoo5B/ceph-client-go/compat/common/commands"
	"github.com/JSYoo5B/ceph-client-go/internal/admin"
)

// MgrAdmin manages modules through the cluster monitors.
type MgrAdmin struct{ conn commands.RadosCommander }

// NewFromConn borrows an existing connection. The caller owns its lifetime.
func NewFromConn(conn commands.RadosCommander) *MgrAdmin { return &MgrAdmin{conn: conn} }

// DisabledModule describes a disabled module and why it may be unavailable.
type DisabledModule struct {
	Name        string `json:"name"`
	CanRun      bool   `json:"can_run"`
	ErrorString string `json:"error_string"`
}

// ModuleInfo groups modules by activation policy.
type ModuleInfo struct {
	EnabledModules  []string         `json:"enabled_modules"`
	AlwaysOnModules []string         `json:"always_on_modules"`
	DisabledModules []DisabledModule `json:"disabled_modules"`
}

// ListModules reads the current manager module configuration.
func (m *MgrAdmin) ListModules() (*ModuleInfo, error) {
	var info ModuleInfo
	err := admin.Query(m.conn, map[string]string{"prefix": "mgr module ls", "format": "json"}, &info)
	if err != nil {
		return nil, err
	}
	return &info, nil
}

// EnableModule requests activation, optionally passing Ceph's --force flag.
func (m *MgrAdmin) EnableModule(module string, force bool) error {
	args := map[string]string{"prefix": "mgr module enable", "format": "json", "module": module}
	if force {
		args["force"] = "--force"
	}
	return admin.Query(m.conn, args, nil)
}

// DisableModule requests deactivation of the named manager module.
func (m *MgrAdmin) DisableModule(module string) error {
	return admin.Query(m.conn, map[string]string{"prefix": "mgr module disable", "module": module, "format": "json"}, nil)
}
