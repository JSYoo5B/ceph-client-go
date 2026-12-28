// Package smb manages Ceph SMB resources. Treat resource JSON and detailed
// results as sensitive when they contain user or domain configuration.
package smb

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

// Intent specifies the desired resource state.
type Intent string

const (
	Present Intent = "present"
	Removed Intent = "removed"
)

// ResourceType identifies a class of SMB resources.
type ResourceType string

const (
	ClusterType        ResourceType = "ceph.smb.cluster"
	ShareType          ResourceType = "ceph.smb.share"
	JoinAuthType       ResourceType = "ceph.smb.join.auth"
	UsersAndGroupsType ResourceType = "ceph.smb.usersgroups"
	TLSCredentialType  ResourceType = "ceph.smb.tls.credential"
)

// ResourceRef names a type, an individual resource or a child of another resource.
type ResourceRef interface {
	Type() ResourceType
	String() string
}

// Resource describes a desired configuration sent to the SMB module.
type Resource interface {
	Type() ResourceType
	Identity() ResourceRef
	Intent() Intent
	Validate() error
}

// Type returns the resource kind itself.
func (t ResourceType) Type() ResourceType { return t }

// String returns the name recognized by the SMB module.
func (t ResourceType) String() string { return string(t) }

// ResourceID identifies a top-level resource.
type ResourceID struct {
	ResourceType ResourceType
	ID           string
}

// Type returns the resource kind.
func (id ResourceID) Type() ResourceType { return id.ResourceType }

// String returns the qualified resource name.
func (id ResourceID) String() string { return string(id.ResourceType) + "." + id.ID }

// ChildResourceID identifies a resource scoped by its parent.
type ChildResourceID struct {
	ResourceType ResourceType
	ParentID     string
	ID           string
}

// Type returns the child kind.
func (id ChildResourceID) Type() ResourceType { return id.ResourceType }

// String returns the qualified child name including its parent.
func (id ChildResourceID) String() string {
	return string(id.ResourceType) + "." + id.ParentID + "." + id.ID
}

// ErrUnknownResourceType indicates that typed decoding is unavailable.
var ErrUnknownResourceType = errors.New("unknown resource type")

func randName(prefix string) string {
	const letters = "bcdfghjklmnpqrstvwxyz"
	var suffix [8]byte
	for i := range suffix {
		suffix[i] = letters[rand.IntN(len(letters))]
	}
	return prefix[:min(len(prefix), 10)] + string(suffix[:])
}

func validateID(intent Intent, id, field string) error {
	if intent != Present && intent != Removed {
		return errors.New("missing or invalid intent")
	}
	if id == "" {
		return fmt.Errorf("missing %s", field)
	}
	return nil
}

// ValidateResources reports the first invalid resource and its index.
func ValidateResources(resources []Resource) error {
	for i, r := range resources {
		if r == nil {
			return fmt.Errorf("Resource #%d: nil", i)
		}
		if err := r.Validate(); err != nil {
			return fmt.Errorf("Resource #%d: %s: %w", i, r.Identity(), err)
		}
	}
	return nil
}
