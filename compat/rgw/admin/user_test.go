package admin_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/JSYoo5B/ceph-client-go/compat/rgw/admin"
)

func TestTenantRequests(t *testing.T) {
	g := &gateway{code: 200, body: `{"user_id":"u","tenant":"t"}`}
	a := client(t, g)
	u := admin.User{ID: "u", Tenant: "t", DisplayName: "test", PlacementTags: []string{"a", "b"}}
	if _, err := a.CreateUser(t.Context(), u); err != nil {
		t.Fatal(err)
	}
	q := g.req.URL.Query()
	if q.Get("uid") != "t$u" || q.Get("tenant") != "t" || q.Get("placement-tags") != "a,b" {
		t.Fatal(q)
	}
	u.ID = "t$u"
	if err := a.CreateSubuser(t.Context(), u, admin.SubuserSpec{Name: "s", Access: admin.SubuserAccessReadWrite}); err != nil {
		t.Fatal(err)
	}
	q = g.req.URL.Query()
	if q.Get("uid") != "t$u" || q.Get("access") != "readwrite" || q.Has("tenant") {
		t.Fatal(q)
	}
	g.req = nil
	u.Tenant = "other"
	if _, err := a.GetUser(t.Context(), u); err == nil || g.req != nil {
		t.Fatal("tenant mismatch accepted")
	}
}
func TestKeyQueryErrors(t *testing.T) {
	g := &gateway{err: context.DeadlineExceeded}
	a := client(t, g)
	if _, err := a.CreateKey(t.Context(), admin.UserKeySpec{UID: "test", SecretKey: "sensitive"}); !errors.Is(err, g.err) || strings.Contains(err.Error(), "sensitive") {
		t.Fatal("unexpected request error")
	}
	g.err = nil
	g.code = 204
	if err := a.RemoveKey(t.Context(), admin.UserKeySpec{UID: "test", AccessKey: "example", SecretKey: "sensitive"}); err != nil || g.req.URL.Query().Has("secret-key") {
		t.Fatal("invalid key removal")
	}
}
