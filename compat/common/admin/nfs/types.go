// Package nfs provides the go-ceph API for managing NFS exports through Ceph Manager.
package nfs

// SquashMode selects how the NFS server maps client identities.
type SquashMode string

// Squash policies accepted by the export API.
const (
	NoneSquash   SquashMode = "None"
	RootSquash   SquashMode = "Root"
	AllSquash    SquashMode = "All"
	RootIDSquash SquashMode = "RootId"
	NoRootSquash            = NoneSquash
	// Unspecifiedquash retains the spelling used by go-ceph.
	Unspecifiedquash SquashMode = ""
)

// SecType identifies an NFS security flavor.
type SecType string

// Supported security flavors.
const (
	SysSec   SecType = "sys"
	NoneSec  SecType = "none"
	Krb5Sec  SecType = "krb5"
	Krb5iSec SecType = "krb5i"
	Krb5pSec SecType = "krb5p"
)

// CephFSExportSpec describes the filesystem path and access policy to publish.
type CephFSExportSpec struct {
	FileSystemName string     `json:"fsname"`
	ClusterID      string     `json:"cluster_id"`
	PseudoPath     string     `json:"pseudo_path"`
	Path           string     `json:"path,omitempty"`
	ReadOnly       bool       `json:"readonly"`
	ClientAddr     []string   `json:"client_addr,omitempty"`
	Squash         SquashMode `json:"squash,omitempty"`
	SecType        []SecType  `json:"sectype,omitempty"`
}

// ExportResult identifies a newly published export.
type ExportResult struct {
	Bind           string `json:"bind"`
	FileSystemName string `json:"fs"`
	Path           string `json:"path"`
	ClusterID      string `json:"cluster"`
	Mode           string `json:"mode"`
}

// FSALInfo identifies the filesystem abstraction layer and its Ceph identity.
type FSALInfo struct {
	Name           string `json:"name"`
	UserID         string `json:"user_id"`
	FileSystemName string `json:"fs_name"`
}

// ClientInfo specifies an access rule for a group of clients.
type ClientInfo struct {
	Addresses  []string   `json:"addresses"`
	AccessType string     `json:"access_type"`
	Squash     SquashMode `json:"squash"`
}

// ExportInfo contains the detailed export configuration used for reads and updates.
type ExportInfo struct {
	ExportID      int64        `json:"export_id"`
	Path          string       `json:"path"`
	ClusterID     string       `json:"cluster_id"`
	PseudoPath    string       `json:"pseudo"`
	AccessType    string       `json:"access_type"`
	Squash        SquashMode   `json:"squash"`
	SecurityLabel bool         `json:"security_label"`
	Protocols     []int        `json:"protocols"`
	Transports    []string     `json:"transports"`
	FSAL          FSALInfo     `json:"fsal"`
	Clients       []ClientInfo `json:"clients"`
	SecType       []SecType    `json:"sectype"`
}
