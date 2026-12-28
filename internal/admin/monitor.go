// Package admin handles JSON command replies for the compatibility adapters.
package admin

import (
	"encoding/json"
)

type monitor interface {
	MonCommand([]byte) ([]byte, string, error)
}

// Query submits a monitor command expecting JSON, or an empty reply if out is nil.
func Query(m monitor, args map[string]string, out any) error {
	data, err := json.Marshal(args)
	if err != nil {
		return err
	}
	body, status, err := m.MonCommand(data)
	return decode(body, status, err, out)
}

type manager interface {
	MgrCommand([][]byte) ([]byte, string, error)
}

// Manager submits a manager request with the same reply contract as Query.
func Manager(m manager, args map[string]string, out any) error {
	data, err := json.Marshal(args)
	if err != nil {
		return err
	}
	body, status, err := m.MgrCommand([][]byte{data})
	return decode(body, status, err, out)
}

func decode(body []byte, status string, err error, out any) error {
	r := Reply(body, status, err)
	if out == nil {
		return r.NoData().End()
	}
	return r.NoStatus().Unmarshal(out).End()
}
