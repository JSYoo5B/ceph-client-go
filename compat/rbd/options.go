package rbd

import (
	"fmt"
	"strings"

	"github.com/JSYoo5B/ceph-client-go/internal/errutil"
)

// ImageOption identifies a librbd image option.
type ImageOption int32

// Image option keys from Ceph v20.2.4, src/include/rbd/librbd.h.
const (
	ImageOptionFormat            = 0
	ImageOptionFeatures          = 1
	ImageOptionOrder             = 2
	ImageOptionStripeUnit        = 3
	ImageOptionStripeCount       = 4
	ImageOptionJournalOrder      = 5
	ImageOptionJournalSplayWidth = 6
	ImageOptionJournalPool       = 7
	ImageOptionFeaturesSet       = 8
	ImageOptionFeaturesClear     = 9
	ImageOptionDataPool          = 10
	ImageOptionFlatten           = 11
	ImageOptionCloneFormat       = 12
	ImageOptionMirrorImageMode   = 13
)

// Legacy option names.
const (
	RbdImageOptionFormat            = ImageOptionFormat
	RbdImageOptionFeatures          = ImageOptionFeatures
	RbdImageOptionOrder             = ImageOptionOrder
	RbdImageOptionStripeUnit        = ImageOptionStripeUnit
	RbdImageOptionStripeCount       = ImageOptionStripeCount
	RbdImageOptionJournalOrder      = ImageOptionJournalOrder
	RbdImageOptionJournalSplayWidth = ImageOptionJournalSplayWidth
	RbdImageOptionJournalPool       = ImageOptionJournalPool
	RbdImageOptionFeaturesSet       = ImageOptionFeaturesSet
	RbdImageOptionFeaturesClear     = ImageOptionFeaturesClear
	RbdImageOptionDataPool          = ImageOptionDataPool
)

// Deprecated: use ImageOption.
type RbdImageOption = ImageOption

// Deprecated: use ImageOptions.
type RbdImageOptions = ImageOptions

// ImageOptions stores image configuration. Use NewRbdImageOptions to initialize it.
// Callers must serialize changes.
type ImageOptions struct {
	values map[ImageOption]any
}

// NewRbdImageOptions allocates an empty option set.
func NewRbdImageOptions() *ImageOptions {
	return &ImageOptions{values: make(map[ImageOption]any)}
}

// Destroy releases all values and invalidates the option set.
func (o *ImageOptions) Destroy() { o.values = nil }

func (o *ImageOptions) valid(k ImageOption) bool {
	return o != nil && o.values != nil && k >= ImageOptionFormat && k <= ImageOptionMirrorImageMode
}

func (k ImageOption) isString() bool {
	return k == ImageOptionDataPool || k == ImageOptionJournalPool
}

func optionError(code int, action string, k ImageOption) error {
	err := errutil.GetError("rbd", -code)
	if code == errutil.ENOENT {
		err = ErrNotFound
	}
	return fmt.Errorf("%w, could not %s option %d", err, action, k)
}

// SetString sets a journal or data pool name up to the first NUL byte.
func (o *ImageOptions) SetString(k ImageOption, value string) error {
	if !o.valid(k) || !k.isString() {
		return optionError(errutil.EINVAL, "set", k)
	}
	name, _, _ := strings.Cut(value, "\x00")
	o.values[k] = name
	return nil
}

// SetUint64 sets a numeric option, including an explicit zero.
func (o *ImageOptions) SetUint64(k ImageOption, value uint64) error {
	if !o.valid(k) || k.isString() {
		return optionError(errutil.EINVAL, "set", k)
	}
	o.values[k] = value
	return nil
}

func (o *ImageOptions) get(k ImageOption, str bool) (any, error) {
	if !o.valid(k) || k.isString() != str {
		return nil, optionError(errutil.EINVAL, "get", k)
	}
	v, ok := o.values[k]
	if !ok {
		return nil, optionError(errutil.ENOENT, "get", k)
	}
	return v, nil
}

// GetString reads a pool name within go-ceph's 256 KiB buffer limit.
func (o *ImageOptions) GetString(k ImageOption) (string, error) {
	v, err := o.get(k, true)
	if err != nil {
		return "", err
	}
	s := v.(string)
	if len(s) >= 1<<18 {
		return "", optionError(errutil.E2BIG, "get", k)
	}
	return s, nil
}

// GetUint64 reads a numeric option.
func (o *ImageOptions) GetUint64(k ImageOption) (uint64, error) {
	v, err := o.get(k, false)
	if err != nil {
		return 0, err
	}
	return v.(uint64), nil
}

// IsSet reports whether a valid option has an explicit value.
func (o *ImageOptions) IsSet(k ImageOption) (bool, error) {
	if !o.valid(k) {
		return false, optionError(errutil.EINVAL, "check", k)
	}
	_, ok := o.values[k]
	return ok, nil
}

// Unset removes one option and fails if it was absent.
func (o *ImageOptions) Unset(k ImageOption) error {
	if !o.valid(k) {
		return optionError(errutil.EINVAL, "unset", k)
	}
	if _, ok := o.values[k]; !ok {
		return optionError(errutil.ENOENT, "unset", k)
	}
	delete(o.values, k)
	return nil
}

// Clear removes all options and leaves the set usable.
func (o *ImageOptions) Clear() { clear(o.values) }

// IsEmpty reports whether the set contains no explicit values.
func (o *ImageOptions) IsEmpty() bool { return len(o.values) == 0 }
