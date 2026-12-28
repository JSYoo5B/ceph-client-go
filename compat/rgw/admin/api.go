// Package admin provides the go-ceph RGW Admin Ops API over signed HTTP.
// Use a trusted HTTPS endpoint. Some RGW operations send sensitive query
// parameters. Avoid recording request URLs or complete response objects.
package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/signer/v4"
)

// HTTPClient accepts requests with the caller's context.
type HTTPClient interface {
	Do(*http.Request) (*http.Response, error)
}

// API holds gateway settings. Configure it before sharing it across goroutines.
type API struct {
	AccessKey  string
	SecretKey  string
	Endpoint   string
	HTTPClient HTTPClient
}

var (
	errNoEndpoint             = errors.New("endpoint not set")
	errNoAccessKey            = errors.New("access key not set")
	errNoSecretKey            = errors.New("secret key not set")
	errMissingUserID          = errors.New("missing user ID")
	errMissingUserAccessKey   = errors.New("missing user access key")
	errMissingUserDisplayName = errors.New("missing user display name")
	errTenantMismatch         = errors.New("tenant conflicts with the tenant in the user ID")
	errTenantSeparator        = errors.New("tenant must not contain a '$' separator")
	errMissingSubuserID       = errors.New("missing subuser ID")
	errUnsupportedKeyType     = errors.New("unsupported key type")
	errMissingUserCap         = errors.New("missing user capabilities")
	errMissingBucket          = errors.New("missing bucket")
	errMissingUserBucket      = errMissingBucket
)

// New creates a gateway client. The endpoint excludes /admin. A nil client
// selects a three-second timeout and refuses redirects. A bare host uses HTTPS.
func New(endpoint, accessKey, secretKey string, client HTTPClient) (*API, error) {
	switch {
	case endpoint == "":
		return nil, errNoEndpoint
	case accessKey == "":
		return nil, errNoAccessKey
	case secretKey == "":
		return nil, errNoSecretKey
	}
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	return &API{Endpoint: endpoint, AccessKey: accessKey, SecretKey: secretKey, HTTPClient: client}, nil
}

type errorReason string

func (e errorReason) Error() string { return string(e) }

type statusError struct {
	Code       string `json:"Code"`
	RequestID  string `json:"RequestId"`
	HostID     string `json:"HostId"`
	statusCode int
}

func (e statusError) Is(target error) bool { return target == errorReason(e.Code) }
func (e statusError) Error() string {
	if e.Code == "" {
		return fmt.Sprintf("RGW HTTP status %d", e.statusCode)
	}
	return fmt.Sprintf("%s %s %s", e.Code, e.RequestID, e.HostID)
}
func handleStatusError(data []byte, code int) error {
	e := statusError{statusCode: code}
	if err := json.Unmarshal(data, &e); err != nil {
		return errors.Join(e, err)
	}
	return e
}

func (a *API) call(ctx context.Context, method, path string, q url.Values) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	endpoint := a.Endpoint
	if !strings.Contains(endpoint, "://") {
		endpoint = "https://" + endpoint
	}
	base, err := url.Parse(endpoint)
	if err != nil || base.Host == "" || base.User != nil || base.RawQuery != "" || base.Fragment != "" || (base.Scheme != "http" && base.Scheme != "https") {
		return nil, ErrInvalidArgument
	}
	resource, flags, _ := strings.Cut(path, "?")
	base.Path = strings.TrimSuffix(base.Path, "/") + "/admin" + resource
	base.RawQuery = q.Encode()
	if flags != "" {
		base.RawQuery = flags + "&" + base.RawQuery
	}
	req, err := http.NewRequestWithContext(ctx, method, base.String(), nil)
	if err != nil {
		return nil, err
	}
	credentials := aws.Credentials{AccessKeyID: a.AccessKey, SecretAccessKey: a.SecretKey}
	if err := v4.NewSigner().SignHTTP(ctx, credentials, req, "UNSIGNED-PAYLOAD", "s3", "default", time.Now()); err != nil {
		return nil, err
	}
	resp, err := a.HTTPClient.Do(req)
	if err != nil {
		// net/http embeds the complete query in url.Error, including key material.
		var u *url.Error
		if errors.As(err, &u) {
			return nil, u.Err
		}
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.Join(statusError{statusCode: resp.StatusCode}, err)
	}
	if resp.StatusCode >= 300 {
		return nil, handleStatusError(body, resp.StatusCode)
	}
	return body, nil
}

func read[T any](ctx context.Context, a *API, method, path string, q url.Values) (T, error) {
	var result T
	body, err := a.call(ctx, method, path, q)
	if err != nil {
		return result, err
	}
	if err := json.Unmarshal(body, &result); err != nil {
		var zero T
		return zero, fmt.Errorf("failed to unmarshal radosgw http response: %w", err)
	}
	return result, nil
}
func (a *API) write(ctx context.Context, method, path string, q url.Values) error {
	_, err := a.call(ctx, method, path, q)
	return err
}

func query() url.Values { return url.Values{"format": {"json"}} }
func put(q url.Values, key, value string) {
	if value != "" {
		q.Add(key, value)
	}
}
func optional[T any](q url.Values, key string, v *T) {
	if v != nil {
		put(q, key, fmt.Sprint(*v))
	}
}

// GetInfo returns gateway storage backend information.
func (a *API) GetInfo(ctx context.Context) (Info, error) {
	return read[Info](ctx, a, http.MethodGet, "/info", nil)
}
