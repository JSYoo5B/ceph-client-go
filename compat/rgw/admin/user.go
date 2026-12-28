package admin

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

func (u User) withTenantUID() (User, error) {
	if u.Tenant == "" {
		return u, nil
	}
	if strings.Contains(u.Tenant, "$") {
		return User{}, fmt.Errorf("%w: %q", errTenantSeparator, u.Tenant)
	}
	tenant, _, qualified := strings.Cut(u.ID, "$")
	if !qualified {
		u.ID = u.Tenant + "$" + u.ID
	} else if tenant != u.Tenant {
		return User{}, fmt.Errorf("%w: tenant %q, user ID %q", errTenantMismatch, u.Tenant, u.ID)
	}
	return u, nil
}

func (u User) query() (url.Values, error) {
	if u.ID == "" {
		return nil, errMissingUserID
	}
	user, err := u.withTenantUID()
	if err != nil {
		return nil, err
	}
	q := query()
	q.Set("uid", user.ID)
	return q, nil
}

// GetUsers lists user IDs without fetching their account details.
func (a *API) GetUsers(ctx context.Context) (*[]string, error) {
	return read[*[]string](ctx, a, http.MethodGet, "/metadata/user", nil)
}

// GetUser looks up a tenant-qualified ID or access key. Set GenerateStat
// to request usage statistics. The response may include sensitive key data.
func (a *API) GetUser(ctx context.Context, user User) (User, error) {
	q := query()
	if user.ID != "" || len(user.Keys) == 0 {
		var err error
		q, err = user.query()
		if err != nil {
			return User{}, err
		}
	}
	for _, k := range user.Keys {
		if k.AccessKey == "" {
			return User{}, errMissingUserAccessKey
		}
		q.Add("access-key", k.AccessKey)
	}
	optional(q, "stats", user.GenerateStat)
	return read[User](ctx, a, http.MethodGet, "/user", q)
}

func (a *API) changeUser(ctx context.Context, method string, user User) (User, error) {
	q, err := user.query()
	if err != nil {
		return User{}, err
	}
	if method == http.MethodPut {
		if user.DisplayName == "" {
			return User{}, errMissingUserDisplayName
		}
		put(q, "user-caps", user.UserCaps)
		put(q, "tenant", user.Tenant)
	}
	put(q, "display-name", user.DisplayName)
	put(q, "email", user.Email)
	put(q, "default-placement", user.DefaultPlacement)
	put(q, "default-storage-class", user.DefaultStorageClass)
	put(q, "placement-tags", strings.Join(user.PlacementTags, ","))
	put(q, "op-mask", user.OpMask)
	put(q, "account-id", user.AccountID)
	put(q, "key-type", user.KeyType)
	optional(q, "account-root", user.AccountRoot)
	optional(q, "max-buckets", user.MaxBuckets)
	optional(q, "generate-key", user.GenerateKey)
	optional(q, "suspended", user.Suspended)
	for _, k := range user.Keys {
		put(q, "access-key", k.AccessKey)
		put(q, "secret-key", k.SecretKey)
		put(q, "key-type", k.KeyType)
		optional(q, "generate-key", k.GenerateKey)
	}
	return read[User](ctx, a, method, "/user", q)
}

// CreateUser registers an ID and display name. A supplied tenant is folded into the ID.
func (a *API) CreateUser(ctx context.Context, user User) (User, error) {
	return a.changeUser(ctx, http.MethodPut, user)
}

// ModifyUser updates the supplied properties of an existing user.
func (a *API) ModifyUser(ctx context.Context, user User) (User, error) {
	return a.changeUser(ctx, http.MethodPost, user)
}

// RemoveUser removes a user. PurgeData can request deletion of owned data.
func (a *API) RemoveUser(ctx context.Context, user User) error {
	q, err := user.query()
	if err != nil {
		return err
	}
	optional(q, "purge-data", user.PurgeData)
	return a.write(ctx, http.MethodDelete, "/user", q)
}

func (s SubuserSpec) validateSubuserAccess() bool {
	switch s.Access {
	case SubuserAccessNone, SubuserAccessRead, SubuserAccessWrite, SubuserAccessReadWrite, SubuserAccessFull:
		return true
	}
	return false
}

func (a *API) subuser(ctx context.Context, method string, u User, s SubuserSpec) error {
	q, err := u.query()
	if err != nil {
		return err
	}
	if s.Name == "" {
		return errMissingSubuserID
	}
	q.Set("subuser", s.Name)
	if method == http.MethodDelete {
		optional(q, "purge-keys", s.PurgeKeys)
	} else {
		if !s.validateSubuserAccess() {
			return fmt.Errorf("invalid subuser access level %q", s.Access)
		}
		put(q, "access", string(s.Access))
		optional(q, "key-type", s.KeyType)
		if method == http.MethodPut {
			optional(q, "access-key", s.AccessKey)
			optional(q, "secret-key", s.SecretKey)
			optional(q, "gen-access-key", s.GenerateAccessKey)
		} else {
			optional(q, "secret", s.Secret)
		}
	}
	return a.write(ctx, method, "/user", q)
}

// CreateSubuser creates a subuser under the selected tenant and user.
func (a *API) CreateSubuser(ctx context.Context, user User, s SubuserSpec) error {
	return a.subuser(ctx, http.MethodPut, user, s)
}

// ModifySubuser changes subuser properties using request access modes.
func (a *API) ModifySubuser(ctx context.Context, user User, s SubuserSpec) error {
	return a.subuser(ctx, http.MethodPost, user, s)
}

// RemoveSubuser removes a subuser and optionally its keys.
func (a *API) RemoveSubuser(ctx context.Context, user User, s SubuserSpec) error {
	return a.subuser(ctx, http.MethodDelete, user, s)
}

func (a *API) caps(ctx context.Context, method, uid, capability string) ([]UserCapSpec, error) {
	if uid == "" {
		return nil, errMissingUserID
	}
	if capability == "" {
		return nil, errMissingUserCap
	}
	q := query()
	q.Set("uid", uid)
	q.Set("user-caps", capability)
	return read[[]UserCapSpec](ctx, a, method, "/user?caps", q)
}

// AddUserCap grants the specified gateway capability.
func (a *API) AddUserCap(ctx context.Context, uid, userCap string) ([]UserCapSpec, error) {
	return a.caps(ctx, http.MethodPut, uid, userCap)
}

// RemoveUserCap revokes the specified gateway capability.
func (a *API) RemoveUserCap(ctx context.Context, uid, userCap string) ([]UserCapSpec, error) {
	return a.caps(ctx, http.MethodDelete, uid, userCap)
}

func (k UserKeySpec) query(create bool) (url.Values, error) {
	switch k.KeyType {
	case "", "s3":
		if k.UID == "" {
			return nil, errMissingUserID
		}
		if !create && k.AccessKey == "" {
			return nil, errMissingUserAccessKey
		}
	case "swift":
		if k.SubUser == "" {
			return nil, errMissingSubuserID
		}
	default:
		return nil, errUnsupportedKeyType
	}
	q := query()
	put(q, "uid", k.UID)
	put(q, "subuser", k.SubUser)
	put(q, "key-type", k.KeyType)
	put(q, "access-key", k.AccessKey)
	if create {
		put(q, "secret-key", k.SecretKey)
		optional(q, "generate-key", k.GenerateKey)
	}
	return q, nil
}

// CreateKey adds an S3 or Swift key. The returned list contains sensitive data.
func (a *API) CreateKey(ctx context.Context, k UserKeySpec) (*[]UserKeySpec, error) {
	q, err := k.query(true)
	if err != nil {
		return nil, err
	}
	keys, err := read[[]UserKeySpec](ctx, a, http.MethodPut, "/user?key", q)
	if err != nil {
		return nil, err
	}
	return &keys, nil
}

// RemoveKey revokes an S3 access key or a Swift subuser key.
func (a *API) RemoveKey(ctx context.Context, k UserKeySpec) error {
	q, err := k.query(false)
	if err != nil {
		return err
	}
	return a.write(ctx, http.MethodDelete, "/user?key", q)
}
