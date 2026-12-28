package smb

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// ResourceTypeKey and IntentKey identify the common wire fields.
const (
	ResourceTypeKey = "resource_type"
	IntentKey       = "intent"
)

// GenericIdentityKind extracts a resource reference from JSON fields.
type GenericIdentityKind interface {
	Identity(map[string]any) ResourceRef
}

// TopIdentityKind selects a single ID field.
type TopIdentityKind struct{ IDKey string }

// ChildIdentityKind selects a parent and child ID.
type ChildIdentityKind struct {
	ParentIDKey string
	IDKey       string
}

func str(values map[string]any, key string) string {
	s, _ := values[key].(string)
	return s
}

// Identity reads the top-level ID.
func (k TopIdentityKind) Identity(m map[string]any) ResourceRef {
	return ResourceID{ResourceType(str(m, ResourceTypeKey)), str(m, k.IDKey)}
}

// Identity reads the parent and child IDs.
func (k ChildIdentityKind) Identity(m map[string]any) ResourceRef {
	return ChildResourceID{ResourceType(str(m, ResourceTypeKey)), str(m, k.ParentIDKey), str(m, k.IDKey)}
}

// GuessIdentityKind recognizes one or two fields ending in _id. For a child,
// cluster_id takes precedence as the parent.
func GuessIdentityKind(m map[string]any) (GenericIdentityKind, error) {
	var ids []string
	for key := range m {
		if strings.HasSuffix(key, "_id") {
			ids = append(ids, key)
		}
	}
	switch len(ids) {
	case 1:
		return TopIdentityKind{ids[0]}, nil
	case 2:
		slices.Sort(ids)
		if ids[1] == "cluster_id" {
			ids[0], ids[1] = ids[1], ids[0]
		}
		return ChildIdentityKind{ids[0], ids[1]}, nil
	}
	return nil, fmt.Errorf("cannot infer identity from %d ID fields", len(ids))
}

// GenericResource retains fields that have no typed representation.
type GenericResource struct {
	Values map[string]any
	IDKind GenericIdentityKind
}

// Type reads resource_type.
func (g *GenericResource) Type() ResourceType { return ResourceType(str(g.Values, ResourceTypeKey)) }

// Intent defaults to Present for a missing intent.
func (g *GenericResource) Intent() Intent {
	value := str(g.Values, IntentKey)
	if value == "" {
		return Present
	}
	return Intent(value)
}

// Identity uses IDKind or infers a reference from the ID fields.
func (g *GenericResource) Identity() ResourceRef {
	kind := g.IDKind
	if kind == nil {
		kind, _ = GuessIdentityKind(g.Values)
	}
	if kind == nil {
		return g.Type()
	}
	return kind.Identity(g.Values)
}

// Validate checks the resource kind, intent and identity shape.
func (g *GenericResource) Validate() error {
	if g.Type() == "" {
		return fmt.Errorf("%w: resource_type not set", ErrUnknownResourceType)
	}
	if i := g.Intent(); i != Present && i != Removed {
		return fmt.Errorf("invalid intent %s", i)
	}
	_, err := GuessIdentityKind(g.Values)
	return err
}

// MarshalJSON writes the resource fields directly.
func (g *GenericResource) MarshalJSON() ([]byte, error) { return json.Marshal(g.Values) }

// UnmarshalJSON replaces the fields and infers an identity.
func (g *GenericResource) UnmarshalJSON(raw []byte) error {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return err
	}
	kind, err := GuessIdentityKind(m)
	if err == nil {
		g.Values, g.IDKind = m, kind
	}
	return err
}

// Convert converts to a known type, dropping fields that type cannot represent.
func (g *GenericResource) Convert() (Resource, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}
	raw, err := g.MarshalJSON()
	if err != nil {
		return nil, err
	}
	return decodeResource(raw, false)
}

// ToGeneric creates a separate JSON representation of r.
func ToGeneric(r Resource) (*GenericResource, error) {
	raw, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	var result GenericResource
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func decodeResource(raw []byte, generic bool) (Resource, error) {
	var r Resource
	if generic {
		r = new(GenericResource)
	} else {
		var head struct {
			Kind ResourceType `json:"resource_type"`
		}
		if err := json.Unmarshal(raw, &head); err != nil {
			return nil, err
		}
		switch head.Kind {
		case ClusterType:
			r = new(Cluster)
		case ShareType:
			r = new(Share)
		case JoinAuthType:
			r = new(JoinAuth)
		case UsersAndGroupsType:
			r = new(UsersAndGroups)
		case TLSCredentialType:
			r = new(TLSCredential)
		default:
			return nil, fmt.Errorf("%w: %s", ErrUnknownResourceType, head.Kind)
		}
	}
	if err := json.Unmarshal(raw, r); err != nil {
		return nil, err
	}
	return r, nil
}
