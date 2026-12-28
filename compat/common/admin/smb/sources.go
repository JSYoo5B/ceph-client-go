package smb

import "errors"

// JoinAuthValues contains the domain join identity. Its JSON includes the password.
type JoinAuthValues struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// JoinAuth holds a reusable or cluster-linked domain join configuration.
type JoinAuth struct {
	IntentValue     Intent          `json:"intent"`
	AuthID          string          `json:"auth_id"`
	Auth            *JoinAuthValues `json:"auth,omitempty"`
	LinkedToCluster string          `json:"linked_to_cluster,omitempty"`
}

// NewJoinAuth creates a join configuration with empty values.
func NewJoinAuth(id string) *JoinAuth {
	return &JoinAuth{IntentValue: Present, AuthID: id, Auth: new(JoinAuthValues)}
}

// NewLinkedJoinAuth also appends a join reference to the given cluster.
func NewLinkedJoinAuth(c *Cluster) *JoinAuth {
	j := NewJoinAuth(randName(c.ClusterID))
	j.LinkedToCluster = c.ClusterID
	if c.DomainSettings == nil {
		c.DomainSettings = new(DomainSettings)
	}
	d := c.DomainSettings
	d.JoinSources = append(d.JoinSources, JoinAuthSource{ResourceSource, j.AuthID})
	return j
}

// NewJoinAuthToRemove selects an existing join resource for removal.
func NewJoinAuthToRemove(id string) *JoinAuth { return &JoinAuth{IntentValue: Removed, AuthID: id} }

// SetAuth updates the domain join values in place.
func (j *JoinAuth) SetAuth(user, password string) *JoinAuth {
	if j.Auth == nil {
		j.Auth = new(JoinAuthValues)
	}
	j.Auth.Username, j.Auth.Password = user, password
	return j
}

// Validate checks the identity and required join fields.
func (j *JoinAuth) Validate() error {
	if err := validateID(j.IntentValue, j.AuthID, "AuthID"); err != nil || j.IntentValue == Removed {
		return err
	}
	switch {
	case j.Auth == nil:
		return errors.New("missing Auth parameters")
	case j.Auth.Username == "":
		return errors.New("missing Username")
	case j.Auth.Password == "":
		return errors.New("missing Password")
	}
	return nil
}

// UserInfo is a local SMB user. Its JSON includes the password.
type UserInfo struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

// GroupInfo names a local group.
type GroupInfo struct {
	Name string `json:"name"`
}

// UsersAndGroupsValues contains a local account database.
type UsersAndGroupsValues struct {
	Users  []UserInfo  `json:"users,omitempty"`
	Groups []GroupInfo `json:"groups"`
}

// UsersAndGroups identifies a set of local accounts.
type UsersAndGroups struct {
	IntentValue     Intent                `json:"intent"`
	UsersGroupsID   string                `json:"users_groups_id"`
	Values          *UsersAndGroupsValues `json:"values,omitempty"`
	LinkedToCluster string                `json:"linked_to_cluster,omitempty"`
}

// NewUsersAndGroups prepares an empty local account set.
func NewUsersAndGroups(id string) *UsersAndGroups {
	return &UsersAndGroups{IntentValue: Present, UsersGroupsID: id, Values: new(UsersAndGroupsValues)}
}

// NewLinkedUsersAndGroups creates a set and adds its reference to the cluster.
func NewLinkedUsersAndGroups(c *Cluster) *UsersAndGroups {
	u := NewUsersAndGroups(randName(c.ClusterID))
	u.LinkedToCluster = c.ClusterID
	c.UserGroupSettings = append(c.UserGroupSettings, UserGroupSource{ResourceSource, u.UsersGroupsID})
	return u
}

// NewUsersAndGroupsToRemove selects an account set for deletion.
func NewUsersAndGroupsToRemove(id string) *UsersAndGroups {
	return &UsersAndGroups{IntentValue: Removed, UsersGroupsID: id}
}

// SetValues retains the supplied slices and returns the updated resource.
func (u *UsersAndGroups) SetValues(users []UserInfo, groups []GroupInfo) *UsersAndGroups {
	if u.Values == nil {
		u.Values = new(UsersAndGroupsValues)
	}
	u.Values.Users, u.Values.Groups = users, groups
	return u
}

// Validate requires at least one user for a present resource.
func (u *UsersAndGroups) Validate() error {
	if err := validateID(u.IntentValue, u.UsersGroupsID, "UsersGroupsID"); err != nil || u.IntentValue == Removed {
		return err
	}
	if u.Values == nil {
		return errors.New("missing Values parameter")
	}
	if len(u.Values.Users) == 0 {
		return errors.New("no Users defined")
	}
	return nil
}

// TLSContent identifies the role of a TLS resource.
type TLSContent string

const (
	TLSCert   TLSContent = "cert"
	TLSKey    TLSContent = "key"
	TLSCACert TLSContent = "ca-cert"
)

// TLSCredential contains TLS data for an SMB service. Its JSON includes Value.
type TLSCredential struct {
	IntentValue     Intent     `json:"intent"`
	TLSCredentialID string     `json:"tls_credential_id"`
	CredentialType  TLSContent `json:"credential_type"`
	Value           string     `json:"value,omitempty"`
	LinkedToCluster string     `json:"linked_to_cluster,omitempty"`
}

// NewTLSCredential prepares an empty TLS resource.
func NewTLSCredential(id string) *TLSCredential {
	return &TLSCredential{IntentValue: Present, TLSCredentialID: id}
}

// NewTLSCredentialToRemove targets a TLS resource for deletion.
func NewTLSCredentialToRemove(id string) *TLSCredential {
	return &TLSCredential{IntentValue: Removed, TLSCredentialID: id}
}

// NewLinkedTLSCredential restricts a new resource to the given cluster.
func NewLinkedTLSCredential(c *Cluster) *TLSCredential {
	r := NewTLSCredential(randName(c.ClusterID))
	r.LinkedToCluster = c.ClusterID
	return r
}

// SetIntent changes the desired resource state.
func (r *TLSCredential) SetIntent(i Intent) { r.IntentValue = i }

// Set assigns the role and content and returns the updated resource.
func (r *TLSCredential) Set(kind TLSContent, value string) *TLSCredential {
	r.CredentialType, r.Value = kind, value
	return r
}

// Validate checks the content role and presence of the value.
func (r *TLSCredential) Validate() error {
	if err := validateID(r.IntentValue, r.TLSCredentialID, "TLSCredentialID"); err != nil || r.IntentValue == Removed {
		return err
	}
	switch r.CredentialType {
	case TLSCert, TLSKey, TLSCACert:
	case "":
		return errors.New("missing CredentialType")
	default:
		return errors.New("invalid CredentialType")
	}
	if r.Value == "" {
		return errors.New("missing Value")
	}
	return nil
}
