package rados

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/JSYoo5B/ceph-client-go/internal/config"
	"github.com/JSYoo5B/ceph-client-go/internal/errutil"
	"github.com/JSYoo5B/ceph-client-go/internal/log"
	"github.com/JSYoo5B/ceph-client-go/objecter"
	"github.com/JSYoo5B/ceph-msgr-go/ceph"
	"github.com/JSYoo5B/ceph-msgr-go/client/control"
)

// connectTimeout is the default of the Ceph option client_mount_timeout.
const connectTimeout = 300 * time.Second

type clusterSession struct {
	*control.Client
	objects *objecter.Engine
}

type session interface {
	Close() error
	PoolOp(context.Context, control.PoolOpRequest) (control.PoolOpResult, error)
	MonCommand(context.Context, ceph.Command) (ceph.Result, error)
	MgrCommand(context.Context, ceph.Command) (ceph.Result, error)
	MonTellTo(context.Context, string, ceph.Command) (ceph.Result, error)
	PingMonitor(context.Context, string) ([]byte, error)
	Snapshot() control.State
	Statfs(context.Context, *int64) (control.StatfsResult, error)
}

// Conn is a connection handle to a Ceph cluster. Its methods may be called
// from several goroutines. Call Shutdown when the handle is no longer needed.
type Conn struct {
	cluster  string
	identity string

	mu      sync.Mutex
	options map[string]string
	client  session // nil unless connected
}

// NewConn creates a new connection object for client.admin.
func NewConn() (*Conn, error) { return NewConnWithUser("admin") }

// NewConnWithUser creates a new connection object with a custom username.
// The supplied username should not include a 'client.' prefix.
func NewConnWithUser(user string) (*Conn, error) {
	return NewConnWithClusterAndUser("ceph", "client."+user)
}

// NewConnWithClusterAndUser creates a handle for a named cluster and a full
// client.<id> identity. The cluster name selects configuration defaults.
// Monitor addresses still have to be configured before Connect.
func NewConnWithClusterAndUser(clusterName string, userName string) (*Conn, error) {
	if !strings.HasPrefix(userName, "client.") || len(userName) == len("client.") {
		return nil, getError(-errutil.EINVAL)
	}
	if strings.IndexByte(clusterName, 0) >= 0 || strings.IndexByte(userName, 0) >= 0 {
		return nil, ErrNulInString
	}
	if clusterName == "" {
		clusterName = "ceph"
	}
	return &Conn{
		cluster:  clusterName,
		identity: userName,
		options:  map[string]string{"mon_host": "", "key": "", "keyring": "", "fsid": ""},
	}, nil
}

// SetConfigOption sets the value of the configuration option identified by
// the given name. It takes effect at the next Connect. The supported options
// are mon_host (v2 endpoints or address vectors), fsid (expected cluster UUID),
// key (base64 CephX secret) and keyring (one file path, used if key is empty).
func (c *Conn) SetConfigOption(option, value string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.options[option]; !ok {
		return getError(-errutil.ENOENT)
	}
	c.options[option] = value
	return nil
}

// GetConfigOption returns the configured value, including an empty default.
// Unknown options return ErrNotFound. The key option contains secret material.
func (c *Conn) GetConfigOption(name string) (value string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	value, ok := c.options[name]
	if !ok {
		return "", ErrNotFound
	}
	return value, nil
}

// Connect establishes a connection to a RADOS cluster. It returns an error,
// if any.
func (c *Conn) Connect() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.client != nil {
		return getError(-errutil.EISCONN)
	}
	monitors := config.Monitors(c.options["mon_host"])
	if len(monitors) == 0 {
		return getError(-errutil.ENOENT)
	}
	var expected ceph.FSID
	if raw := c.options["fsid"]; raw != "" {
		id, err := ceph.ParseFSID(raw)
		if err != nil {
			return &localError{-errutil.EINVAL, err}
		}
		expected = id
	}
	secret := c.options["key"]
	if path := c.options["keyring"]; secret == "" && path != "" {
		values, err := config.Read(path, c.identity, true)
		if err != nil {
			return fileError(err)
		}
		secret = values["key"]
	}
	key, err := ceph.ParseKey(secret)
	if err != nil {
		return &localError{-errutil.EINVAL, err}
	}
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	client, err := control.Dial(ctx, control.Options{
		Monitors:            monitors,
		EnableOSD:           true,
		EnableOSDCachePools: true,
		OSDProfile:          control.OSDProfileReplicatedPGReplyV8,
		ExpectedFSID:        expected,
		Identity:            c.identity,
		Key:                 key,
	})
	if err != nil {
		return convertError(err)
	}
	c.client = &clusterSession{Client: client, objects: objecter.New(client)}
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
		if err := client.Close(); err != nil {
			log.Warn.Printf("rados: failed to close control session (%T)", err)
		} else {
			log.Debug.Printf("rados: closed control session")
		}
	}
}

func (c *Conn) connected() (session, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.client == nil {
		return nil, ErrNotConnected
	}
	return c.client, nil
}
