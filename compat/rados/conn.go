package rados

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/JSYoo5B/ceph-client-go/internal/errutil"
	"github.com/JSYoo5B/ceph-msgr-go/ceph"
	"github.com/JSYoo5B/ceph-msgr-go/client/control"
)

// connectTimeout is the default of the Ceph option client_mount_timeout.
const connectTimeout = 300 * time.Second

// Conn is a connection handle to a Ceph cluster. Its methods may be called
// from several goroutines. Call Shutdown when the handle is no longer needed.
type Conn struct {
	identity string

	mu      sync.Mutex
	options map[string]string
	client  *control.Client // nil unless connected
}

// NewConn creates a new connection object for client.admin.
func NewConn() (*Conn, error) { return NewConnWithUser("admin") }

// NewConnWithUser creates a new connection object with a custom username.
// The supplied username should not include a 'client.' prefix.
func NewConnWithUser(user string) (*Conn, error) {
	return &Conn{
		identity: "client." + user,
		options:  map[string]string{"mon_host": "", "key": ""},
	}, nil
}

// SetConfigOption sets the value of the configuration option identified by
// the given name. It takes effect at the next Connect. The supported options
// are mon_host, a comma-separated list of msgr2 host:port addresses, and key,
// the base64 CephX secret. Any other name fails, so a setting that would have
// no effect is not accepted silently.
func (c *Conn) SetConfigOption(option, value string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.options[option]; !ok {
		return getError(-errutil.ENOENT)
	}
	c.options[option] = value
	return nil
}

// Connect establishes a connection to a RADOS cluster. It returns an error,
// if any.
func (c *Conn) Connect() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.client != nil {
		return getError(-errutil.EISCONN)
	}
	var monitors []string
	for _, m := range strings.Split(c.options["mon_host"], ",") {
		if m = strings.TrimSpace(m); m != "" {
			monitors = append(monitors, m)
		}
	}
	if len(monitors) == 0 {
		return getError(-errutil.ENOENT)
	}
	key, err := ceph.ParseKey(c.options["key"])
	if err != nil {
		return &localError{-errutil.EINVAL, err}
	}
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	client, err := control.Dial(ctx, control.Options{
		Monitors: monitors,
		Identity: c.identity,
		Key:      key,
	})
	if err != nil {
		return convertError(err)
	}
	c.client = client
	return nil
}

// Shutdown disconnects from the cluster. Calling it again, or before Connect,
// has no effect.
func (c *Conn) Shutdown() {
	c.mu.Lock()
	client := c.client
	c.client = nil
	c.mu.Unlock()
	if client != nil {
		_ = client.Close()
	}
}

func (c *Conn) connected() (*control.Client, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.client == nil {
		return nil, ErrNotConnected
	}
	return c.client, nil
}
