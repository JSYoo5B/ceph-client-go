package admin_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/JSYoo5B/ceph-client-go/compat/rgw/admin"
)

type gateway struct {
	req  *http.Request
	code int
	body string
	err  error
}

func (g *gateway) Do(req *http.Request) (*http.Response, error) {
	g.req = req
	if g.err != nil {
		return nil, &url.Error{Op: req.Method, URL: req.URL.String(), Err: g.err}
	}
	return &http.Response{StatusCode: g.code, Body: io.NopCloser(strings.NewReader(g.body))}, nil
}
func client(t *testing.T, g *gateway) *admin.API {
	t.Helper()
	a, err := admin.New("https://example.invalid/proxy/", "test", "sample", g)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestSignedRequests(t *testing.T) {
	g := &gateway{code: 200, body: `{"info":{"storage_backends":[{"name":"local"}]}}`}
	a := client(t, g)
	info, err := a.GetInfo(t.Context())
	if err != nil || info.InfoSpec.StorageBackends[0].Name != "local" || g.req.URL.Path != "/proxy/admin/info" || g.req.Context() != t.Context() {
		t.Fatal(err)
	}
	if !strings.Contains(g.req.Header.Get("Authorization"), "/default/s3/aws4_request") {
		t.Fatal("missing signature scope")
	}
	g.code = 403
	g.body = `{"Code":"AccessDenied","RequestId":"test"}`
	if _, err := a.GetAccount(t.Context(), "id"); !errors.Is(err, admin.ErrAccessDenied) {
		t.Fatal(err)
	}
	g.body = "not json"
	if _, err := a.GetInfo(t.Context()); err == nil {
		t.Fatal("unparseable denial accepted")
	}
	g.req = nil
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := a.GetInfo(ctx); !errors.Is(err, context.Canceled) || g.req != nil {
		t.Fatal(err)
	}
}
func TestAccountLimits(t *testing.T) {
	g := &gateway{code: 200, body: `{"id":"acct"}`}
	a := client(t, g)
	zero := int64(0)
	account, err := a.CreateAccount(t.Context(), admin.Account{Name: "a + b", MaxUsers: &zero})
	if err != nil || account.ID != "acct" || g.req.Method != "POST" || g.req.URL.Query().Get("name") != "a + b" || g.req.URL.Query().Get("max-users") != "0" {
		t.Fatal(err)
	}
	off := false
	if err := a.SetAccountQuota(t.Context(), admin.AccountQuotaSpec{ID: "acct", QuotaType: admin.AccountQuotaTypeBucket, Enabled: &off}); err != nil {
		t.Fatal(err)
	}
	q := g.req.URL.Query()
	if !q.Has("quota") || q.Get("enabled") != "false" || q.Has("max-size") {
		t.Fatal(q)
	}
	g.req = nil
	if err := a.DeleteAccount(t.Context(), ""); err != admin.ErrInvalidArgument || g.req != nil {
		t.Fatal(err)
	}
}

func TestRelativeEndpointForCustomClient(t *testing.T) {
	g := &gateway{code: 200, body: "{}"}
	a, err := admin.New("127.0.0.1", "example", "sample", g)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.GetInfo(t.Context()); err != nil || g.req.URL.Path != "127.0.0.1/admin/info" {
		t.Fatal(err)
	}
}
