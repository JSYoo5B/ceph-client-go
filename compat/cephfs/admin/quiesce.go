package admin

import (
	"encoding/json"
	"strconv"
)

// FSQuiesceOptions selects an operation and timing parameters in seconds.
// Zero fields are omitted. Use Query to inspect existing sets.
type FSQuiesceOptions struct {
	Timeout    float64
	Expiration float64
	AwaitFor   float64
	Await      bool
	IfVersion  int
	Include    bool
	Exclude    bool
	Reset      bool
	Release    bool
	Query      bool
	All        bool
	Cancel     bool
}

// QuiesceState reports the current state and its age.
type QuiesceState struct {
	Name string  `json:"name"`
	Age  float64 `json:"age"`
}

// QuiesceInfoMember describes one member's inclusion and state.
type QuiesceInfoMember struct {
	Excluded bool         `json:"excluded"`
	State    QuiesceState `json:"state"`
}

// QuiesceInfo is the current version of a quiesce set.
type QuiesceInfo struct {
	Version    int                          `json:"version"`
	AgeRef     float64                      `json:"age_ref"`
	State      QuiesceState                 `json:"state"`
	Timeout    float64                      `json:"timeout"`
	Expiration float64                      `json:"expiration"`
	Members    map[string]QuiesceInfoMember `json:"members"`
}

// FSQuiesceInfo reports sets indexed by identifier.
type FSQuiesceInfo struct {
	Epoch      int                    `json:"epoch"`
	SetVersion int                    `json:"set_version"`
	Sets       map[string]QuiesceInfo `json:"sets"`
}

// FSQuiesce manages or queries a set of subvolumes. Quiescing can pause I/O.
// The caller must arrange release or expiration of sets it creates.
func (a *FSAdmin) FSQuiesce(volume, group string, subvolumes []string, setID string, o *FSQuiesceOptions) (*FSQuiesceInfo, error) {
	req := args{"prefix": "fs quiesce", "vol_name": volume}
	if group != "" {
		req["group_name"] = group
	}
	if len(subvolumes) > 0 {
		req["members"] = subvolumes
	}
	if setID != "" {
		req["set_id"] = setID
	}
	if o != nil {
		if o.IfVersion != 0 {
			req["if_version"] = o.IfVersion
		}
		for key, v := range map[string]float64{"timeout": o.Timeout, "expiration": o.Expiration, "await_for": o.AwaitFor} {
			if v != 0 {
				req[key] = json.Number(strconv.FormatFloat(v, 'f', 2, 64))
			}
		}
		for key, v := range map[string]bool{"include": o.Include, "exclude": o.Exclude, "reset": o.Reset, "release": o.Release, "query": o.Query, "all": o.All, "cancel": o.Cancel, "await": o.Await} {
			if v {
				req[key] = true
			}
		}
	}
	var result FSQuiesceInfo
	if err := a.mgr(req).NoStatus().Unmarshal(&result).End(); err != nil {
		return nil, err
	}
	return &result, nil
}
