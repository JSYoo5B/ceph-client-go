package rados

import (
	"context"
	"encoding/binary"
	"testing"

	"github.com/JSYoo5B/ceph-msgr-go/ceph/mon"
)

func statsRecord(version, compat byte, data []byte) []byte {
	return append(binary.LittleEndian.AppendUint32([]byte{version, compat}, uint32(len(data))), data...)
}

func TestPoolCounters(t *testing.T) {
	sum := make([]byte, 304)
	for i := range 11 {
		binary.LittleEndian.PutUint64(sum[i*8:], uint64(i+1))
	}
	binary.LittleEndian.PutUint64(sum[168:], 12)   // misplaced
	binary.LittleEndian.PutUint64(sum[176:], 1023) // hit set archive
	binary.LittleEndian.PutUint64(sum[280:], 1)    // omap
	collection := statsRecord(2, 2, append(statsRecord(20, 14, sum), 0, 0, 0, 0))
	legacy := append(append([]byte{4}, collection...), make([]byte, 16)...)
	store := make([]byte, 80)
	binary.LittleEndian.PutUint64(store[24:], 3072)
	binary.LittleEndian.PutUint64(store[64:], 1024)
	payload := append(collection, make([]byte, 24)...)
	payload = append(payload, statsRecord(1, 1, store)...)
	modern := statsRecord(7, 5, append(payload, 0, 0, 0, 0))
	for _, tc := range []struct {
		raw       []byte
		perPool   bool
		bytes, kb uint64
	}{
		{legacy, false, 1025, 2}, {modern, false, 1025, 2}, {modern, true, 4096, 4}, {legacy, true, 0, 0},
	} {
		want := PoolStat{tc.bytes, tc.kb, 2, 3, 4, 5, 7, 18, 8, 9, 10, 11}
		if got, err := poolCounters(tc.raw, tc.perPool); err != nil || got != want {
			t.Fatalf("v%d perPool=%v: %+v, %v", tc.raw[0], tc.perPool, got, err)
		}
		for i := range tc.raw {
			if _, err := poolCounters(tc.raw[:i], tc.perPool); err == nil {
				t.Fatalf("accepted v%d prefix %d", tc.raw[0], i)
			}
		}
	}
}

type statsSession struct {
	poolSession
	after  string
	report mon.PoolStatsResult
}

func (s *statsSession) PoolStats(_ context.Context, names []string) (mon.PoolStatsResult, error) {
	if len(names) != 1 || names[0] != "one" {
		panic("unexpected pool names")
	}
	s.reply = s.after
	return s.report, nil
}

func TestPoolStatsIdentity(t *testing.T) {
	const original = `[{"poolnum":3,"poolname":"one"}]`
	s := &statsSession{poolSession: poolSession{reply: original}, after: original}
	io := &IOContext{client: s, pool: 3}
	if got, err := io.GetPoolStats(); err != nil || got != (PoolStat{}) {
		t.Fatal(got, err)
	}
	s.report.Pools = map[string]mon.PoolStat{"one": {Raw: []byte{7}}}
	if _, err := io.GetPoolStats(); err == nil {
		t.Fatal("accepted malformed counters")
	}
	for _, s.after = range []string{`[{"poolnum":4,"poolname":"one"}]`, `[{"poolnum":3,"poolname":"two"}]`} {
		s.reply = original
		if _, err := io.GetPoolStats(); err != ErrNotFound {
			t.Fatal(err)
		}
	}
	io.Destroy()
	if _, err := io.GetPoolStats(); err != ErrInvalidIOContext {
		t.Fatal(err)
	}
}
