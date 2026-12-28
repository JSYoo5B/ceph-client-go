package integration_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	admin "github.com/JSYoo5B/ceph-client-go/compat/rgw/admin"
	"github.com/JSYoo5B/ceph-testcontainers-go/ceph"
	"github.com/JSYoo5B/ceph-testcontainers-go/rgw"
)

func TestGateway(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	cluster, err := ceph.Run(ctx, "quay.io/ceph/ceph:v20.2.4", ceph.WithClusterConfig(ceph.ClusterConfig{}.WithOSDCount(1)), rgw.WithGateways(rgw.Config{Name: "s3"}))
	if cluster != nil {
		defer func() {
			stop, end := context.WithTimeout(context.Background(), time.Minute)
			defer end()
			if err := cluster.Terminate(stop); err != nil {
				t.Error(err)
			}
		}()
	}
	check(t, err)
	gateways, err := rgw.Gateways(ctx, cluster)
	check(t, err)
	g := gateways[0]
	endpoint, err := g.S3Endpoint(ctx)
	check(t, err)
	newAPI := func(caps string) *admin.API {
		t.Helper()
		u, err := g.CreateUser(ctx, rgw.UserConfig{AdminCaps: caps})
		check(t, err)
		access, secret, err := u.CreationKey().Credentials()
		check(t, err)
		api, err := admin.New(endpoint, access, secret, nil)
		check(t, err)
		return api
	}
	api := newAPI("users=*")
	reader := newAPI("users=read")
	user := admin.User{ID: "compat-test", DisplayName: "Original"}
	_, err = api.CreateUser(ctx, user)
	check(t, err)
	observe := func(want string) {
		t.Helper()
		data, err := g.Admin(ctx, "user", "info", "--uid", user.ID, "--format", "json")
		check(t, err)
		var info struct {
			DisplayName string `json:"display_name"`
		}
		check(t, json.Unmarshal(data, &info))
		if info.DisplayName != want {
			t.Fatalf("native display name %q, want %q", info.DisplayName, want)
		}
	}
	observe("Original")
	if _, err := reader.GetUser(ctx, admin.User{ID: user.ID}); err != nil {
		t.Fatal(err)
	}
	user.DisplayName = "Changed"
	if _, err := reader.ModifyUser(ctx, user); !errors.Is(err, admin.ErrAccessDenied) {
		t.Fatalf("read-only update: %v", err)
	}
	observe("Original")
	_, err = api.ModifyUser(ctx, user)
	check(t, err)
	observe("Changed")
	enabled := true
	limit := int64(10)
	q := admin.QuotaSpec{UID: user.ID, Enabled: &enabled, MaxObjects: &limit}
	check(t, api.SetUserQuota(ctx, q))
	got, err := reader.GetUserQuota(ctx, q)
	check(t, err)
	if got.MaxObjects == nil || *got.MaxObjects != limit || got.Enabled == nil || !*got.Enabled {
		t.Fatal("user quota mismatch")
	}
	check(t, api.RemoveUser(ctx, user))
	if _, err := reader.GetUser(ctx, user); !errors.Is(err, admin.ErrNoSuchUser) {
		t.Fatalf("deleted user lookup: %v", err)
	}
}
