// Package commands defines the go-ceph command interfaces used by administration clients.
package commands

// MonCommander submits JSON to a monitor.
type MonCommander interface {
	MonCommand([]byte) ([]byte, string, error)
}

// MonBufferCommander submits JSON with a separate binary payload.
type MonBufferCommander interface {
	MonCommandWithInputBuffer([]byte, []byte) ([]byte, string, error)
}

// MgrCommander submits command fragments to the active manager.
type MgrCommander interface {
	MgrCommand([][]byte) ([]byte, string, error)
}

// MgrBufferCommander sends a manager command with a binary payload.
type MgrBufferCommander interface {
	MgrCommandWithInputBuffer([][]byte, []byte) ([]byte, string, error)
}

// RadosCommander supports monitor and manager commands.
type RadosCommander interface {
	MonCommander
	MgrCommander
}

// RadosBufferCommander also supports input buffers on both channels.
type RadosBufferCommander interface {
	RadosCommander
	MonBufferCommander
	MgrBufferCommander
}
