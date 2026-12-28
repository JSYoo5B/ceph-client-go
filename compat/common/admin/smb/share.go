package smb

import "errors"

// AccessCategory selects a user or group rule.
type AccessCategory string

const (
	UserAccess  AccessCategory = "user"
	GroupAccess AccessCategory = "group"
)

// AccessMode identifies the permissions for a login rule.
type AccessMode string

const (
	ReadAccess      AccessMode = "read"
	ReadWriteAccess AccessMode = "read-write"
	AdminAccess     AccessMode = "admin"
	NoneAccess      AccessMode = "none"
)

// CephFSProvider selects the Samba VFS implementation.
type CephFSProvider string

const (
	SambaVFSProvider        CephFSProvider = "samba-vfs"
	SambaVFSNewProvider     CephFSProvider = "samba-vfs/new"
	SambaVFSClassicProvider CephFSProvider = "samba-vfs/classic"
	SambaVFSProxiedProvider CephFSProvider = "samba-vfs/proxied"
)

// CephFSSource identifies the filesystem path behind a share.
type CephFSSource struct {
	Volume         string         `json:"volume"`
	SubVolumeGroup string         `json:"subvolumegroup,omitempty"`
	SubVolume      string         `json:"subvolume,omitempty"`
	Path           string         `json:"path"`
	Provider       CephFSProvider `json:"provider,omitempty"`
}

// ShareAccess assigns permissions to one user or group.
type ShareAccess struct {
	Name     string         `json:"name"`
	Category AccessCategory `json:"category"`
	Access   AccessMode     `json:"access"`
}

// Validate checks a login rule against the go-ceph accepted modes.
func (s *ShareAccess) Validate() error {
	if s.Name == "" {
		return errors.New("missing Name")
	}
	if s.Category != "" && s.Category != UserAccess && s.Category != GroupAccess {
		return errors.New("invalid Category")
	}
	switch s.Access {
	case "", ReadAccess, ReadWriteAccess, AdminAccess:
		return nil
	}
	return errors.New("invalid Access mode")
}

// Share exposes a CephFS path through a named SMB cluster.
type Share struct {
	IntentValue    Intent        `json:"intent"`
	ClusterID      string        `json:"cluster_id"`
	ShareID        string        `json:"share_id"`
	Name           string        `json:"name"`
	ReadOnly       bool          `json:"readonly"`
	Browseable     bool          `json:"browseable"`
	CephFS         *CephFSSource `json:"cephfs,omitempty"`
	RestrictAccess bool          `json:"restrict_access"`
	LoginControl   []ShareAccess `json:"login_control,omitempty"`
}

// NewShare creates a share specification requiring a CephFS source.
func NewShare(clusterID, shareID string) *Share {
	return &Share{IntentValue: Present, ClusterID: clusterID, ShareID: shareID}
}

// NewShareToRemove identifies the share to delete.
func NewShareToRemove(clusterID, shareID string) *Share {
	return &Share{IntentValue: Removed, ClusterID: clusterID, ShareID: shareID}
}

// SetCephFS updates the source and preserves the selected provider.
func (s *Share) SetCephFS(volume, group, sub, path string) *Share {
	if s.CephFS == nil {
		s.CephFS = new(CephFSSource)
	}
	s.CephFS.Volume, s.CephFS.SubVolumeGroup, s.CephFS.SubVolume, s.CephFS.Path = volume, group, sub, path
	return s
}

// Validate checks both IDs and, when present, the source and login rules.
func (s *Share) Validate() error {
	if s.IntentValue != Present && s.IntentValue != Removed {
		return errors.New("missing IntentValue")
	}
	if s.ClusterID == "" {
		return errors.New("missing ClusterID")
	}
	if s.ShareID == "" {
		return errors.New("missing ShareID")
	}
	if s.IntentValue == Removed {
		return nil
	}
	if s.CephFS == nil || s.CephFS.Volume == "" {
		return errors.New("missing CephFS Volume")
	}
	for i := range s.LoginControl {
		if err := s.LoginControl[i].Validate(); err != nil {
			return err
		}
	}
	return nil
}
