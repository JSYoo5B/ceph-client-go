package admin

import (
	"strings"

	"github.com/JSYoo5B/ceph-client-go/internal/admin"
)

type response = admin.Response

// NotProtectedError indicates that the source needs explicit protection.
type NotProtectedError struct{ response }

// CloneOptions specifies the destination group and pool layout.
type CloneOptions struct {
	TargetGroup string
	PoolLayout  string
}

// CloneSubVolumeSnapshot queues a clone. TargetGroup selects the destination
// independently of the source group. Use CloneStatus to observe completion.
func (a *FSAdmin) CloneSubVolumeSnapshot(volume, group, subvolume, snapshot, name string, o *CloneOptions) error {
	req := snapArgs("clone", volume, group, subvolume, snapshot)
	req["target_sub_name"] = name
	if o != nil {
		if o.TargetGroup != "" {
			req["target_group_name"] = o.TargetGroup
		}
		if o.PoolLayout != "" {
			req["pool_layout"] = o.PoolLayout
		}
	}
	reply := a.mgr(req)
	if strings.HasSuffix(reply.Status(), "is not protected") {
		return NotProtectedError{reply}
	}
	return reply.NoData().End()
}

// CloneState reports progress of a clone operation.
type CloneState string

const (
	ClonePending    CloneState = "pending"
	CloneInProgress CloneState = "in-progress"
	CloneComplete   CloneState = "complete"
	CloneFailed     CloneState = "failed"
)

// CloneSource identifies the originating snapshot.
type CloneSource struct {
	Volume    string `json:"volume"`
	Group     string `json:"group"`
	SubVolume string `json:"subvolume"`
	Snapshot  string `json:"snapshot"`
}

// CloneProgressReport contains manager-formatted measurements.
type CloneProgressReport struct {
	PercentageCloned string `json:"percentage cloned"`
	AmountCloned     string `json:"amount cloned"`
	FilesCloned      string `json:"files cloned"`
}

// CloneFailure contains the reported failure code and message.
type CloneFailure struct {
	Errno  string `json:"errno"`
	ErrStr string `json:"errstr"`
}

// CloneStatus describes the state and source of an asynchronous clone.
type CloneStatus struct {
	State          CloneState          `json:"state"`
	Source         CloneSource         `json:"source"`
	ProgressReport CloneProgressReport `json:"progress_report"`
	failure        *CloneFailure
}

// GetFailure returns nil if the manager provided no failure details.
func (c *CloneStatus) GetFailure() *CloneFailure { return c.failure }

func cloneArgs(op, volume, group, name string) args {
	req := args{"prefix": "fs clone " + op, "format": "json", "vol_name": volume, "clone_name": name}
	if group != "" {
		req["group_name"] = group
	}
	return req
}

// CloneStatus reads the manager's latest clone report.
func (a *FSAdmin) CloneStatus(volume, group, name string) (*CloneStatus, error) {
	var r struct {
		Status  CloneStatus  `json:"status"`
		Failure CloneFailure `json:"failure"`
	}
	if err := a.mgr(cloneArgs("status", volume, group, name)).NoStatus().Unmarshal(&r).End(); err != nil {
		return nil, err
	}
	if r.Failure != (CloneFailure{}) {
		r.Status.failure = &r.Failure
	}
	return &r.Status, nil
}

// CancelClone stops background copying and leaves the clone in place.
func (a *FSAdmin) CancelClone(volume, group, name string) error {
	return a.mgr(cloneArgs("cancel", volume, group, name)).NoData().End()
}
