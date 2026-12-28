package smb_test

import (
	"encoding/json"
	"testing"

	"github.com/JSYoo5B/ceph-client-go/compat/common/admin/smb"
)

func TestLinkedResources(t *testing.T) {
	c := smb.NewUserCluster("files").SetPlacement(smb.SimplePlacement(2, "storage"))
	u := smb.NewLinkedUsersAndGroups(c).SetValues([]smb.UserInfo{{Name: "reader"}}, nil)
	s := smb.NewShare("files", "public").SetCephFS("fs", "", "", "/public")
	if err := smb.ValidateResources([]smb.Resource{c, u, s}); err != nil {
		t.Fatal(err)
	}
	if c.UserGroupSettings[0].Ref != u.UsersGroupsID || u.LinkedToCluster != "files" || s.Identity().String() != "ceph.smb.share.files.public" {
		t.Fatal("bad resource references")
	}
	c.BindAddrs = []smb.BindAddress{smb.NewNetworkBindAddress("192.0.2.0/24")}
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var v smb.Cluster
	if err := json.Unmarshal(data, &v); err != nil || v.BindAddrs[0].String() != "network:192.0.2.0/24" {
		t.Fatal("binding round trip", err)
	}
	c.RemoteControl = &smb.RemoteControl{Cert: &smb.TLSCredentialSource{Ref: "test"}}
	if c.Validate() == nil {
		t.Fatal("incomplete TLS settings accepted")
	}
	if err := smb.ValidateResources([]smb.Resource{smb.NewClusterToRemove("files"), smb.NewShareToRemove("files", "public"), smb.NewTLSCredentialToRemove("test")}); err != nil {
		t.Fatal(err)
	}
}
