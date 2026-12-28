package cephfs

// UserPerm holds CephFS user and group credentials.
type UserPerm struct {
	managed  bool
	uid, gid uint32
	gidList  []uint32
}

// NewUserPerm copies the supplementary group list and converts all IDs to
// the 32-bit unsigned representation used by CephFS.
func NewUserPerm(uid, gid int, gidlist []int) *UserPerm {
	p := &UserPerm{managed: true, uid: uint32(uid), gid: uint32(gid), gidList: make([]uint32, len(gidlist))}
	for i, g := range gidlist {
		p.gidList[i] = uint32(g)
	}
	return p
}

// Destroy releases the credentials. Repeated calls are safe.
func (p *UserPerm) Destroy() {
	if p.managed {
		*p = UserPerm{}
	}
}
