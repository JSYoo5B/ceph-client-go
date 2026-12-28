package admin

// SubVolumeSnapshotInfo describes the snapshot and its clone dependencies.
type SubVolumeSnapshotInfo struct {
	CreatedAt        TimeStamp `json:"created_at"`
	DataPool         string    `json:"data_pool"`
	HasPendingClones string    `json:"has_pending_clones"`
	Protected        string    `json:"protected"`
	Size             ByteCount `json:"size"`
}

// CreateSubVolumeSnapshot snapshots the named subvolume.
func (a *FSAdmin) CreateSubVolumeSnapshot(volume, group, source, name string) error {
	return a.mgr(snapArgs("create", volume, group, source, name)).NoData().End()
}

// RemoveSubVolumeSnapshot removes one snapshot.
func (a *FSAdmin) RemoveSubVolumeSnapshot(volume, group, source, name string) error {
	return a.remove(snapArgs("rm", volume, group, source, name), false)
}

// ForceRemoveSubVolumeSnapshot tolerates a missing snapshot.
func (a *FSAdmin) ForceRemoveSubVolumeSnapshot(volume, group, source, name string) error {
	return a.remove(snapArgs("rm", volume, group, source, name), true)
}

// ListSubVolumeSnapshots lists snapshots of one subvolume.
func (a *FSAdmin) ListSubVolumeSnapshots(volume, group, name string) ([]string, error) {
	return names(a.mgr(subArgs("snapshot ls", volume, group, name)))
}

// SubVolumeSnapshotInfo queries a single snapshot.
func (a *FSAdmin) SubVolumeSnapshotInfo(volume, group, source, name string) (*SubVolumeSnapshotInfo, error) {
	var info SubVolumeSnapshotInfo
	if err := a.mgr(snapArgs("info", volume, group, source, name)).NoStatus().Unmarshal(&info).End(); err != nil {
		return nil, err
	}
	return &info, nil
}

// SubVolumeSnapshotPath resolves a snapshot path on managers supporting getpath.
func (a *FSAdmin) SubVolumeSnapshotPath(volume, group, source, name string) (string, error) {
	return text(a.mgr(snapArgs("getpath", volume, group, source, name)))
}

// ProtectSubVolumeSnapshot requests explicit snapshot protection on older clusters.
func (a *FSAdmin) ProtectSubVolumeSnapshot(volume, group, source, name string) error {
	return a.mgr(snapArgs("protect", volume, group, source, name)).FilterDeprecated().NoData().End()
}

// UnprotectSubVolumeSnapshot removes explicit protection when supported.
func (a *FSAdmin) UnprotectSubVolumeSnapshot(volume, group, source, name string) error {
	return a.mgr(snapArgs("unprotect", volume, group, source, name)).FilterDeprecated().NoData().End()
}
