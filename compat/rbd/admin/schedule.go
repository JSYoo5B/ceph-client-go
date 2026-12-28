package admin

import (
	"maps"
	"slices"

	"github.com/JSYoo5B/ceph-client-go/compat/common/commands"
	"github.com/JSYoo5B/ceph-client-go/internal/admin"
)

// Interval is a Ceph scheduling interval such as "1h".
type Interval string

// StartTime is the optional anchor for a recurring schedule.
type StartTime string

// ScheduleTime is the next execution time reported by the manager.
type ScheduleTime string

// NoInterval and NoStartTime omit their respective fields from requests.
var (
	NoInterval  Interval
	NoStartTime StartTime
)

// ScheduleTerm defines one recurrence.
type ScheduleTerm struct {
	Interval  Interval  `json:"interval"`
	StartTime StartTime `json:"start_time"`
}

// SnapshotSchedule groups recurrence terms by scope.
type SnapshotSchedule struct {
	Name        string
	LevelSpecID string
	Schedule    []ScheduleTerm
}

// ScheduledImage identifies a pending image snapshot.
type ScheduledImage struct {
	Image        string       `json:"image"`
	ScheduleTime ScheduleTime `json:"schedule_time"`
}

// MirrorSnashotScheduleAdmin retains the original go-ceph spelling.
type MirrorSnashotScheduleAdmin struct{ conn commands.MgrCommander }

// MirrorSnashotSchedule returns a mirror snapshot scheduling handle.
func (a *RBDAdmin) MirrorSnashotSchedule() *MirrorSnashotScheduleAdmin {
	return &MirrorSnashotScheduleAdmin{conn: a.conn}
}

func schedule(action string, l LevelSpec) map[string]string {
	req := request("mirror snapshot schedule " + action)
	req["level_spec"] = l.spec
	return req
}

func (a *MirrorSnashotScheduleAdmin) change(op string, l LevelSpec, i Interval, s StartTime) error {
	args := schedule(op, l)
	if i != NoInterval {
		args["interval"] = string(i)
	}
	if s != NoStartTime {
		args["start_time"] = string(s)
	}
	return admin.Manager(a.conn, args, nil)
}

// Add creates a recurring snapshot at the selected scope.
func (a *MirrorSnashotScheduleAdmin) Add(l LevelSpec, i Interval, s StartTime) error {
	return a.change("add", l, i, s)
}

// Remove deletes matching terms. Omitting both selectors removes the entire scope's schedule.
func (a *MirrorSnashotScheduleAdmin) Remove(l LevelSpec, i Interval, s StartTime) error {
	return a.change("remove", l, i, s)
}

// List returns schedules ordered by level ID.
func (a *MirrorSnashotScheduleAdmin) List(l LevelSpec) ([]SnapshotSchedule, error) {
	var entries map[string]struct {
		Name     string         `json:"name"`
		Schedule []ScheduleTerm `json:"schedule"`
	}
	if err := admin.Manager(a.conn, schedule("list", l), &entries); err != nil {
		return nil, err
	}
	var result []SnapshotSchedule
	for _, id := range slices.Sorted(maps.Keys(entries)) {
		entry := entries[id]
		result = append(result, SnapshotSchedule{Name: entry.Name, LevelSpecID: id, Schedule: entry.Schedule})
	}
	return result, nil
}

// Status reports images awaiting their next scheduled snapshot.
func (a *MirrorSnashotScheduleAdmin) Status(l LevelSpec) ([]ScheduledImage, error) {
	var result struct {
		Images []ScheduledImage `json:"scheduled_images"`
	}
	if err := admin.Manager(a.conn, schedule("status", l), &result); err != nil {
		return nil, err
	}
	return result.Images, nil
}
