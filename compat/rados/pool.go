package rados

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/JSYoo5B/ceph-client-go/internal/errutil"
	"github.com/JSYoo5B/ceph-msgr-go/ceph"
)

type poolEntry struct {
	ID   *int64 `json:"poolnum"`
	Name string `json:"poolname"`
}

func (c *Conn) pools(ctx context.Context) ([]poolEntry, error) {
	client, err := c.connected()
	if err != nil {
		return nil, err
	}
	return fetchPools(ctx, client)
}

func fetchPools(ctx context.Context, client session) ([]poolEntry, error) {
	result, err := client.MonCommand(ctx, ceph.Command{JSON: []byte(`{"prefix":"osd lspools","format":"json"}`)})
	if err != nil {
		return nil, convertError(err)
	}
	var entries []poolEntry
	if err := json.Unmarshal(result.Data, &entries); err != nil {
		return nil, &localError{-errutil.EIO, err}
	}
	invalid := &localError{-errutil.EIO, errors.New("invalid monitor pool catalog")}
	if entries == nil {
		return nil, invalid
	}
	ids := make(map[int64]bool, len(entries))
	names := make(map[string]bool, len(entries))
	for _, p := range entries {
		if p.ID == nil || *p.ID < 0 || p.Name == "" || ids[*p.ID] || names[p.Name] {
			return nil, invalid
		}
		ids[*p.ID] = true
		names[p.Name] = true
	}
	return entries, nil
}

// ListPools returns pool names in monitor order. Each call sends osd lspools
// and requires permission to run that command. No local map is cached.
func (c *Conn) ListPools() ([]string, error) {
	entries, err := c.pools(context.Background())
	if err != nil {
		return nil, err
	}
	names := make([]string, len(entries))
	for i, p := range entries {
		names[i] = p.Name
	}
	return names, nil
}

// GetPoolByName looks up a pool ID with the same monitor request as ListPools.
// A missing pool returns ErrNotFound.
func (c *Conn) GetPoolByName(name string) (int64, error) {
	entries, err := c.pools(context.Background())
	if err != nil {
		return 0, err
	}
	for _, p := range entries {
		if p.Name == name {
			return *p.ID, nil
		}
	}
	return 0, ErrNotFound
}

// GetPoolByID looks up a name with the same monitor request as ListPools.
// A missing pool returns ErrNotFound.
func (c *Conn) GetPoolByID(id int64) (string, error) {
	entries, err := c.pools(context.Background())
	if err != nil {
		return "", err
	}
	for _, p := range entries {
		if *p.ID == id {
			return p.Name, nil
		}
	}
	return "", ErrNotFound
}
