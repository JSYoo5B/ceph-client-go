package smb

import (
	"encoding/json"

	"github.com/JSYoo5B/ceph-client-go/compat/common/commands"
	"github.com/JSYoo5B/ceph-client-go/internal/admin"
)

// Commander provides both command channels with binary input.
type Commander interface{ commands.RadosBufferCommander }

// Admin operates on SMB resources through Ceph Manager.
type Admin struct{ conn Commander }

// NewFromConn borrows an existing connection.
func NewFromConn(conn Commander) *Admin { return &Admin{conn: conn} }

// PasswordFilter selects the manager's password representation.
type PasswordFilter string

const (
	PasswordFilterUnset  PasswordFilter = ""
	PasswordFilterNone   PasswordFilter = "none"
	PasswordFilterBase64 PasswordFilter = "base64"
	PasswordFilterHidden PasswordFilter = "hidden"
)

// ShowOptions controls the representation of resources returned by Show.
type ShowOptions struct {
	PasswordFilter PasswordFilter
	generic        bool
}

// SetGeneric selects generic resources for subsequent calls using these options.
func (o *ShowOptions) SetGeneric(b bool) *ShowOptions { o.generic = b; return o }

// Generic reports whether unknown fields are retained.
func (o *ShowOptions) Generic() bool { return o != nil && o.generic }

// ApplyOptions selects input and output password handling separately.
type ApplyOptions struct {
	PasswordFilter    PasswordFilter
	PasswordFilterOut PasswordFilter
	generic           bool
}

// SetGeneric requests generic resources in the result.
func (o *ApplyOptions) SetGeneric(b bool) *ApplyOptions { o.generic = b; return o }

// Generic reports whether generic decoding is enabled.
func (o *ApplyOptions) Generic() bool { return o != nil && o.generic }

type resourceGroup struct {
	Resources []Resource `json:"resources"`
}

func (g *resourceGroup) UnmarshalJSON(data []byte) error { return g.decode(data, false) }
func (g *resourceGroup) decode(data []byte, generic bool) error {
	var reply struct {
		Kind      ResourceType      `json:"resource_type"`
		Resources []json.RawMessage `json:"resources"`
	}
	if err := json.Unmarshal(data, &reply); err != nil {
		return err
	}
	if reply.Kind != "" {
		reply.Resources = []json.RawMessage{data}
	}
	items := make([]Resource, len(reply.Resources))
	for i, raw := range reply.Resources {
		r, err := decodeResource(raw, generic)
		if err != nil {
			return err
		}
		items[i] = r
	}
	g.Resources = items
	return nil
}

// Show requests the given resources. An empty selection lists all resources.
func (a *Admin) Show(refs []ResourceRef, opts *ShowOptions) ([]Resource, error) {
	names := make([]string, len(refs))
	for i, ref := range refs {
		names[i] = ref.String()
	}
	req := map[string]any{"prefix": "smb show", "format": "json", "results": "full", "resource_names": names}
	if opts != nil && opts.PasswordFilter != "" {
		req["password_filter"] = opts.PasswordFilter
	}
	data, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	reply := admin.Reply(a.conn.MgrCommand([][]byte{data})).NoStatus()
	if err := reply.End(); err != nil {
		return nil, err
	}
	var group resourceGroup
	if err := group.decode(reply.Body(), opts.Generic()); err != nil {
		return nil, err
	}
	return group.Resources, nil
}

// Apply validates the whole batch before sending it. A nil error means the
// reply decoded successfully. Check ResultGroup.Ok for partial failures.
func (a *Admin) Apply(resources []Resource, opts *ApplyOptions) (ResultGroup, error) {
	var result ResultGroup
	if err := ValidateResources(resources); err != nil {
		return result, err
	}
	input, err := json.Marshal(resourceGroup{resources})
	if err != nil {
		return result, err
	}
	req := map[string]string{"prefix": "smb apply", "format": "json"}
	if opts != nil {
		if opts.PasswordFilter != "" {
			req["password_filter"] = string(opts.PasswordFilter)
		}
		if opts.PasswordFilterOut != "" {
			req["password_filter_out"] = string(opts.PasswordFilterOut)
		}
	}
	data, err := json.Marshal(req)
	if err != nil {
		return result, err
	}
	reply := admin.Reply(a.conn.MgrCommandWithInputBuffer([][]byte{data}, input)).NoStatus()
	if !opts.Generic() {
		err := reply.Unmarshal(&result).End()
		return result, err
	}
	var rows struct {
		Success bool              `json:"success"`
		Results []json.RawMessage `json:"results"`
	}
	if err := reply.Unmarshal(&rows).End(); err != nil {
		return result, err
	}
	for _, raw := range rows.Results {
		r := new(Result)
		if err := r.decode(raw, true); err != nil {
			return ResultGroup{}, err
		}
		result.Results = append(result.Results, r)
	}
	result.Success = rows.Success
	return result, nil
}

func errorPick(g ResultGroup, err error) error {
	if err != nil {
		return err
	}
	if !g.Ok() {
		return g
	}
	return nil
}

// RemoveCluster requests removal of one cluster.
func (a *Admin) RemoveCluster(id string) error {
	return errorPick(a.Apply([]Resource{NewClusterToRemove(id)}, nil))
}

// RemoveShare requests removal of a share within a cluster.
func (a *Admin) RemoveShare(clusterID, id string) error {
	return errorPick(a.Apply([]Resource{NewShareToRemove(clusterID, id)}, nil))
}

// RemoveJoinAuth requests removal of a domain join resource.
func (a *Admin) RemoveJoinAuth(id string) error {
	return errorPick(a.Apply([]Resource{NewJoinAuthToRemove(id)}, nil))
}

// RemoveUsersAndGroups requests removal of a local account set.
func (a *Admin) RemoveUsersAndGroups(id string) error {
	return errorPick(a.Apply([]Resource{NewUsersAndGroupsToRemove(id)}, nil))
}
