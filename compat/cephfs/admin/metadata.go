package admin

func snapArgs(op, volume, group, name, snap string) args {
	req := subArgs("snapshot "+op, volume, group, name)
	req["snap_name"] = snap
	return req
}
func (a *FSAdmin) listMetadata(req args) (map[string]string, error) {
	var entries map[string]string
	if err := a.mgr(req).NoStatus().Unmarshal(&entries).End(); err != nil {
		return nil, err
	}
	return entries, nil
}

// ListMetadata returns all entries in subvolume metadata.
func (a *FSAdmin) ListMetadata(volume, group, name string) (map[string]string, error) {
	req := subArgs("metadata ls", volume, group, name)
	return a.listMetadata(req)
}

// GetMetadata reads a value from subvolume metadata.
func (a *FSAdmin) GetMetadata(volume, group, name, key string) (string, error) {
	req := subArgs("metadata get", volume, group, name)
	req["key_name"] = key
	return text(a.mgr(req))
}

// SetMetadata writes one value to subvolume metadata.
func (a *FSAdmin) SetMetadata(volume, group, name, key, value string) error {
	req := subArgs("metadata set", volume, group, name)
	req["key_name"] = key
	req["value"] = value
	return a.mgr(req).NoData().End()
}

// RemoveMetadata removes a key from subvolume metadata.
func (a *FSAdmin) RemoveMetadata(volume, group, name, key string) error {
	req := subArgs("metadata rm", volume, group, name)
	req["key_name"] = key
	return a.remove(req, false)
}

// ForceRemoveMetadata requests forced removal of a key from subvolume metadata.
func (a *FSAdmin) ForceRemoveMetadata(volume, group, name, key string) error {
	req := subArgs("metadata rm", volume, group, name)
	req["key_name"] = key
	return a.remove(req, true)
}

// ListSnapshotMetadata returns all entries in snapshot metadata.
func (a *FSAdmin) ListSnapshotMetadata(volume, group, name, snap string) (map[string]string, error) {
	req := snapArgs("metadata ls", volume, group, name, snap)
	return a.listMetadata(req)
}

// GetSnapshotMetadata reads a value from snapshot metadata.
func (a *FSAdmin) GetSnapshotMetadata(volume, group, name, snap, key string) (string, error) {
	req := snapArgs("metadata get", volume, group, name, snap)
	req["key_name"] = key
	return text(a.mgr(req))
}

// SetSnapshotMetadata writes one value to snapshot metadata.
func (a *FSAdmin) SetSnapshotMetadata(volume, group, name, snap, key, value string) error {
	req := snapArgs("metadata set", volume, group, name, snap)
	req["key_name"] = key
	req["value"] = value
	return a.mgr(req).NoData().End()
}

// RemoveSnapshotMetadata removes a key from snapshot metadata.
func (a *FSAdmin) RemoveSnapshotMetadata(volume, group, name, snap, key string) error {
	req := snapArgs("metadata rm", volume, group, name, snap)
	req["key_name"] = key
	return a.remove(req, false)
}

// ForceRemoveSnapshotMetadata requests forced removal of a key from snapshot metadata.
func (a *FSAdmin) ForceRemoveSnapshotMetadata(volume, group, name, snap, key string) error {
	req := snapArgs("metadata rm", volume, group, name, snap)
	req["key_name"] = key
	return a.remove(req, true)
}
