// Package cephfs provides go-ceph compatible filesystem metadata and credentials.
// Mounts and file I/O are not yet available.
package cephfs

// Timespec stores a timestamp in seconds and nanoseconds.
type Timespec struct{ Sec, Nsec int64 }

// Inode identifies a file within a filesystem.
type Inode uint64

// StatxMask selects Ceph extended attributes and identifies populated fields.
type StatxMask uint32

// Ceph statx bits from ceph_ll_client.h. Basic stats include gid and ctime.
const (
	StatxMode       StatxMask = 0x001
	StatxNlink      StatxMask = 0x002
	StatxUid        StatxMask = 0x004
	StatxRdev       StatxMask = 0x010
	StatxAtime      StatxMask = 0x020
	StatxMtime      StatxMask = 0x040
	StatxIno        StatxMask = 0x100
	StatxSize       StatxMask = 0x200
	StatxBlocks     StatxMask = 0x400
	StatxBasicStats StatxMask = 0x7ff
	StatxBtime      StatxMask = 0x800
	StatxVersion    StatxMask = 0x1000
	StatxAllStats             = StatxBasicStats | StatxBtime | StatxVersion
)

// AtFlags controls path traversal and attribute synchronization.
type AtFlags uint

// Linux path lookup flags used by libcephfs.
const (
	AtStatxDontSync   AtFlags = 0x4000
	AtSymlinkNofollow AtFlags = 0x100
	// Deprecated: use AtStatxDontSync.
	AtNoAttrSync = AtStatxDontSync
)

// CephStatx describes a single inode. Check Mask before using a field.
type CephStatx struct {
	Mask                       StatxMask
	Blksize, Nlink, Uid, Gid   uint32
	Mode                       uint16
	Inode                      Inode
	Size, Blocks, Dev, Rdev    uint64
	Atime, Ctime, Mtime, Btime Timespec
	Version                    uint64
}

// CephStatVFS holds filesystem capacity, inode counts and mount information.
type CephStatVFS struct {
	Bsize, Frsize                               int64
	Blocks, Bfree, Bavail, Files, Ffree, Favail uint64
	Fsid, Flag, Namemax                         int64
}

// DType identifies the kind of file in a directory entry.
type DType uint8

// Directory file types follow Linux dirent values.
const (
	DTypeUnknown DType = 0
	DTypeFIFO    DType = 1
	DTypeChr     DType = 2
	DTypeDir     DType = 4
	DTypeBlk     DType = 6
	DTypeReg     DType = 8
	DTypeLnk     DType = 10
	DTypeSock    DType = 12
)

// DirEntry identifies one name in a directory.
type DirEntry struct {
	inode Inode
	name  string
	dtype DType
}

// Name returns the base name.
func (d *DirEntry) Name() string { return d.name }

// Inode returns the entry's inode number.
func (d *DirEntry) Inode() Inode { return d.inode }

// DType returns the file type, possibly DTypeUnknown.
func (d *DirEntry) DType() DType { return d.dtype }

// DirEntryPlus pairs a directory entry with extended metadata.
type DirEntryPlus struct {
	DirEntry
	statx *CephStatx
}

// Statx returns the entry's extended metadata.
func (d *DirEntryPlus) Statx() *CephStatx { return d.statx }
