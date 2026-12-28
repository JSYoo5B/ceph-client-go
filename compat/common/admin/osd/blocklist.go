// Package osd manages Ceph OSD blocklist entries through the go-ceph API.
package osd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"strconv"
	"time"

	"github.com/JSYoo5B/ceph-client-go/compat/common/commands"
	"github.com/JSYoo5B/ceph-client-go/internal/errutil"
)

// Commander provides the command channels required by go-ceph OSD administration.
type Commander interface{ commands.RadosCommander }

// Admin borrows a connection for OSD administration.
type Admin struct{ conn Commander }

// NewFromConn creates an administrator over an existing connection.
func NewFromConn(conn Commander) *Admin { return &Admin{conn: conn} }

var (
	// ErrEmptyArgument indicates a missing address.
	ErrEmptyArgument = errors.New("Argument must contain at least one item")
	// ErrInvalidArgument reports an invalid address or expiry.
	ErrInvalidArgument = errutil.GetError("osd", -errutil.EINVAL)
)

// AddressEntry selects an IP address or CIDR range. Expire is in seconds.
// Zero requests the cluster default on addition. Removal ignores Expire.
type AddressEntry struct {
	Addr   string
	Expire float64
}

// Blocklist describes an existing entry and its monitor-assigned expiry.
type Blocklist struct {
	Addr  string
	Until time.Time
}

func (a *Admin) send(req any) ([]byte, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	body, status, err := a.conn.MonCommand(data)
	if err != nil && status != "" {
		return nil, fmt.Errorf("%w: %q", err, status)
	}
	return body, err
}

func (a *Admin) change(op string, entry AddressEntry) error {
	if entry.Addr == "" {
		return ErrEmptyArgument
	}
	args := map[string]any{"prefix": "osd blocklist", "addr": entry.Addr, "blocklistop": op}
	if net.ParseIP(entry.Addr) == nil {
		if _, _, err := net.ParseCIDR(entry.Addr); err != nil {
			return ErrInvalidArgument
		}
		args["range"] = "range"
	}
	if op == "add" && entry.Expire != 0 {
		if entry.Expire < 0 || math.IsNaN(entry.Expire) || math.IsInf(entry.Expire, 0) {
			return ErrInvalidArgument
		}
		// Ceph expects a floating-point JSON token even for integral seconds.
		args["expire"] = json.Number(strconv.FormatFloat(entry.Expire, 'f', 1, 64))
	}
	_, err := a.send(args)
	return err
}

// OSDBlocklistAdd asks the monitor to block an address or range.
func (a *Admin) OSDBlocklistAdd(entry AddressEntry) error { return a.change("add", entry) }

// OSDBlocklistRemove asks the monitor to remove an address or range.
func (a *Admin) OSDBlocklistRemove(entry AddressEntry) error { return a.change("rm", entry) }

type record struct {
	Addr  string `json:"addr"`
	Range string `json:"range"`
	Until string `json:"until"`
}

// OSDBlocklist returns individual entries followed by network ranges.
// It accepts both the combined object and older consecutive JSON arrays.
func (a *Admin) OSDBlocklist() (*[]Blocklist, error) {
	data, err := a.send(map[string]string{"prefix": "osd blocklist ls", "format": "json"})
	if err != nil {
		return nil, err
	}
	var reply struct {
		Addresses []record `json:"blocklist"`
		Ranges    []record `json:"range_blocklist"`
	}
	data = bytes.TrimSpace(data)
	if bytes.HasPrefix(data, []byte("[")) {
		dec := json.NewDecoder(bytes.NewReader(data))
		if err := dec.Decode(&reply.Addresses); err != nil {
			return nil, err
		}
		if err := dec.Decode(&reply.Ranges); err != nil && err != io.EOF {
			return nil, err
		}
		if err := dec.Decode(new(json.RawMessage)); err != io.EOF {
			return nil, ErrInvalidArgument
		}
	} else if err := json.Unmarshal(data, &reply); err != nil {
		return nil, err
	}
	var out []Blocklist
	for i, entries := range [][]record{reply.Addresses, reply.Ranges} {
		for _, r := range entries {
			addr := r.Addr
			if i == 1 {
				addr = r.Range
			}
			if addr == "" {
				return nil, ErrInvalidArgument
			}
			until, err := time.Parse("2006-01-02T15:04:05.000000-0700", r.Until)
			if err != nil {
				return nil, err
			}
			out = append(out, Blocklist{Addr: addr, Until: until})
		}
	}
	return &out, nil
}
