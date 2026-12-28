package admin

import (
	"errors"
	"strconv"
)

// NoGroup selects the default subvolume group.
const NoGroup = ""

// ByteCount expresses a size in bytes.
type ByteCount uint64

// QuotaSize accepts ByteCount or Infinite.
type QuotaSize interface{ resizeValue() string }

func (b ByteCount) resizeValue() string { return strconv.FormatUint(uint64(b), 10) }

type specialSize string

func (s specialSize) resizeValue() string { return string(s) }

// Infinite removes a subvolume quota.
const Infinite = specialSize("infinite")

// SubVolumeGroupOptions configures ownership, permissions and pool placement.
// Zero fields preserve manager defaults.
type SubVolumeGroupOptions struct {
	Uid        int
	Gid        int
	Mode       int
	PoolLayout string
}

// SubVolumeOptions adds a byte quota and namespace isolation to creation settings.
type SubVolumeOptions struct {
	Size              ByteCount
	Uid               int
	Gid               int
	Mode              int
	PoolLayout        string
	NamespaceIsolated bool
}

// SubVolRmFlags controls missing targets and snapshot retention during removal.
type SubVolRmFlags struct {
	Force           bool
	RetainSnapshots bool
}

func groupArgs(op, volume, group string) args {
	return args{"prefix": "fs subvolumegroup " + op, "format": "json", "vol_name": volume, "group_name": group}
}
func subArgs(op, volume, group, name string) args {
	req := args{"prefix": "fs subvolume " + op, "format": "json", "vol_name": volume, "sub_name": name}
	if group != NoGroup {
		req["group_name"] = group
	}
	return req
}
func (o SubVolumeGroupOptions) apply(req args) {
	if o.Uid != 0 {
		req["uid"] = o.Uid
	}
	if o.Gid != 0 {
		req["gid"] = o.Gid
	}
	if o.Mode != 0 {
		req["mode"] = strconv.FormatInt(int64(o.Mode), 8)
	}
	if o.PoolLayout != "" {
		req["pool_layout"] = o.PoolLayout
	}
}
func (a *FSAdmin) remove(req args, force bool) error {
	if force {
		req["force"] = true
	}
	return a.mgr(req).NoData().End()
}

// CreateSubVolumeGroup creates a group using defaults when options is nil.
func (a *FSAdmin) CreateSubVolumeGroup(volume, name string, options *SubVolumeGroupOptions) error {
	req := groupArgs("create", volume, name)
	if options != nil {
		options.apply(req)
	}
	return a.mgr(req).NoData().End()
}

// ListSubVolumeGroups lists groups in volume.
func (a *FSAdmin) ListSubVolumeGroups(volume string) ([]string, error) {
	return names(a.mgr(args{"prefix": "fs subvolumegroup ls", "vol_name": volume, "format": "json"}))
}

// RemoveSubVolumeGroup removes an empty group.
func (a *FSAdmin) RemoveSubVolumeGroup(volume, name string) error {
	return a.remove(groupArgs("rm", volume, name), false)
}

// ForceRemoveSubVolumeGroup asks the manager to tolerate a missing group.
func (a *FSAdmin) ForceRemoveSubVolumeGroup(volume, name string) error {
	return a.remove(groupArgs("rm", volume, name), true)
}

// SubVolumeGroupPath returns the group's filesystem path.
func (a *FSAdmin) SubVolumeGroupPath(volume, name string) (string, error) {
	req := groupArgs("getpath", volume, name)
	delete(req, "format")
	return text(a.mgr(req))
}

// CreateSubVolume creates a subvolume. Nil options select manager defaults.
func (a *FSAdmin) CreateSubVolume(volume, group, name string, options *SubVolumeOptions) error {
	req := subArgs("create", volume, group, name)
	if options == nil {
		options = &SubVolumeOptions{}
	}
	SubVolumeGroupOptions{options.Uid, options.Gid, options.Mode, options.PoolLayout}.apply(req)
	if options.Size != 0 {
		req["size"] = options.Size
	}
	req["namespace_isolated"] = options.NamespaceIsolated
	return a.mgr(req).NoData().End()
}

// ListSubVolumes returns subvolume names in one group.
func (a *FSAdmin) ListSubVolumes(volume, group string) ([]string, error) {
	req := subArgs("ls", volume, group, "")
	delete(req, "sub_name")
	return names(a.mgr(req))
}

// RemoveSubVolume requests removal without retaining snapshots.
func (a *FSAdmin) RemoveSubVolume(volume, group, name string) error {
	return a.RemoveSubVolumeWithFlags(volume, group, name, SubVolRmFlags{})
}

// ForceRemoveSubVolume tolerates a missing subvolume.
func (a *FSAdmin) ForceRemoveSubVolume(volume, group, name string) error {
	return a.RemoveSubVolumeWithFlags(volume, group, name, SubVolRmFlags{Force: true})
}

// RemoveSubVolumeWithFlags selects the removal and snapshot retention policy.
func (a *FSAdmin) RemoveSubVolumeWithFlags(volume, group, name string, flags SubVolRmFlags) error {
	req := subArgs("rm", volume, group, name)
	if flags.RetainSnapshots {
		req["retain_snapshots"] = true
	}
	return a.remove(req, flags.Force)
}

// SubVolumePath resolves a subvolume to a filesystem path.
func (a *FSAdmin) SubVolumePath(volume, group, name string) (string, error) {
	req := subArgs("getpath", volume, group, name)
	delete(req, "format")
	return text(a.mgr(req))
}

// SubVolumeResizeResult reports utilization after changing a quota.
type SubVolumeResizeResult struct {
	BytesUsed    ByteCount `json:"bytes_used"`
	BytesQuota   ByteCount `json:"bytes_quota"`
	BytesPercent string    `json:"bytes_pcent"`
}

// ResizeSubVolume sets a quota or removes it with Infinite. A true noShrink
// asks the server to refuse limits below current usage.
func (a *FSAdmin) ResizeSubVolume(volume, group, name string, newSize QuotaSize, noShrink bool) (*SubVolumeResizeResult, error) {
	if newSize == nil {
		return nil, errors.New("missing quota size")
	}
	req := subArgs("resize", volume, group, name)
	req["new_size"] = newSize.resizeValue()
	req["no_shrink"] = noShrink
	var rows []*SubVolumeResizeResult
	if err := a.mgr(req).NoStatus().Unmarshal(&rows).End(); err != nil {
		return nil, err
	}
	if len(rows) == 0 || rows[0] == nil {
		return nil, errors.New("missing subvolume resize result")
	}
	return rows[0], nil
}
