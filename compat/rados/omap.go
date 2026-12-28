package rados

import (
	"slices"
	"strings"

	"github.com/JSYoo5B/ceph-client-go/internal/errutil"
	cephosd "github.com/JSYoo5B/ceph-msgr-go/ceph/osd"
	"github.com/JSYoo5B/ceph-msgr-go/client/osd"
	"github.com/JSYoo5B/ceph-msgr-go/wire"
)

// OmapListFunc receives one entry in ascending key order.
type OmapListFunc func(key string, value []byte)

// SetOmap stores key/value pairs in a single object mutation.
func (io *IOContext) SetOmap(oid string, pairs map[string][]byte) error {
	entries := make([]cephosd.OmapEntry, 0, len(pairs))
	for k, v := range pairs {
		entries = append(entries, cephosd.OmapEntry{Key: k, Value: v})
	}
	_, err := io.submit(oid, osd.Operation{Code: osd.SetOmapValues, Omap: cephosd.OmapInput{Entries: entries}})
	return err
}

// RmOmapKeys removes a set of keys, ignoring duplicates.
func (io *IOContext) RmOmapKeys(oid string, keys []string) error {
	keys = slices.Clone(keys)
	slices.Sort(keys)
	_, err := io.submit(oid, osd.Operation{Code: osd.RemoveOmapKeys, Omap: cephosd.OmapInput{Keys: slices.Compact(keys)}})
	return err
}

// CleanOmap clears the object's OMAP header and entries.
func (io *IOContext) CleanOmap(oid string) error {
	_, err := io.submit(oid, osd.Operation{Code: osd.ClearOmap})
	return err
}

func decodePage(data []byte, after, prefix string, limit uint64) ([]cephosd.OmapEntry, bool, error) {
	d := wire.NewDecoder(data)
	count := d.Count(9, wire.DefaultLimit/9)
	if uint64(count) > limit {
		return nil, false, getError(-errutil.EIO)
	}
	entries := make([]cephosd.OmapEntry, 0, min(count, 256))
	for range count {
		k, v := string(d.Bytes()), d.Bytes()
		if k <= after || !strings.HasPrefix(k, prefix) {
			return nil, false, getError(-errutil.EIO)
		}
		entries = append(entries, cephosd.OmapEntry{Key: k, Value: v[:len(v):len(v)]})
		after = k
	}
	more := d.Bool()
	if err := d.Done(); err != nil {
		return nil, false, &localError{-errutil.EIO, err}
	}
	if count == 0 && more && limit > 0 {
		return nil, false, getError(-errutil.EIO)
	}
	return entries, more, nil
}

func (io *IOContext) page(oid, after, prefix string, limit int64, fn OmapListFunc) (bool, error) {
	if fn == nil {
		return false, getError(-errutil.EINVAL)
	}
	in := cephosd.OmapInput{StartAfter: after, Prefix: prefix, MaxEntries: uint64(limit), MaxOutputBytes: wire.DefaultLimit / 2}
	data, err := io.submit(oid, osd.Operation{Code: osd.GetOmapValues, Omap: in})
	if err != nil {
		return false, err
	}
	entries, more, err := decodePage(data, after, prefix, in.MaxEntries)
	if err != nil {
		return false, err
	}
	for _, e := range entries {
		fn(e.Key, e.Value)
	}
	return more, nil
}

// ListOmapValues visits a single page strictly after startAfter.
func (io *IOContext) ListOmapValues(oid, startAfter, filterPrefix string, maxReturn int64, listFn OmapListFunc) error {
	_, err := io.page(oid, startAfter, filterPrefix, maxReturn, listFn)
	return err
}

// GetOmapValues returns one page. The server may return fewer entries than requested.
func (io *IOContext) GetOmapValues(oid, startAfter, filterPrefix string, maxReturn int64) (map[string][]byte, error) {
	out := map[string][]byte{}
	err := io.ListOmapValues(oid, startAfter, filterPrefix, maxReturn, func(k string, v []byte) { out[k] = v })
	return out, err
}

// GetAllOmapValues collects pages and returns entries already collected on error.
// Changes made between pages can be visible.
func (io *IOContext) GetAllOmapValues(oid, startAfter, filterPrefix string, iteratorSize int64) (map[string][]byte, error) {
	out := map[string][]byte{}
	for {
		more, err := io.page(oid, startAfter, filterPrefix, iteratorSize, func(k string, v []byte) { out[k] = v; startAfter = k })
		if err != nil || !more || iteratorSize == 0 {
			return out, err
		}
	}
}
