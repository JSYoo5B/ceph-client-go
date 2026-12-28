package admin

import (
	"bytes"
	"encoding/json"

	"github.com/JSYoo5B/ceph-client-go/internal/admin"
)

// FSPoolInfo maps a filesystem to its metadata and data pools.
type FSPoolInfo struct {
	Name           string   `json:"name"`
	MetadataPool   string   `json:"metadata_pool"`
	MetadataPoolID int      `json:"metadata_pool_id"`
	DataPools      []string `json:"data_pools"`
	DataPoolIDs    []int    `json:"data_pool_ids"`
}

// VolumeIdent pairs a filesystem name with its numeric identifier.
type VolumeIdent struct {
	Name string
	ID   int64
}

// VolumePool reports space usage for a filesystem pool.
type VolumePool struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Available uint64 `json:"avail"`
	Used      uint64 `json:"used"`
}

// VolumeStatus summarizes filesystem pools and the first reported MDS version.
type VolumeStatus struct {
	MDSVersion string       `json:"mds_version"`
	Pools      []VolumePool `json:"pools"`
}

// PoolInfo describes the capacity of a volume pool.
type PoolInfo struct {
	Available int    `json:"avail"`
	Name      string `json:"name"`
	Used      int    `json:"used"`
}

// PoolType partitions volume capacity by pool role.
type PoolType struct {
	DataPool     []PoolInfo `json:"data"`
	MetadataPool []PoolInfo `json:"metadata"`
}

// VolInfo describes volume usage and outstanding deletions.
type VolInfo struct {
	MonAddrs          []string `json:"mon_addrs"`
	PendingSubvolDels int      `json:"pending_subvolume_deletions"`
	Pools             PoolType `json:"pools"`
	UsedSize          int      `json:"used_size"`
}

// ListVolumes returns the names tracked by the volumes module.
func (a *FSAdmin) ListVolumes() ([]string, error) {
	return names(a.mgr(args{"prefix": "fs volume ls"}))
}

// ListFileSystems reads pool assignments from the monitor.
func (a *FSAdmin) ListFileSystems() ([]FSPoolInfo, error) {
	var rows []FSPoolInfo
	if err := a.mon("fs ls").NoStatus().Unmarshal(&rows).End(); err != nil {
		return nil, err
	}
	return rows, nil
}

// EnumerateVolumes reads filesystem IDs from the monitor's FSMap.
func (a *FSAdmin) EnumerateVolumes() ([]VolumeIdent, error) {
	var dump struct {
		Systems []struct {
			ID  int64 `json:"id"`
			Map struct {
				Name string `json:"fs_name"`
			} `json:"mdsmap"`
		} `json:"filesystems"`
	}
	if err := a.mon("fs dump").FilterPrefix("dumped fsmap epoch").NoStatus().Unmarshal(&dump).End(); err != nil {
		return nil, err
	}
	out := make([]VolumeIdent, len(dump.Systems))
	for i, fs := range dump.Systems {
		out[i] = VolumeIdent{Name: fs.Map.Name, ID: fs.ID}
	}
	return out, nil
}

// FetchVolumeInfo asks the manager for capacity and deletion information.
func (a *FSAdmin) FetchVolumeInfo(volume string) (*VolInfo, error) {
	req := args{"prefix": "fs volume info", "format": "json", "vol_name": volume}
	var result VolInfo
	if err := a.mgr(req).NoStatus().Unmarshal(&result).End(); err != nil {
		return nil, err
	}
	return &result, nil
}

// VolumeStatus accepts both scalar and per-daemon MDS version replies.
// A legacy text-only result returns NotImplementedError.
func (a *FSAdmin) VolumeStatus(name string) (*VolumeStatus, error) {
	reply := a.mgr(args{"prefix": "fs status", "format": "json", "fs": name}).NoStatus()
	if err := reply.End(); err != nil {
		return nil, err
	}
	var status struct {
		Pools   []VolumePool    `json:"pools"`
		Version json.RawMessage `json:"mds_version"`
	}
	if err := reply.Unmarshal(&status).End(); err != nil {
		if bytes.HasPrefix(reply.Body(), []byte("ceph")) {
			return nil, NotImplementedError{Response: admin.Reply(reply.Body(), "this ceph version returns a non-parsable volume status response", err)}
		}
		return nil, err
	}
	out := &VolumeStatus{Pools: status.Pools}
	if len(status.Version) != 0 {
		if err := json.Unmarshal(status.Version, &out.MDSVersion); err != nil {
			var rows []struct {
				Version string `json:"version"`
			}
			if err := json.Unmarshal(status.Version, &rows); err != nil {
				return nil, err
			}
			if len(rows) > 0 {
				out.MDSVersion = rows[0].Version
			}
		}
	}
	return out, nil
}
