package rbd

import (
	"errors"
	"testing"

	"github.com/JSYoo5B/ceph-client-go/compat/rados"
)

func TestRBDMissing(t *testing.T) {
	o := NewRbdImageOptions()
	defer o.Destroy()
	_, err := o.GetUint64(ImageOptionOrder)
	var coded interface{ ErrorCode() int }
	if !errors.Is(err, ErrNotExist) || !errors.Is(err, rados.ErrNotFound) || !errors.As(err, &coded) || coded.ErrorCode() != -2 {
		t.Fatal(err)
	}
	if RbdErrorNotFound != ErrNotFound || RbdErrorImageNotOpen != ErrImageNotOpen || errors.Is(ErrExist, ErrNotExist) {
		t.Fatal("unexpected sentinel identity")
	}
}
