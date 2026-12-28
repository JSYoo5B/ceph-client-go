package rados

import (
	"errors"
	"maps"
	"os"
	"path/filepath"

	"github.com/JSYoo5B/ceph-client-go/internal/config"
	"github.com/JSYoo5B/ceph-client-go/internal/errutil"
)

func fileError(err error) error {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return ErrNotFound
	case errors.Is(err, os.ErrPermission):
		return &localError{-13, err}
	case errors.Is(err, config.ErrSyntax):
		return &localError{-errutil.EINVAL, err}
	default:
		return &localError{-errutil.EIO, err}
	}
}

// ReadConfigFile loads mon_host, fsid, key and keyring from a single file.
// The exact client section overrides [client], which overrides [global].
// Unknown settings in these sections, includes and substitutions are rejected.
// A failed read does not change the configuration.
func (c *Conn) ReadConfigFile(path string) error {
	values, err := config.Read(path, c.identity, false)
	if err != nil {
		return fileError(err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.options == nil {
		return ErrNotConnected
	}
	maps.Copy(c.options, values)
	return nil
}

// ReadDefaultConfigFile uses CEPH_CONF when set to a single path. Otherwise
// it searches /etc/ceph/<cluster>.conf, ~/.ceph/config and ./<cluster>.conf.
func (c *Conn) ReadDefaultConfigFile() error {
	if path := os.Getenv("CEPH_CONF"); path != "" {
		return c.ReadConfigFile(path)
	}
	if filepath.Base(c.cluster) != c.cluster {
		return getError(-errutil.EINVAL)
	}
	file := c.cluster + ".conf"
	paths := []string{filepath.Join("/etc/ceph", file)}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".ceph", "config"))
	}
	for _, path := range append(paths, file) {
		if err := c.ReadConfigFile(path); err != ErrNotFound {
			return err
		}
	}
	return ErrNotFound
}
