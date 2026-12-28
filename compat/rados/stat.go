package rados

import "context"

// GetFSID returns the authenticated cluster UUID.
func (c *Conn) GetFSID() (string, error) {
	client, err := c.connected()
	if err != nil {
		return "", err
	}
	return client.Snapshot().FSID.String(), nil
}

// GetInstanceID returns the authenticated client ID, or zero when disconnected.
func (c *Conn) GetInstanceID() uint64 {
	client, err := c.connected()
	if err != nil {
		return 0
	}
	return client.Snapshot().GlobalID
}

// ClusterStat reports capacity in KiB and the object count.
type ClusterStat struct {
	Kb          uint64
	Kb_used     uint64
	Kb_avail    uint64
	Num_objects uint64
}

// GetClusterStats requests cluster-wide statistics from a monitor.
// A monitor can silently ignore a request without pg read permission.
// In that case Shutdown interrupts the wait.
func (c *Conn) GetClusterStats() (ClusterStat, error) {
	client, err := c.connected()
	if err != nil {
		return ClusterStat{}, err
	}
	stat, err := client.Statfs(context.Background(), nil)
	if err != nil {
		return ClusterStat{}, convertError(err)
	}
	return ClusterStat{Kb: stat.KB, Kb_used: stat.KBUsed, Kb_avail: stat.KBAvail, Num_objects: stat.Objects}, nil
}
