package cephfs

import (
	"errors"
	"testing"

	"github.com/JSYoo5B/ceph-client-go/compat/rados"
)

func TestCredentials(t *testing.T) {
	groups := []int{3, 4}
	p := NewUserPerm(-1, 2, groups)
	groups[0] = 7
	if p.uid != ^uint32(0) || p.gid != 2 || p.gidList[0] != 3 {
		t.Fatal(p)
	}
	p.Destroy()
	p.Destroy()
	if p.managed || p.gidList != nil {
		t.Fatal(p)
	}
}

func TestEntry(t *testing.T) {
	st := &CephStatx{Mask: StatxBasicStats | StatxVersion, Inode: 1 << 50, Version: 9}
	d := DirEntryPlus{DirEntry{st.Inode, "a", DTypeDir}, st}
	if d.Inode() != 1<<50 || d.Name() != "a" || d.DType() != 4 || d.Statx() != st || st.Mask != 0x17ff || StatxAllStats != 0x1fff {
		t.Fatal(d)
	}
	if !errors.Is(ErrNotExist, rados.ErrNotFound) || errors.Is(ErrNotImplemented, ErrOpNotSupported) {
		t.Fatal("errno mismatch")
	}
}
