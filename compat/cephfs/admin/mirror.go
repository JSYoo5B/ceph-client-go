package admin

// SnapshotMirrorAdmin manages directory snapshot replication.
type SnapshotMirrorAdmin struct{ fs *FSAdmin }

// SnapshotMirror returns a handle sharing the existing connection.
func (a *FSAdmin) SnapshotMirror() *SnapshotMirrorAdmin { return &SnapshotMirrorAdmin{fs: a} }

func mirrorArgs(action, fs string) args {
	return args{"prefix": "fs snapshot mirror " + action, "fs_name": fs, "format": "json"}
}
func (m *SnapshotMirrorAdmin) update(req args) error {
	return m.fs.mgr(req).NoStatus().EmptyBody().End()
}

// Enable activates snapshot mirroring for a filesystem.
func (m *SnapshotMirrorAdmin) Enable(fs string) error { return m.update(mirrorArgs("enable", fs)) }

// Disable stops snapshot mirroring for a filesystem.
func (m *SnapshotMirrorAdmin) Disable(fs string) error { return m.update(mirrorArgs("disable", fs)) }

// Add selects a directory for snapshot mirroring.
func (m *SnapshotMirrorAdmin) Add(fs, path string) error {
	req := mirrorArgs("add", fs)
	req["path"] = path
	return m.update(req)
}

// Remove stops mirroring a directory.
func (m *SnapshotMirrorAdmin) Remove(fs, path string) error {
	req := mirrorArgs("remove", fs)
	req["path"] = path
	return m.update(req)
}

// CreatePeerBootstrapToken returns sensitive bootstrap data for the peer.
// An empty site omits the site name.
func (m *SnapshotMirrorAdmin) CreatePeerBootstrapToken(fs, client, site string) (string, error) {
	req := mirrorArgs("peer_bootstrap create", fs)
	req["client_name"] = client
	if site != "" {
		req["site_name"] = site
	}
	var result struct {
		Token string `json:"token"`
	}
	err := m.fs.mgr(req).NoStatus().Unmarshal(&result).End()
	return result.Token, err
}

// ImportPeerBoostrapToken configures a peer using its bootstrap data.
// The method name retains the go-ceph spelling.
func (m *SnapshotMirrorAdmin) ImportPeerBoostrapToken(fs, token string) error {
	req := mirrorArgs("peer_bootstrap import", fs)
	req["token"] = token
	return m.update(req)
}

// DaemonID is the numeric identifier of a mirror daemon.
type DaemonID uint

// FileSystemID identifies a filesystem served by a mirror daemon.
type FileSystemID uint

// PeerUUID identifies a remote mirror peer.
type PeerUUID string

// DaemonStatusPeer identifies the remote filesystem and client.
type DaemonStatusPeer struct {
	ClientName  string `json:"client_name"`
	ClusterName string `json:"cluster_name"`
	FSName      string `json:"fs_name"`
}

// DaemonStatusPeerStats tracks failures and recoveries for a peer.
type DaemonStatusPeerStats struct {
	FailureCount  uint64 `json:"failure_count"`
	RecoveryCount uint64 `json:"recovery_count"`
}

// DaemonStatusPeerInfo combines identity, target and peer counters.
type DaemonStatusPeerInfo struct {
	UUID   PeerUUID              `json:"uuid"`
	Remote DaemonStatusPeer      `json:"remote"`
	Stats  DaemonStatusPeerStats `json:"stats"`
}

// DaemonStatusFileSystemInfo describes one daemon's assignments for a filesystem.
type DaemonStatusFileSystemInfo struct {
	FileSystemID   FileSystemID           `json:"filesystem_id"`
	Name           string                 `json:"name"`
	DirectoryCount int64                  `json:"directory_count"`
	Peers          []DaemonStatusPeerInfo `json:"peers"`
}

// DaemonStatusInfo groups filesystem assignments by daemon.
type DaemonStatusInfo struct {
	DaemonID    DaemonID                     `json:"daemon_id"`
	FileSystems []DaemonStatusFileSystemInfo `json:"filesystems"`
}

// DaemonStatusResults is the manager's list of mirror daemon reports.
type DaemonStatusResults []DaemonStatusInfo

// DaemonStatus fetches mirror daemon assignments and peer statistics.
func (m *SnapshotMirrorAdmin) DaemonStatus(fs string) (DaemonStatusResults, error) {
	var result DaemonStatusResults
	if err := m.fs.mgr(mirrorArgs("daemon status", fs)).NoStatus().Unmarshal(&result).End(); err != nil {
		return nil, err
	}
	return result, nil
}

// PeerInfo describes a configured mirror destination.
type PeerInfo struct {
	ClientName string `json:"client_name"`
	SiteName   string `json:"site_name"`
	FSName     string `json:"fs_name"`
	MonHost    string `json:"mon_host"`
}

// PeerListResults indexes peers by UUID.
type PeerListResults map[PeerUUID]PeerInfo

// PeerList reads the configured peers for fs.
func (m *SnapshotMirrorAdmin) PeerList(fs string) (PeerListResults, error) {
	var result PeerListResults
	if err := m.fs.mgr(mirrorArgs("peer_list", fs)).NoStatus().Unmarshal(&result).End(); err != nil {
		return nil, err
	}
	return result, nil
}
