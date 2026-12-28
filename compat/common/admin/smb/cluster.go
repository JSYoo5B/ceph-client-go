package smb

import (
	"encoding/json"
	"errors"
)

// SourceType indicates how a cluster obtains related configuration.
type SourceType string

const ResourceSource SourceType = "resource"

// JoinAuthSource points to a domain join resource.
type JoinAuthSource struct {
	SourceType SourceType `json:"source_type"`
	Ref        string     `json:"ref"`
}

// UserGroupSource points to a user database.
type UserGroupSource struct {
	SourceType SourceType `json:"source_type"`
	Ref        string     `json:"ref"`
}

// TLSCredentialSource references TLS material by ID.
type TLSCredentialSource struct {
	SourceType SourceType `json:"source_type"`
	Ref        string     `json:"ref"`
}

// ClusterAuthMode chooses between domain and local users.
type ClusterAuthMode string

const (
	ActiveDirectoryAuth ClusterAuthMode = "active-directory"
	UserAuth            ClusterAuthMode = "user"
)

// Clustering controls whether SMB services use clustering.
type Clustering string

const (
	DefaultClustering Clustering = "default"
	NeverClustering   Clustering = "never"
	AlwaysClustering  Clustering = "always"
)

// DomainSettings supplies the realm and associated join resources.
type DomainSettings struct {
	Realm       string           `json:"realm"`
	JoinSources []JoinAuthSource `json:"join_sources"`
}

// PublicAddress associates an advertised address with its destinations.
type PublicAddress struct {
	Address     string   `json:"address"`
	Destination []string `json:"destination,omitempty"`
}

// Placement describes orchestrator placement constraints.
type Placement map[string]any

// SimplePlacement includes positive counts and nonempty labels.
func SimplePlacement(count int, label string) Placement {
	p := Placement{}
	if count > 0 {
		p["count"] = count
	}
	if label != "" {
		p["label"] = label
	}
	return p
}

// Service names one network service.
type Service string

const (
	SMBService           Service = "smb"
	SMBMetricsService    Service = "smbmetrics"
	CTDBService          Service = "ctdb"
	RemoteControlService Service = "remote-control"
)

// CustomPortsMap overrides service ports.
type CustomPortsMap map[Service]int

// Cluster holds one SMB service configuration.
type Cluster struct {
	IntentValue       Intent            `json:"intent"`
	ClusterID         string            `json:"cluster_id"`
	AuthMode          ClusterAuthMode   `json:"auth_mode"`
	DomainSettings    *DomainSettings   `json:"domain_settings,omitempty"`
	UserGroupSettings []UserGroupSource `json:"user_group_settings,omitempty"`
	CustomDNS         []string          `json:"custom_dns,omitempty"`
	Placement         Placement         `json:"placement,omitempty"`
	Clustering        Clustering        `json:"clustering,omitempty"`
	PublicAddrs       []PublicAddress   `json:"public_addrs,omitempty"`
	CustomPorts       CustomPortsMap    `json:"custom_ports,omitempty"`
	BindAddrs         []BindAddress     `json:"bind_addrs,omitempty"`
	RemoteControl     *RemoteControl    `json:"remote_control,omitempty"`
}

// NewUserCluster references local user and group resources by ID.
func NewUserCluster(id string, ids ...string) *Cluster {
	c := &Cluster{ClusterID: id, IntentValue: Present, AuthMode: UserAuth, UserGroupSettings: make([]UserGroupSource, len(ids))}
	for i, ref := range ids {
		c.UserGroupSettings[i] = UserGroupSource{ResourceSource, ref}
	}
	return c
}

// NewActiveDirectoryCluster configures a domain and join references.
func NewActiveDirectoryCluster(id, realm string, ids ...string) *Cluster {
	d := &DomainSettings{Realm: realm, JoinSources: make([]JoinAuthSource, len(ids))}
	for i, ref := range ids {
		d.JoinSources[i] = JoinAuthSource{ResourceSource, ref}
	}
	return &Cluster{ClusterID: id, IntentValue: Present, AuthMode: ActiveDirectoryAuth, DomainSettings: d}
}

// NewClusterToRemove selects an existing cluster for removal.
func NewClusterToRemove(id string) *Cluster { return &Cluster{ClusterID: id, IntentValue: Removed} }

// SetPlacement assigns p and returns the same cluster.
func (c *Cluster) SetPlacement(p Placement) *Cluster { c.Placement = p; return c }

// Validate checks the cluster identity, authentication selection and TLS references.
func (c *Cluster) Validate() error {
	if err := validateID(c.IntentValue, c.ClusterID, "ClusterID"); err != nil {
		return err
	}
	if c.IntentValue == Present {
		switch c.AuthMode {
		case UserAuth:
			if len(c.UserGroupSettings) == 0 {
				return errors.New("missing user and group settings")
			}
		case ActiveDirectoryAuth:
			if c.DomainSettings == nil {
				return errors.New("missing domain settings")
			}
		default:
			return errors.New("invalid AuthMode")
		}
	}
	if c.RemoteControl != nil {
		return c.RemoteControl.Validate()
	}
	return nil
}

// RemoteControl configures an optional remote control service.
type RemoteControl struct {
	Enabled *bool                `json:"enabled,omitempty"`
	Cert    *TLSCredentialSource `json:"cert,omitempty"`
	Key     *TLSCredentialSource `json:"key,omitempty"`
	CACert  *TLSCredentialSource `json:"ca_cert,omitempty"`
}

// Validate requires TLS references to be supplied together.
func (r *RemoteControl) Validate() error {
	if (r.Cert == nil) != (r.Key == nil) {
		return errors.New("cert and key must be specified together")
	}
	if (r.CACert == nil) != (r.Cert == nil) {
		return errors.New("a CA cert must be specified with a cert and key")
	}
	return nil
}

type binding struct {
	Address string `json:"address,omitempty"`
	Network string `json:"network,omitempty"`
}

// BindAddress selects an interface by address or network.
type BindAddress struct{ value binding }

// NewBindAddress selects one address.
func NewBindAddress(s string) BindAddress { return BindAddress{binding{Address: s}} }

// NewNetworkBindAddress selects a network.
func NewNetworkBindAddress(s string) BindAddress { return BindAddress{binding{Network: s}} }

// Address returns the explicit address if supplied.
func (b BindAddress) Address() string { return b.value.Address }

// Network returns the network if supplied.
func (b BindAddress) Network() string { return b.value.Network }

// IsNetwork reports whether this selector names a network.
func (b BindAddress) IsNetwork() bool { return b.Network() != "" }

// String qualifies the selector with its kind.
func (b BindAddress) String() string {
	if b.IsNetwork() {
		return "network:" + b.Network()
	}
	return "address:" + b.Address()
}

// MarshalJSON encodes the selected address or network.
func (b BindAddress) MarshalJSON() ([]byte, error) { return json.Marshal(b.value) }

// UnmarshalJSON replaces the current selector.
func (b *BindAddress) UnmarshalJSON(raw []byte) error {
	var next binding
	if err := json.Unmarshal(raw, &next); err != nil {
		return err
	}
	b.value = next
	return nil
}
