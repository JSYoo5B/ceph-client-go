package rados

import (
	"bytes"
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
	return c.MonCommandWithInputBuffer(args, nil)
}

// MonCommandWithInputBuffer sends args and a separate binary payload.
// The same reply and retry rules as MonCommand apply.
func (c *Conn) MonCommandWithInputBuffer(args, inputBuffer []byte) ([]byte, string, error) {
	client, err := c.connected()
	if err != nil {
		return nil, "", err
	}
	return commandReply(client.MonCommand(context.Background(), ceph.Command{JSON: args, Input: inputBuffer}))
}

func commandReply(result ceph.Result, err error) ([]byte, string, error) {
	return result.Data, result.Message, convertError(err)
}

// MgrCommand sends one JSON command to the active manager. Fragments are
// concatenated in order. It can wait for an active manager until Shutdown.
func (c *Conn) MgrCommand(args [][]byte) ([]byte, string, error) {
	return c.MgrCommandWithInputBuffer(args, nil)
}

// MgrCommandWithInputBuffer adds binary input to MgrCommand. As with
// MonCommand, check the result before retrying an uncertain operation.
func (c *Conn) MgrCommandWithInputBuffer(args [][]byte, inputBuffer []byte) ([]byte, string, error) {
	client, err := c.connected()
	if err != nil {
		return nil, "", err
	}
	return commandReply(client.MgrCommand(context.Background(), ceph.Command{JSON: bytes.Join(args, nil), Input: inputBuffer}))
}

// MonCommandTarget sends a daemon-local command to an exact bare monitor
// name. Numeric rank lookup and wildcard expansion are unsupported.
func (c *Conn) MonCommandTarget(name string, args [][]byte) ([]byte, string, error) {
	return c.MonCommandTargetWithInputBuffer(name, args, nil)
}

// MonCommandTargetWithInputBuffer adds binary input to MonCommandTarget.
// A lost reply may mean the monitor has already executed the command.
func (c *Conn) MonCommandTargetWithInputBuffer(name string, args [][]byte, inputBuffer []byte) ([]byte, string, error) {
	client, err := c.connected()
	if err != nil {
		return nil, "", err
	}
	return commandReply(client.MonTellTo(context.Background(), name, ceph.Command{JSON: bytes.Join(args, nil), Input: inputBuffer}))
}

// PingMonitor returns the raw ping response from a named monitor.
// This implementation requires an established connection.
func (c *Conn) PingMonitor(id string) (string, error) {
	client, err := c.connected()
	if err != nil {
		return "", err
	}
	data, err := client.PingMonitor(context.Background(), id)
	if err != nil {
		return "", convertError(err)
	}
	return string(data), nil
}
