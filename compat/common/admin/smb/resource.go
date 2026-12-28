package smb

import "encoding/json"

// Type returns the Cluster resource kind.
func (*Cluster) Type() ResourceType { return ClusterType }

// Intent returns the desired state.
func (r *Cluster) Intent() Intent { return r.IntentValue }

// Identity returns the fully qualified reference.
func (r *Cluster) Identity() ResourceRef { return ResourceID{r.Type(), r.ClusterID} }

// MarshalJSON includes the resource type discriminator.
func (r *Cluster) MarshalJSON() ([]byte, error) {
	type fields Cluster
	return json.Marshal(struct {
		Kind ResourceType `json:"resource_type"`
		*fields
	}{r.Type(), (*fields)(r)})
}

// Type returns the Share resource kind.
func (*Share) Type() ResourceType { return ShareType }

// Intent returns the desired state.
func (r *Share) Intent() Intent { return r.IntentValue }

// Identity returns the fully qualified reference.
func (r *Share) Identity() ResourceRef { return ChildResourceID{r.Type(), r.ClusterID, r.ShareID} }

// MarshalJSON includes the resource type discriminator.
func (r *Share) MarshalJSON() ([]byte, error) {
	type fields Share
	return json.Marshal(struct {
		Kind ResourceType `json:"resource_type"`
		*fields
	}{r.Type(), (*fields)(r)})
}

// Type returns the JoinAuth resource kind.
func (*JoinAuth) Type() ResourceType { return JoinAuthType }

// Intent returns the desired state.
func (r *JoinAuth) Intent() Intent { return r.IntentValue }

// Identity returns the fully qualified reference.
func (r *JoinAuth) Identity() ResourceRef { return ResourceID{r.Type(), r.AuthID} }

// MarshalJSON includes the resource type discriminator.
func (r *JoinAuth) MarshalJSON() ([]byte, error) {
	type fields JoinAuth
	return json.Marshal(struct {
		Kind ResourceType `json:"resource_type"`
		*fields
	}{r.Type(), (*fields)(r)})
}

// Type returns the UsersAndGroups resource kind.
func (*UsersAndGroups) Type() ResourceType { return UsersAndGroupsType }

// Intent returns the desired state.
func (r *UsersAndGroups) Intent() Intent { return r.IntentValue }

// Identity returns the fully qualified reference.
func (r *UsersAndGroups) Identity() ResourceRef { return ResourceID{r.Type(), r.UsersGroupsID} }

// MarshalJSON includes the resource type discriminator.
func (r *UsersAndGroups) MarshalJSON() ([]byte, error) {
	type fields UsersAndGroups
	return json.Marshal(struct {
		Kind ResourceType `json:"resource_type"`
		*fields
	}{r.Type(), (*fields)(r)})
}

// Type returns the TLSCredential resource kind.
func (*TLSCredential) Type() ResourceType { return TLSCredentialType }

// Intent returns the desired state.
func (r *TLSCredential) Intent() Intent { return r.IntentValue }

// Identity returns the fully qualified reference.
func (r *TLSCredential) Identity() ResourceRef { return ResourceID{r.Type(), r.TLSCredentialID} }

// MarshalJSON includes the resource type discriminator.
func (r *TLSCredential) MarshalJSON() ([]byte, error) {
	type fields TLSCredential
	return json.Marshal(struct {
		Kind ResourceType `json:"resource_type"`
		*fields
	}{r.Type(), (*fields)(r)})
}
