package rbd

import (
	"strings"
	"testing"
)

func TestImageOptions(t *testing.T) {
	o := NewRbdImageOptions()
	defer o.Destroy()
	for k := ImageOption(0); k <= 13; k++ {
		if set, err := o.IsSet(k); err != nil || set || o.Unset(k) == nil {
			t.Fatalf("absent %d", k)
		}
		if k == 7 || k == 10 {
			if o.SetString(k, "data\x00ignored") != nil || o.SetUint64(k, 1) == nil {
				t.Fatal(k)
			}
			if got, err := o.GetString(k); err != nil || got != "data" {
				t.Fatal(got, err)
			}
			if _, err := o.GetUint64(k); err == nil {
				t.Fatal(k)
			}
		} else {
			if o.SetUint64(k, ^uint64(0)) != nil || o.SetUint64(k, 0) != nil || o.SetString(k, "") == nil {
				t.Fatal(k)
			}
			if n, err := o.GetUint64(k); err != nil || n != 0 {
				t.Fatal(n, err)
			}
			if _, err := o.GetString(k); err == nil {
				t.Fatal(k)
			}
		}
		if set, err := o.IsSet(k); err != nil || !set || o.IsEmpty() || o.Unset(k) != nil || !o.IsEmpty() {
			t.Fatal(k)
		}
	}
	for _, k := range []ImageOption{-1, 14} {
		if _, err := o.IsSet(k); err == nil || o.SetUint64(k, 0) == nil || o.SetString(k, "") == nil || o.Unset(k) == nil {
			t.Fatal(k)
		}
	}
}

func TestOptionStringLimit(t *testing.T) {
	o := NewRbdImageOptions()
	const k = ImageOptionDataPool
	for _, n := range []int{(1 << 18) - 1, 1 << 18} {
		s := strings.Repeat("x", n)
		if err := o.SetString(k, s); err != nil {
			t.Fatal(err)
		}
		got, err := o.GetString(k)
		if n < 1<<18 && (got != s || err != nil) || n == 1<<18 && err == nil {
			t.Fatal(n, err)
		}
	}
	o.Clear()
	if !o.IsEmpty() {
		t.Fatal("clear retained data")
	}
	if _, err := o.GetString(k); err == nil {
		t.Fatal("read absent option")
	}
	o.Destroy()
	if o.SetString(k, "data") == nil {
		t.Fatal("used destroyed options")
	}
}
