package admin

import (
	"context"
	"net/http"
	"net/url"
)

func accountQuery(account Account) url.Values {
	q := query()
	put(q, "id", account.ID)
	put(q, "name", account.Name)
	put(q, "tenant", account.Tenant)
	put(q, "email", account.Email)
	optional(q, "max-users", account.MaxUsers)
	optional(q, "max-groups", account.MaxGroups)
	optional(q, "max-roles", account.MaxRoles)
	optional(q, "max-access-keys", account.MaxAccessKeys)
	optional(q, "max-buckets", account.MaxBuckets)
	return q
}

// CreateAccount creates an account. The gateway can assign a new ID.
func (a *API) CreateAccount(ctx context.Context, account Account) (Account, error) {
	return read[Account](ctx, a, http.MethodPost, "/account", accountQuery(account))
}

// ModifyAccount updates selected account properties by ID.
func (a *API) ModifyAccount(ctx context.Context, account Account) (Account, error) {
	if account.ID == "" {
		return Account{}, ErrInvalidArgument
	}
	return read[Account](ctx, a, http.MethodPut, "/account", accountQuery(account))
}

// GetAccount reads the account and its quotas.
func (a *API) GetAccount(ctx context.Context, id string) (Account, error) {
	if id == "" {
		return Account{}, ErrInvalidArgument
	}
	return read[Account](ctx, a, http.MethodGet, "/account", accountQuery(Account{ID: id}))
}

// DeleteAccount deletes an account by ID.
func (a *API) DeleteAccount(ctx context.Context, id string) error {
	if id == "" {
		return ErrInvalidArgument
	}
	return a.write(ctx, http.MethodDelete, "/account", accountQuery(Account{ID: id}))
}

// SetAccountQuota updates account-wide or default bucket limits.
func (a *API) SetAccountQuota(ctx context.Context, quota AccountQuotaSpec) error {
	if quota.ID == "" || quota.QuotaType != AccountQuotaTypeBucket && quota.QuotaType != AccountQuotaTypeAccount {
		return ErrInvalidArgument
	}
	q := query()
	q.Set("id", quota.ID)
	q.Set("quota-type", quota.QuotaType)
	optional(q, "enabled", quota.Enabled)
	optional(q, "max-size", quota.MaxSize)
	optional(q, "max-objects", quota.MaxObjects)
	return a.write(ctx, http.MethodPut, "/account?quota", q)
}
