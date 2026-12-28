package rados

import (
	"strings"

	"github.com/JSYoo5B/ceph-client-go/internal/errutil"
	"github.com/JSYoo5B/ceph-msgr-go/client/osd"
	"github.com/JSYoo5B/ceph-msgr-go/wire"
)

func (io *IOContext) xattr(oid, name string, code osd.Opcode, data []byte) ([]byte, error) {
	if strings.IndexByte(name, 0) >= 0 {
		return nil, ErrNulInString
	}
	if name == "" && code != osd.GetXattrs {
		return nil, getError(-errutil.EINVAL)
	}
	input := osd.XattrInput{Name: name}
	if code == osd.GetXattr || code == osd.GetXattrs {
		// The OSD sends the entire result even for a short caller buffer.
		input.MaxOutputBytes = wire.DefaultLimit / 2
	}
	return io.submit(oid, osd.Operation{Code: code, Xattr: input, Data: data})
}

// SetXattr stores a binary value. An empty value leaves the attribute present.
func (io *IOContext) SetXattr(object, name string, data []byte) error {
	_, err := io.xattr(object, name, osd.SetXattr, data)
	return err
}

// GetXattr copies a complete attribute, returning ERANGE if data is too small.
func (io *IOContext) GetXattr(object, name string, data []byte) (int, error) {
	b, err := io.xattr(object, name, osd.GetXattr, nil)
	if err != nil {
		return 0, err
	}
	if len(b) > len(data) {
		return 0, getError(-errutil.ERANGE)
	}
	return copy(data, b), nil
}

// RmXattr removes a named extended attribute.
func (io *IOContext) RmXattr(oid, name string) error {
	_, err := io.xattr(oid, name, osd.RemoveXattr, nil)
	return err
}

// ListXattrs returns the object's extended attributes and their binary values.
func (io *IOContext) ListXattrs(oid string) (map[string][]byte, error) {
	b, err := io.xattr(oid, "", osd.GetXattrs, nil)
	if err != nil {
		return nil, err
	}
	return decodeAttrs(b)
}

func decodeAttrs(b []byte) (map[string][]byte, error) {
	d := wire.NewDecoder(b)
	count := d.Count(9, wire.DefaultLimit/9)
	attrs := make(map[string][]byte)
	var prev string
	for range count {
		name := string(d.Bytes())
		value := d.Bytes()
		if name <= prev {
			return nil, getError(-errutil.EIO)
		}
		attrs[name] = value[:len(value):len(value)]
		prev = name
	}
	if err := d.Done(); err != nil {
		return nil, &localError{-errutil.EIO, err}
	}
	return attrs, nil
}
