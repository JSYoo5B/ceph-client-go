package rbd

import (
	"slices"
	"testing"
)

func TestFeatureNames(t *testing.T) {
	names := []string{"layering", "striping", "exclusive-lock", "object-map", "fast-diff", "deep-flatten", "journaling", "data-pool", "operations", "migrating"}
	for i, name := range names {
		mask := FeatureSetFromNames([]string{name, name, "unknown"})
		if mask != 1<<i || !slices.Equal(mask.Names(), []string{name}) {
			t.Errorf("%s: %#x %v", name, mask, mask.Names())
		}
	}
	mask := FeatureSet(1 << 63)
	if got := mask.Names(); got == nil || len(got) != 0 {
		t.Fatalf("unknown bits: %#v", got)
	}
	mask |= FeatureSetFromNames(names)
	if !slices.Equal(mask.Names(), names) {
		t.Fatal(mask.Names())
	}
}

func TestTentacleMasks(t *testing.T) {
	if RbdFeaturesDefault != 0x3d || RbdFeaturesIncompatible != 0x883 || RbdFeaturesRwIncompatible != 0xfff || RbdFeaturesMutable != 0xc5c || RbdFeaturesSingleClient != 0x85c {
		t.Fatal("unexpected Tentacle feature mask")
	}
}
