// Public data declarations adapted from github.com/ceph/go-ceph v0.43.0, rgw/admin.
/*
The MIT License (MIT)

Copyright (c) 2014 Noah Watkins

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
*/

package admin

import "time"

// Account describes a gateway account and its limits.
type Account struct {
	ID            string    `json:"id" url:"id"`
	Name          string    `json:"name" url:"name"`
	Email         string    `json:"email" url:"email"`
	Tenant        string    `json:"tenant" url:"tenant"`
	MaxUsers      *int64    `json:"max_users" url:"max-users"`
	MaxRoles      *int64    `json:"max_roles" url:"max-roles"`
	MaxGroups     *int64    `json:"max_groups" url:"max-groups"`
	MaxAccessKeys *int64    `json:"max_access_keys" url:"max-access-keys"`
	MaxBuckets    *int64    `json:"max_buckets" url:"max-buckets"`
	Quota         QuotaSpec `json:"quota"`
	BucketQuota   QuotaSpec `json:"bucket_quota"`
}

// AccountQuotaSpec describes a quota update scoped to an account or its buckets.
type AccountQuotaSpec struct {
	ID         string `url:"id"`
	QuotaType  string `url:"quota-type"`
	Enabled    *bool  `url:"enabled"`
	MaxSize    *int64 `url:"max-size"`
	MaxObjects *int64 `url:"max-objects"`
}

const (
	AccountQuotaTypeAccount = "account"
	AccountQuotaTypeBucket  = "bucket"
)

// Bucket describes bucket configuration, ownership and usage.
type Bucket struct {
	Bucket            string  `json:"bucket" url:"bucket"`
	NumShards         *uint64 `json:"num_shards"`
	Tenant            string  `json:"tenant"`
	Zonegroup         string  `json:"zonegroup"`
	PlacementRule     string  `json:"placement_rule"`
	ExplicitPlacement struct {
		DataPool      string `json:"data_pool"`
		DataExtraPool string `json:"data_extra_pool"`
		IndexPool     string `json:"index_pool"`
	} `json:"explicit_placement"`
	ID                string      `json:"id"`
	Marker            string      `json:"marker"`
	IndexType         string      `json:"index_type"`
	Versioned         *bool       `json:"versioned"`
	VersioningEnabled *bool       `json:"versioning_enabled"`
	Versioning        *string     `json:"versioning"`
	ObjectLockEnabled bool        `json:"object_lock_enabled"`
	Owner             string      `json:"owner"`
	Ver               string      `json:"ver"`
	MasterVer         string      `json:"master_ver"`
	Mtime             string      `json:"mtime"`
	CreationTime      *time.Time  `json:"creation_time"`
	MaxMarker         string      `json:"max_marker"`
	Usage             BucketUsage `json:"usage"`
	BucketQuota       QuotaSpec   `json:"bucket_quota"`
	Policy            *bool       `url:"policy"`
	PurgeObject       *bool       `url:"purge-objects"`
}

// BucketUsage describes the counters for each RGW storage category.
type BucketUsage struct {
	RgwMain      RgwUsage `json:"rgw.main"`
	RgwMultimeta RgwUsage `json:"rgw.multimeta"`
	RgwNone      RgwUsage `json:"rgw.none"`
}

// RgwUsage describes size and object counts for one storage category.
type RgwUsage struct {
	Size           *uint64 `json:"size"`
	SizeActual     *uint64 `json:"size_actual"`
	SizeUtilized   *uint64 `json:"size_utilized"`
	SizeKb         *uint64 `json:"size_kb"`
	SizeKbActual   *uint64 `json:"size_kb_actual"`
	SizeKbUtilized *uint64 `json:"size_kb_utilized"`
	NumObjects     *uint64 `json:"num_objects"`
}

// Policy describes a bucket owner and access control list.
type Policy struct {
	ACL struct {
		ACLUserMap []struct {
			User string `json:"user"`
			ACL  *int   `json:"acl"`
		} `json:"acl_user_map"`
		ACLGroupMap []interface{} `json:"acl_group_map"`
		GrantMap    []struct {
			ID    string `json:"id"`
			Grant struct {
				Type struct {
					Type int `json:"type"`
				} `json:"type"`
				ID         string `json:"id"`
				Email      string `json:"email"`
				Permission struct {
					Flags int `json:"flags"`
				} `json:"permission"`
				Name    string `json:"name"`
				Group   *int   `json:"group"`
				URLSpec string `json:"url_spec"`
			} `json:"grant"`
		} `json:"grant_map"`
	} `json:"acl"`
	Owner struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
	} `json:"owner"`
}

// CheckBucketIndexRequest describes the target and repair options for an index check.
type CheckBucketIndexRequest struct {
	Bucket       string `url:"bucket" json:"bucket"`
	CheckObjects bool   `url:"check-objects" json:"check-objects"`
	Fix          bool   `url:"fix" json:"fix"`
}

// CheckBucketIndexResponse describes index inconsistencies and calculated usage.
type CheckBucketIndexResponse struct {
	InvalidMultipartEntries []string `json:"invalid_multipart_entries"`
	CheckResult             struct {
		ExistingHeader struct {
			Usage BucketUsage `json:"usage"`
		} `json:"existing_header"`
		CalculatedHeader struct {
			Usage BucketUsage `json:"usage"`
		} `json:"calculated_header"`
	} `json:"check_result"`
}

const (
	ErrUserExists            errorReason = "UserAlreadyExists"
	ErrNoSuchUser            errorReason = "NoSuchUser"
	ErrInvalidAccessKey      errorReason = "InvalidAccessKey"
	ErrInvalidSecretKey      errorReason = "InvalidSecretKey"
	ErrInvalidKeyType        errorReason = "InvalidKeyType"
	ErrKeyExists             errorReason = "KeyExists"
	ErrEmailExists           errorReason = "EmailExists"
	ErrInvalidCapability     errorReason = "InvalidCapability"
	ErrSubuserExists         errorReason = "SubuserExists"
	ErrNoSuchSubUser         errorReason = "NoSuchSubUser"
	ErrInvalidAccess         errorReason = "InvalidAccess"
	ErrIndexRepairFailed     errorReason = "IndexRepairFailed"
	ErrBucketNotEmpty        errorReason = "BucketNotEmpty"
	ErrObjectRemovalFailed   errorReason = "ObjectRemovalFailed"
	ErrBucketUnlinkFailed    errorReason = "BucketUnlinkFailed"
	ErrBucketLinkFailed      errorReason = "BucketLinkFailed"
	ErrNoSuchObject          errorReason = "NoSuchObject"
	ErrIncompleteBody        errorReason = "IncompleteBody"
	ErrNoSuchCap             errorReason = "NoSuchCap"
	ErrInternalError         errorReason = "InternalError"
	ErrAccessDenied          errorReason = "AccessDenied"
	ErrNoSuchBucket          errorReason = "NoSuchBucket"
	ErrNoSuchKey             errorReason = "NoSuchKey"
	ErrInvalidArgument       errorReason = "InvalidArgument"
	ErrUnknown               errorReason = "Unknown"
	ErrSignatureDoesNotMatch errorReason = "SignatureDoesNotMatch"
	ErrAccountAlreadyExists  errorReason = "AccountAlreadyExists"
)

// StorageBackend describes one backing Ceph cluster.
type StorageBackend struct {
	Name      string `json:"name"`
	ClusterID string `json:"cluster_id"`
}

// Info describes the storage backends configured on the gateway.
type Info struct {
	InfoSpec struct {
		StorageBackends []StorageBackend `json:"storage_backends"`
	} `json:"info"`
}

// BucketLinkInput describes a bucket and the user to link or unlink.
type BucketLinkInput struct {
	Bucket        string `url:"bucket" json:"bucket"`
	BucketID      string `url:"bucket-id" json:"bucket_id"`
	UID           string `url:"uid" json:"uid"`
	NewBucketName string `url:"new-bucket-name" json:"new_bucket_name"`
}

// QuotaSpec describes a user or bucket quota, with nil pointers for omitted options.
type QuotaSpec struct {
	UID        string `json:"user_id" url:"uid"`
	Bucket     string `json:"bucket" url:"bucket"`
	QuotaType  string `url:"quota-type"`
	Enabled    *bool  `json:"enabled" url:"enabled"`
	CheckOnRaw bool   `json:"check_on_raw"`
	MaxSize    *int64 `json:"max_size" url:"max-size"`
	MaxSizeKb  *int   `json:"max_size_kb" url:"max-size-kb"`
	MaxObjects *int64 `json:"max_objects" url:"max-objects"`
}

// RateLimitSpec describes per-bucket request and bandwidth limits.
type RateLimitSpec struct {
	UID           string `json:"user_id" url:"uid"`
	Bucket        string `json:"bucket" url:"bucket"`
	Enabled       *bool  `json:"enabled" url:"enabled"`
	MaxReadOps    *int64 `json:"max_read_ops" url:"max-read-ops"`
	MaxWriteOps   *int64 `json:"max_write_ops" url:"max-write-ops"`
	MaxReadBytes  *int64 `json:"max_read_bytes" url:"max-read-bytes"`
	MaxWriteBytes *int64 `json:"max_write_bytes" url:"max-write-bytes"`
	MaxListOps    *int64 `json:"max_list_ops" url:"max-list-ops"`
	MaxDeleteOps  *int64 `json:"max_delete_ops" url:"max-delete-ops"`
}

// Usage describes a time range and the corresponding gateway usage report.
type Usage struct {
	Entries []struct {
		User    string `json:"user"`
		Buckets []struct {
			Bucket     string `json:"bucket"`
			Time       string `json:"time"`
			Epoch      uint64 `json:"epoch"`
			Owner      string `json:"owner"`
			Categories []struct {
				Category      string `json:"category"`
				BytesSent     uint64 `json:"bytes_sent"`
				BytesReceived uint64 `json:"bytes_received"`
				Ops           uint64 `json:"ops"`
				SuccessfulOps uint64 `json:"successful_ops"`
			} `json:"categories"`
		} `json:"buckets"`
	} `json:"entries"`
	Summary []struct {
		User       string `json:"user"`
		Categories []struct {
			Category      string `json:"category"`
			BytesSent     uint64 `json:"bytes_sent"`
			BytesReceived uint64 `json:"bytes_received"`
			Ops           uint64 `json:"ops"`
			SuccessfulOps uint64 `json:"successful_ops"`
		} `json:"categories"`
		Total struct {
			BytesSent     uint64 `json:"bytes_sent"`
			BytesReceived uint64 `json:"bytes_received"`
			Ops           uint64 `json:"ops"`
			SuccessfulOps uint64 `json:"successful_ops"`
		} `json:"total"`
	} `json:"summary"`
	UserID      string `url:"uid"`
	Start       string `url:"start"`
	End         string `url:"end"`
	ShowEntries *bool  `url:"show-entries"`
	ShowSummary *bool  `url:"show-summary"`
	RemoveAll   *bool  `url:"remove-all"`
}

// User describes a gateway identity and its administrative settings.
type User struct {
	ID                  string         `json:"user_id" url:"uid"`
	DisplayName         string         `json:"display_name" url:"display-name"`
	Email               string         `json:"email" url:"email"`
	Suspended           *int           `json:"suspended" url:"suspended"`
	MaxBuckets          *int           `json:"max_buckets" url:"max-buckets"`
	Subusers            []SubuserSpec  `json:"subusers" url:"-"`
	Keys                []UserKeySpec  `json:"keys"`
	SwiftKeys           []SwiftKeySpec `json:"swift_keys" url:"-"`
	Caps                []UserCapSpec  `json:"caps"`
	OpMask              string         `json:"op_mask" url:"op-mask"`
	DefaultPlacement    string         `json:"default_placement" url:"default-placement"`
	DefaultStorageClass string         `json:"default_storage_class" url:"default-storage-class"`
	PlacementTags       []string       `json:"placement_tags" url:"placement-tags"`
	BucketQuota         QuotaSpec      `json:"bucket_quota"`
	UserQuota           QuotaSpec      `json:"user_quota"`
	TempURLKeys         []interface{}  `json:"temp_url_keys"`
	Type                string         `json:"type"`
	MfaIds              []interface{}  `json:"mfa_ids"`
	KeyType             string         `url:"key-type"`
	Tenant              string         `json:"tenant" url:"tenant"`
	GenerateKey         *bool          `url:"generate-key"`
	PurgeData           *int           `url:"purge-data"`
	GenerateStat        *bool          `url:"stats"`
	Stat                UserStat       `json:"stats"`
	UserCaps            string         `url:"user-caps"`
	AccountID           string         `json:"account_id" url:"account-id"`
	AccountRoot         *bool          `url:"account-root"`
}

// SubuserSpec describes a subuser and optional key settings.
type SubuserSpec struct {
	Name              string        `json:"id" url:"subuser"`
	Access            SubuserAccess `json:"permissions" url:"access"`
	GenerateKey       *bool         `json:"-" url:"generate-key"`
	GenerateAccessKey *bool         `json:"-" url:"gen-access-key"`
	AccessKey         *string       `json:"-" url:"access-key"`
	SecretKey         *string       `json:"-" url:"secret-key"`
	Secret            *string       `json:"-" url:"secret"`
	PurgeKeys         *bool         `json:"-" url:"purge-keys"`
	KeyType           *string       `json:"-" url:"key-type"`
}

// SubuserAccess describes a request or response access mode.
type SubuserAccess string

// SwiftKeySpec describes a Swift identity and its secret.
type SwiftKeySpec struct {
	User      string `json:"user"`
	SecretKey string `json:"secret_key"`
}

// UserCapSpec describes a capability and its permissions.
type UserCapSpec struct {
	Type string `json:"type"`
	Perm string `json:"perm"`
}

// UserKeySpec describes an S3 or Swift key specification.
type UserKeySpec struct {
	User        string `json:"user"`
	AccessKey   string `json:"access_key" url:"access-key"`
	SecretKey   string `json:"secret_key" url:"secret-key"`
	UID         string `url:"uid"`
	SubUser     string `url:"subuser"`
	KeyType     string `url:"key-type"`
	GenerateKey *bool  `url:"generate-key"`
}

// UserStat describes storage usage for a gateway identity.
type UserStat struct {
	Size        *uint64 `json:"size"`
	SizeRounded *uint64 `json:"size_rounded"`
	NumObjects  *uint64 `json:"num_objects"`
}

const (
	SubuserAccessNone           SubuserAccess = ""
	SubuserAccessRead           SubuserAccess = "read"
	SubuserAccessWrite          SubuserAccess = "write"
	SubuserAccessReadWrite      SubuserAccess = "readwrite"
	SubuserAccessFull           SubuserAccess = "full"
	SubuserAccessReplyNone      SubuserAccess = "<none>"
	SubuserAccessReplyRead      SubuserAccess = "read"
	SubuserAccessReplyWrite     SubuserAccess = "write"
	SubuserAccessReplyReadWrite SubuserAccess = "read-write"
	SubuserAccessReplyFull      SubuserAccess = "full-control"
)

// BucketListingSpec describes filters for a bucket listing.
type BucketListingSpec struct {
	UID          string `url:"uid"`
	GenerateStat *bool  `url:"stats"`
}
