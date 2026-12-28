package builder

import (
	"encoding/json"
	"fmt"

	"github.com/JSYoo5B/ceph-client-go/compat/common/commands"
)

const describe = `{"prefix": "get_command_descriptions"}`

func response(data []byte, status string, err error) ([]byte, error) {
	if err != nil {
		if status != "" {
			err = fmt.Errorf("%w: %q", err, status)
		}
		return nil, err
	}
	if status != "" {
		return nil, fmt.Errorf("response status not empty: %q", status)
	}
	return data, nil
}

// QueryMonJSON fetches the monitor catalog without interpreting it.
func QueryMonJSON(m commands.MonCommander) ([]byte, error) {
	return response(m.MonCommand([]byte(describe)))
}

// QueryMgrJSON fetches the active manager catalog without interpreting it.
func QueryMgrJSON(m commands.MgrCommander) ([]byte, error) {
	return response(m.MgrCommand([][]byte{[]byte(describe)}))
}

func decode(data []byte, err error) (CommandDescriptions, error) {
	var result CommandDescriptions
	if err == nil {
		err = json.Unmarshal(data, &result)
	}
	return result, err
}

// QueryMonDescriptions fetches and decodes the monitor catalog.
func QueryMonDescriptions(m commands.MonCommander) (CommandDescriptions, error) {
	return decode(QueryMonJSON(m))
}

// QueryMgrDescriptions fetches and decodes the manager catalog.
func QueryMgrDescriptions(m commands.MgrCommander) (CommandDescriptions, error) {
	return decode(QueryMgrJSON(m))
}
