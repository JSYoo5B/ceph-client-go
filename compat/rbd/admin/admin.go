// Package admin exposes go-ceph RBD management commands through Ceph Manager.
// These operations require the rbd_support module on the manager.
package admin

import "github.com/JSYoo5B/ceph-client-go/compat/common/commands"

// RBDAdmin provides access to RBD tasks and schedules.
type RBDAdmin struct{ conn commands.RadosCommander }

// NewFromConn borrows conn for administration. Its caller owns shutdown.
func NewFromConn(conn commands.RadosCommander) *RBDAdmin { return &RBDAdmin{conn: conn} }

// ImageSpec identifies an image by name, or by ID for trash removal.
type ImageSpec struct{ spec string }

// NewImageSpec qualifies image with an optional pool and namespace.
// A missing pool selects the default pool and ignores namespace.
func NewImageSpec(pool, namespace, image string) ImageSpec {
	if pool == "" {
		return NewRawImageSpec(image)
	}
	return NewRawImageSpec(qualified(pool, namespace, image))
}

// NewRawImageSpec preserves the entire image specification as supplied.
func NewRawImageSpec(spec string) ImageSpec { return ImageSpec{spec: spec} }

// LevelSpec identifies the scope of a mirror snapshot schedule.
type LevelSpec struct{ spec string }

// NewLevelSpec scopes a schedule to a pool, namespace or image.
// An empty image produces a trailing slash.
func NewLevelSpec(pool, namespace, image string) LevelSpec {
	return NewRawLevelSpec(qualified(pool, namespace, image))
}

// NewRawLevelSpec preserves a level specification, including the empty global scope.
func NewRawLevelSpec(spec string) LevelSpec { return LevelSpec{spec: spec} }

func qualified(pool, namespace, image string) string {
	if namespace != "" {
		pool += "/" + namespace
	}
	return pool + "/" + image
}

func request(op string) map[string]string {
	return map[string]string{"prefix": "rbd " + op, "format": "json"}
}
