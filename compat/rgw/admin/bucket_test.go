package admin_test

import (
	"testing"

	"github.com/JSYoo5B/ceph-client-go/compat/rgw/admin"
)

func TestQuotaTargets(t *testing.T) {
	g := &gateway{code: 200}
	a := client(t, g)
	zero := int64(0)
	s := admin.QuotaSpec{Bucket: "t/b", MaxObjects: &zero}
	if err := a.SetIndividualBucketQuota(t.Context(), s); err != nil {
		t.Fatal(err)
	}
	q := g.req.URL.Query()
	if !q.Has("uid") || q.Get("uid") != "" || q.Get("bucket") != "t/b" || !q.Has("quota") || q.Get("max-objects") != "0" || q.Has("enabled") {
		t.Fatal(q)
	}
	s.UID = "u"
	if err := a.SetBucketQuota(t.Context(), s); err != nil {
		t.Fatal(err)
	}
	q = g.req.URL.Query()
	if q.Get("quota-type") != "bucket" || q.Has("bucket") || g.req.URL.Path != "/proxy/admin/user" {
		t.Fatal(q)
	}
	g.body = `{"enabled":false,"max_objects":0}`
	got, err := a.GetUserQuota(t.Context(), s)
	if err != nil || got.Enabled == nil || *got.Enabled || g.req.URL.Query().Has("max-objects") {
		t.Fatal(err)
	}
}

func TestBucketOperations(t *testing.T) {
	g := &gateway{code: 200, body: `{"bucket_ratelimit":{"max_read_ops":42}}`}
	a := client(t, g)
	l, err := a.GetIndividualBucketRateLimit(t.Context(), "bucket")
	if err != nil || l.Bucket != "bucket" || *l.MaxReadOps != 42 || g.req.URL.Query().Get("ratelimit-scope") != "bucket" {
		t.Fatal(err)
	}
	g.body = `{"invalid_multipart_entries":["example"]}`
	r, err := a.CheckBucketIndex(t.Context(), admin.CheckBucketIndexRequest{Bucket: "bucket"})
	if err != nil || len(r.InvalidMultipartEntries) != 1 || g.req.URL.Query().Get("fix") != "false" {
		t.Fatal(err)
	}
	link := admin.BucketLinkInput{UID: "u", Bucket: "b", BucketID: "id", NewBucketName: "new"}
	if err := a.UnlinkBucket(t.Context(), link); err != nil || g.req.URL.Query().Has("new-bucket-name") {
		t.Fatal(err)
	}
	if err := a.LinkBucket(t.Context(), link); err != nil || g.req.URL.Query().Get("new-bucket-name") != "new" {
		t.Fatal(err)
	}
}
