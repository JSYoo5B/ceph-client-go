// Package admin handles JSON command replies for the compatibility adapters.
package admin

import (
	"encoding/json"
	"errors"
	"fmt"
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
	if err != nil {
		if status != "" {
			return fmt.Errorf("%w: %q", err, status)
		}
		return err
	}
	if status != "" {
		return fmt.Errorf("response status not empty: %q", status)
	}
	if out != nil {
		return json.Unmarshal(body, out)
	}
	if len(body) != 0 {
		return errors.New("response body not empty")
	}
	return nil
}
