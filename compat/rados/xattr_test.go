package rados

import (
	"bytes"
	"testing"
)

func TestDecodeAttrs(t *testing.T) {
	encoded := []byte{2, 0, 0, 0, 1, 0, 0, 0, 'a', 2, 0, 0, 0, 0, 255, 1, 0, 0, 0, 'b', 0, 0, 0, 0}
	m, err := decodeAttrs(encoded)
	if err != nil || len(m) != 2 || !bytes.Equal(m["a"], []byte{0, 255}) || len(m["b"]) != 0 {
		t.Fatal(m, err)
	}
	for i := range encoded {
		if attrs, err := decodeAttrs(encoded[:i]); attrs != nil || err == nil {
			t.Fatal(i)
		}
	}
	if _, err := decodeAttrs(append(encoded, 1)); err == nil {
		t.Fatal("trailing data")
	}
	encoded[19] = 'a'
	if _, err := decodeAttrs(encoded); err == nil {
		t.Fatal("duplicate name")
	}
	if _, err := decodeAttrs([]byte{255, 255, 255, 255}); err == nil {
		t.Fatal("oversized count")
	}
}
