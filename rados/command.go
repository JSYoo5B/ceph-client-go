package rados

import (
	"context"

	"github.com/JSYoo5B/ceph-msgr-go/ceph"
)

// MonCommand sends a command to one of the monitors. It returns the output,
// the status string and an error, all three of which can be set together.
//
// It waits without a time limit. A command whose reply was lost is not sent
// again. Its error matches messenger.OutcomeUnknownError with errors.As, and
// the monitor may have executed it.
func (c *Conn) MonCommand(args []byte) ([]byte, string, error) {
	client, err := c.connected()
	if err != nil {
		return nil, "", err
	}
	result, err := client.MonCommand(context.Background(), ceph.Command{JSON: args})
	return result.Data, result.Message, convertError(err)
}
