package admin

import (
	"encoding/json"
	"time"
)

// TimeStamp represents a Ceph manager timestamp in UTC.
type TimeStamp struct{ time.Time }

// String returns the manager's date and time representation.
func (t TimeStamp) String() string { return t.Format(time.DateTime) }

// UnmarshalJSON parses a quoted Ceph timestamp.
func (t *TimeStamp) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	parsed, err := time.Parse(time.DateTime, raw)
	if err == nil {
		t.Time = parsed
	}
	return err
}

// Feature names a subvolume capability.
type Feature string

const (
	SnapshotCloneFeature       Feature = "snapshot-clone"
	SnapshotAutoprotectFeature Feature = "snapshot-autoprotect"
	SnapshotRetentionFeature   Feature = "snapshot-retention"
)

// SubVolumeState identifies the lifecycle phase of a subvolume.
type SubVolumeState string

const (
	StateUnset        SubVolumeState = ""
	StateInit         SubVolumeState = "init"
	StatePending      SubVolumeState = "pending"
	StateInProgress   SubVolumeState = "in-progress"
	StateFailed       SubVolumeState = "failed"
	StateComplete     SubVolumeState = "complete"
	StateCanceled     SubVolumeState = "canceled"
	StateSnapRetained SubVolumeState = "snapshot-retained"
)

// SubVolumeInfo describes placement, ownership, capacity and snapshot support.
type SubVolumeInfo struct {
	Type          string         `json:"type"`
	Path          string         `json:"path"`
	State         SubVolumeState `json:"state"`
	Uid           int            `json:"uid"`
	Gid           int            `json:"gid"`
	Mode          int            `json:"mode"`
	BytesPercent  string         `json:"bytes_pcent"`
	BytesUsed     ByteCount      `json:"bytes_used"`
	BytesQuota    QuotaSize      `json:"-"`
	DataPool      string         `json:"data_pool"`
	PoolNamespace string         `json:"pool_namespace"`
	Atime         TimeStamp      `json:"atime"`
	Mtime         TimeStamp      `json:"mtime"`
	Ctime         TimeStamp      `json:"ctime"`
	CreatedAt     TimeStamp      `json:"created_at"`
	Features      []Feature      `json:"features"`
}

// SubVolumeGroupInfo describes a group's filesystem attributes and monitors.
type SubVolumeGroupInfo struct {
	Uid          int       `json:"uid"`
	Gid          int       `json:"gid"`
	Mode         int       `json:"mode"`
	BytesPercent string    `json:"bytes_pcent"`
	BytesUsed    ByteCount `json:"bytes_used"`
	BytesQuota   QuotaSize `json:"-"`
	DataPool     string    `json:"data_pool"`
	Atime        TimeStamp `json:"atime"`
	Mtime        TimeStamp `json:"mtime"`
	Ctime        TimeStamp `json:"ctime"`
	CreatedAt    TimeStamp `json:"created_at"`
	MonAddrs     []string  `json:"mon_addrs"`
}

type quota struct{ value QuotaSize }

func (q *quota) UnmarshalJSON(raw []byte) error {
	switch string(raw) {
	case "null":
		q.value = nil
	case `"infinite"`:
		q.value = Infinite
	default:
		var n ByteCount
		if err := json.Unmarshal(raw, &n); err != nil {
			return err
		}
		q.value = n
	}
	return nil
}

// SubVolumeInfo returns a nil quota when the manager omits it.
func (a *FSAdmin) SubVolumeInfo(volume, group, name string) (*SubVolumeInfo, error) {
	var r struct {
		SubVolumeInfo
		Limit quota `json:"bytes_quota"`
	}
	if err := a.mgr(subArgs("info", volume, group, name)).NoStatus().Unmarshal(&r).End(); err != nil {
		return nil, err
	}
	r.BytesQuota = r.Limit.value
	return &r.SubVolumeInfo, nil
}

// SubVolumeGroupInfo returns group properties including the exact byte quota.
func (a *FSAdmin) SubVolumeGroupInfo(volume, name string) (*SubVolumeGroupInfo, error) {
	var r struct {
		SubVolumeGroupInfo
		Limit quota `json:"bytes_quota"`
	}
	if err := a.mgr(groupArgs("info", volume, name)).NoStatus().Unmarshal(&r).End(); err != nil {
		return nil, err
	}
	r.BytesQuota = r.Limit.value
	return &r.SubVolumeGroupInfo, nil
}

func (a *FSAdmin) pin(req args, kind, setting string) (string, error) {
	req["pin_type"] = kind
	req["pin_setting"] = setting
	return text(a.mgr(req))
}

// PinSubVolume sets an MDS pin on a subvolume in the default group.
func (a *FSAdmin) PinSubVolume(volume, name, kind, setting string) (string, error) {
	return a.PinSubVolumeInGroup(volume, NoGroup, name, kind, setting)
}

// PinSubVolumeInGroup sets an MDS pin on a subvolume in a selected group.
func (a *FSAdmin) PinSubVolumeInGroup(volume, group, name, kind, setting string) (string, error) {
	return a.pin(subArgs("pin", volume, group, name), kind, setting)
}

// PinSubVolumeGroup sets the MDS pinning policy for a group.
func (a *FSAdmin) PinSubVolumeGroup(volume, group, kind, setting string) (string, error) {
	return a.pin(groupArgs("pin", volume, group), kind, setting)
}
