package admin

import (
	"context"
	"net/http"
	"net/url"
)

func (s QuotaSpec) limits(q url.Values) {
	optional(q, "enabled", s.Enabled)
	optional(q, "max-size", s.MaxSize)
	optional(q, "max-size-kb", s.MaxSizeKb)
	optional(q, "max-objects", s.MaxObjects)
}

func (a *API) userQuota(ctx context.Context, s QuotaSpec, kind string, update bool) (QuotaSpec, error) {
	if s.UID == "" {
		return QuotaSpec{}, errMissingUserID
	}
	q := query()
	q.Set("uid", s.UID)
	q.Set("quota-type", kind)
	if update {
		s.limits(q)
		return QuotaSpec{}, a.write(ctx, http.MethodPut, "/user?quota", q)
	}
	return read[QuotaSpec](ctx, a, http.MethodGet, "/user?quota", q)
}

// GetUserQuota reads the aggregate quota for a user.
func (a *API) GetUserQuota(ctx context.Context, q QuotaSpec) (QuotaSpec, error) {
	return a.userQuota(ctx, q, "user", false)
}

// SetUserQuota updates the aggregate quota for a user.
func (a *API) SetUserQuota(ctx context.Context, q QuotaSpec) error {
	_, err := a.userQuota(ctx, q, "user", true)
	return err
}

// GetBucketQuota reads the per-bucket quota configured for a user.
func (a *API) GetBucketQuota(ctx context.Context, q QuotaSpec) (QuotaSpec, error) {
	return a.userQuota(ctx, q, "bucket", false)
}

// SetBucketQuota updates a user's per-bucket limits.
func (a *API) SetBucketQuota(ctx context.Context, q QuotaSpec) error {
	_, err := a.userQuota(ctx, q, "bucket", true)
	return err
}

// SetIndividualBucketQuota updates one bucket. When UID is empty, use
// tenant/bucket to address a bucket outside the default tenant.
func (a *API) SetIndividualBucketQuota(ctx context.Context, s QuotaSpec) error {
	if s.Bucket == "" {
		return errMissingUserBucket
	}
	q := bucketQuery(s.Bucket)
	q.Set("uid", s.UID)
	s.limits(q)
	return a.write(ctx, http.MethodPut, "/bucket?quota", q)
}

const bucketRate = "/ratelimit?ratelimit-scope=bucket"

// SetIndividualBucketRateLimit updates the supplied rate limits for a bucket.
func (a *API) SetIndividualBucketRateLimit(ctx context.Context, s RateLimitSpec) error {
	if s.Bucket == "" {
		return errMissingUserBucket
	}
	q := bucketQuery(s.Bucket)
	optional(q, "enabled", s.Enabled)
	optional(q, "max-read-ops", s.MaxReadOps)
	optional(q, "max-write-ops", s.MaxWriteOps)
	optional(q, "max-delete-ops", s.MaxDeleteOps)
	optional(q, "max-list-ops", s.MaxListOps)
	optional(q, "max-read-bytes", s.MaxReadBytes)
	optional(q, "max-write-bytes", s.MaxWriteBytes)
	return a.write(ctx, http.MethodPost, bucketRate, q)
}

// GetIndividualBucketRateLimit reads the limits for one bucket.
func (a *API) GetIndividualBucketRateLimit(ctx context.Context, bucket string) (RateLimitSpec, error) {
	if bucket == "" {
		return RateLimitSpec{}, errMissingUserBucket
	}
	result, err := read[struct {
		Limit RateLimitSpec `json:"bucket_ratelimit"`
	}](ctx, a, http.MethodGet, bucketRate, bucketQuery(bucket))
	if err != nil {
		return RateLimitSpec{}, err
	}
	result.Limit.Bucket = bucket
	return result.Limit, nil
}
