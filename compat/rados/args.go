package rados

import (
	"maps"
	"os"
	"strings"

	"github.com/JSYoo5B/ceph-client-go/internal/errutil"
)

// ParseConfigArgv applies connection options after the program name in argv[0].
// An empty argv returns ErrEmptyArgument. See ParseCmdLineArgs for supported flags.
func (c *Conn) ParseConfigArgv(argv []string) error {
	if len(argv) == 0 {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.options == nil {
			return ErrNotConnected
		}
		return ErrEmptyArgument
	}
	return c.ParseCmdLineArgs(argv[1:])
}

// ParseCmdLineArgs accepts --mon-host (also -m), --key and other options
// supported by SetConfigOption. Long names accept hyphens or underscores and
// values may follow '=' or occupy the next argument. Unknown flags are rejected.
// A failed parse leaves the configuration unchanged.
func (c *Conn) ParseCmdLineArgs(args []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.options == nil {
		return ErrNotConnected
	}
	pending := make(map[string]string)
	for i := 0; i < len(args); i++ {
		if args[i] == "--" {
			break
		}
		name, value, hasValue := strings.Cut(args[i], "=")
		switch {
		case name == "-m":
			name = "mon_host"
		case strings.HasPrefix(name, "--"):
			name = strings.ReplaceAll(name[2:], "-", "_")
		default:
			return getError(-errutil.EINVAL)
		}
		if _, ok := c.options[name]; !ok {
			return ErrNotFound
		}
		if !hasValue {
			i++
			if i == len(args) || strings.HasPrefix(args[i], "--") || args[i] == "-m" {
				return getError(-errutil.EINVAL)
			}
			value = args[i]
		}
		if strings.IndexByte(value, 0) >= 0 {
			return ErrNulInString
		}
		pending[name] = value
	}
	maps.Copy(c.options, pending)
	return nil
}

// ParseDefaultConfigEnv applies whitespace-separated options from CEPH_ARGS.
// It performs no shell evaluation or quote expansion.
func (c *Conn) ParseDefaultConfigEnv() error {
	return c.ParseCmdLineArgs(strings.Fields(os.Getenv("CEPH_ARGS")))
}
