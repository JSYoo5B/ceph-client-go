package admin

import (
	"context"
	"net/http"
	"net/url"
)

func bucketQuery(name string) url.Values {
	q := query()
	put(q, "bucket", name)
	return q
}

// ListBuckets returns all bucket names visible to the administrator.
func (a *API) ListBuckets(ctx context.Context) ([]string, error) {
	return read[[]string](ctx, a, http.MethodGet, "/bucket", nil)
}

// ListBucketsWithStat fetches all buckets including storage statistics.
func (a *API) ListBucketsWithStat(ctx context.Context) ([]Bucket, error) {
	q := query()
	q.Set("stats", "true")
	return read[[]Bucket](ctx, a, http.MethodGet, "/bucket", q)
}

// ListUsersBuckets retrieves bucket names for one user.
func (a *API) ListUsersBuckets(ctx context.Context, uid string) ([]string, error) {
	if uid == "" {
		return nil, errMissingUserID
	}
	q := query()
	q.Set("uid", uid)
	q.Set("stats", "false")
	return read[[]string](ctx, a, http.MethodGet, "/bucket", q)
}

// ListUsersBucketsWithStat retrieves one user's buckets with statistics.
func (a *API) ListUsersBucketsWithStat(ctx context.Context, uid string) ([]Bucket, error) {
	if uid == "" {
		return nil, errMissingUserID
	}
	q := query()
	q.Set("uid", uid)
	q.Set("stats", "true")
	return read[[]Bucket](ctx, a, http.MethodGet, "/bucket", q)
}

// GetBucketInfo reads the named bucket's metadata and usage.
func (a *API) GetBucketInfo(ctx context.Context, bucket Bucket) (Bucket, error) {
	return read[Bucket](ctx, a, http.MethodGet, "/bucket", bucketQuery(bucket.Bucket))
}

// GetBucketPolicy retrieves the bucket owner and grants.
func (a *API) GetBucketPolicy(ctx context.Context, bucket Bucket) (Policy, error) {
	return read[Policy](ctx, a, http.MethodGet, "/bucket?policy", bucketQuery(bucket.Bucket))
}

// RemoveBucket deletes a bucket. PurgeObject can request deletion of its contents.
func (a *API) RemoveBucket(ctx context.Context, bucket Bucket) error {
	if bucket.Bucket == "" {
		return errMissingBucket
	}
	q := bucketQuery(bucket.Bucket)
	optional(q, "purge-objects", bucket.PurgeObject)
	return a.write(ctx, http.MethodDelete, "/bucket", q)
}

// CheckBucketIndex compares index headers and requests repairs only when Fix is true.
func (a *API) CheckBucketIndex(ctx context.Context, input CheckBucketIndexRequest) (CheckBucketIndexResponse, error) {
	if input.Bucket == "" {
		return CheckBucketIndexResponse{}, errMissingBucket
	}
	q := bucketQuery(input.Bucket)
	optional(q, "check-objects", &input.CheckObjects)
	optional(q, "fix", &input.Fix)
	return read[CheckBucketIndexResponse](ctx, a, http.MethodGet, "/bucket?index", q)
}

func (a *API) ownership(ctx context.Context, method string, l BucketLinkInput) error {
	if l.UID == "" {
		return errMissingUserID
	}
	if l.Bucket == "" {
		return errMissingBucket
	}
	q := bucketQuery(l.Bucket)
	q.Set("uid", l.UID)
	if method == http.MethodPut {
		put(q, "bucket-id", l.BucketID)
		put(q, "new-bucket-name", l.NewBucketName)
	}
	return a.write(ctx, method, "/bucket", q)
}

// LinkBucket associates a bucket with a user and optionally renames it.
func (a *API) LinkBucket(ctx context.Context, link BucketLinkInput) error {
	return a.ownership(ctx, http.MethodPut, link)
}

// UnlinkBucket removes the association with a user.
func (a *API) UnlinkBucket(ctx context.Context, link BucketLinkInput) error {
	return a.ownership(ctx, http.MethodPost, link)
}

func (u Usage) query() url.Values {
	q := query()
	put(q, "uid", u.UserID)
	put(q, "start", u.Start)
	put(q, "end", u.End)
	return q
}

// GetUsage queries usage entries and summaries for a user or time range.
func (a *API) GetUsage(ctx context.Context, u Usage) (Usage, error) {
	q := u.query()
	optional(q, "show-entries", u.ShowEntries)
	optional(q, "show-summary", u.ShowSummary)
	return read[Usage](ctx, a, http.MethodGet, "/usage", q)
}

// TrimUsage deletes matching usage records. RemoveAll can affect all users.
func (a *API) TrimUsage(ctx context.Context, u Usage) error {
	q := u.query()
	optional(q, "remove-all", u.RemoveAll)
	return a.write(ctx, http.MethodDelete, "/usage", q)
}
