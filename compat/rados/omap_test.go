package rados

import "testing"

func TestOmapPage(t *testing.T) {
	page := []byte{1, 0, 0, 0, 1, 0, 0, 0, 'b', 1, 0, 0, 0, 7, 1}
	entries, more, err := decodePage(page, "a", "b", 1)
	if err != nil || !more || len(entries) != 1 || entries[0].Key != "b" || entries[0].Value[0] != 7 {
		t.Fatal(entries, more, err)
	}
	for i := range page {
		if _, _, err := decodePage(page[:i], "", "", 1); err == nil {
			t.Fatal(i)
		}
	}
	for _, tc := range []struct {
		data          []byte
		after, prefix string
		limit         uint64
	}{
		{page, "b", "", 1}, {page, "", "x", 1}, {page, "", "", 0}, {[]byte{0, 0, 0, 0, 1}, "", "", 1},
		{append(page, 1), "", "", 1}, {[]byte{255, 255, 255, 255}, "", "", 10},
	} {
		if _, _, err := decodePage(tc.data, tc.after, tc.prefix, tc.limit); err == nil {
			t.Fatal(tc)
		}
	}
}
