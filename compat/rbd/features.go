// Package rbd provides go-ceph compatible RBD feature masks, names and image options.
// Image I/O is not yet available.
package rbd

// Image feature bits from Ceph v20.2.4, src/include/rbd/features.h.
const (
	FeatureLayering uint64 = 1 << iota
	FeatureStripingV2
	FeatureExclusiveLock
	FeatureObjectMap
	FeatureFastDiff
	FeatureDeepFlatten
	FeatureJournaling
	FeatureDataPool
	FeatureOperations
	FeatureMigrating
	featureNonPrimary
	featureDirtyCache
)

// Feature names accepted by FeatureSetFromNames.
const (
	FeatureNameLayering      = "layering"
	FeatureNameStripingV2    = "striping"
	FeatureNameExclusiveLock = "exclusive-lock"
	FeatureNameObjectMap     = "object-map"
	FeatureNameFastDiff      = "fast-diff"
	FeatureNameDeepFlatten   = "deep-flatten"
	FeatureNameJournaling    = "journaling"
	FeatureNameDataPool      = "data-pool"
	FeatureNameOperations    = "operations"
	FeatureNameMigrating     = "migrating"
)

// Legacy go-ceph aliases and Tentacle feature masks.
const (
	RbdFeatureLayering        = FeatureLayering
	RbdFeatureStripingV2      = FeatureStripingV2
	RbdFeatureExclusiveLock   = FeatureExclusiveLock
	RbdFeatureObjectMap       = FeatureObjectMap
	RbdFeatureFastDiff        = FeatureFastDiff
	RbdFeatureDeepFlatten     = FeatureDeepFlatten
	RbdFeatureJournaling      = FeatureJournaling
	RbdFeatureDataPool        = FeatureDataPool
	RbdFeaturesDefault        = FeatureLayering | FeatureExclusiveLock | FeatureObjectMap | FeatureFastDiff | FeatureDeepFlatten
	RbdFeaturesIncompatible   = FeatureLayering | FeatureStripingV2 | FeatureDataPool | featureDirtyCache
	RbdFeaturesSingleClient   = FeatureExclusiveLock | FeatureObjectMap | FeatureFastDiff | FeatureJournaling | featureDirtyCache
	RbdFeaturesMutable        = RbdFeaturesSingleClient | featureNonPrimary
	RbdFeaturesRwIncompatible = RbdFeaturesIncompatible | RbdFeaturesMutable | FeatureDeepFlatten | FeatureOperations | FeatureMigrating
)

// FeatureSet holds the feature bits of an RBD image.
type FeatureSet uint64

var featureNames = [...]string{
	FeatureNameLayering,
	FeatureNameStripingV2,
	FeatureNameExclusiveLock,
	FeatureNameObjectMap,
	FeatureNameFastDiff,
	FeatureNameDeepFlatten,
	FeatureNameJournaling,
	FeatureNameDataPool,
	FeatureNameOperations,
	FeatureNameMigrating,
}

// FeatureSetFromNames combines known names, ignoring duplicates and unknown names.
func FeatureSetFromNames(names []string) FeatureSet {
	var mask FeatureSet
	for _, name := range names {
		for bit, known := range featureNames {
			if name == known {
				mask |= 1 << bit
				break
			}
		}
	}
	return mask
}

// Names lists known features in ascending bit order.
func (fs *FeatureSet) Names() []string {
	names := []string{}
	for bit, name := range featureNames {
		if *fs&(1<<bit) != 0 {
			names = append(names, name)
		}
	}
	return names
}
