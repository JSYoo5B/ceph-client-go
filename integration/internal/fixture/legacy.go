// Package fixture creates isolated clusters for object I/O tests.
package fixture

import (
	"context"
	"testing"
	"time"

	"github.com/JSYoo5B/ceph-testcontainers-go/ceph"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Legacy starts a three-OSD Tentacle cluster with straw buckets and registers cleanup.
func Legacy(t *testing.T, ctx context.Context, auth ceph.AuthConfig) *ceph.Container {
	t.Helper()
	cluster, err := ceph.Run(ctx, "quay.io/ceph/ceph:v20.2.4", ceph.WithAuthConfig(auth), ceph.WithClusterConfig(ceph.ClusterConfig{}.WithMonitorCount(1).WithManagerCount(1).WithOSDCount(3)))
	if cluster != nil {
		t.Cleanup(func() {
			stop, end := context.WithTimeout(context.Background(), time.Minute)
			defer end()
			if err := cluster.Terminate(stop); err != nil {
				t.Error(err)
			}
		})
	}
	check(t, err)
	// Only this disposable cluster uses a straw map. Changing tunables
	// alone leaves the default straw2 bucket feature requirement in place.
	controlNode, err := cluster.ControlContainer(ctx)
	check(t, err)
	const legacy = `tunable choose_local_tries 2
tunable choose_local_fallback_tries 5
tunable choose_total_tries 19
tunable chooseleaf_descend_once 0
tunable chooseleaf_vary_r 0
tunable chooseleaf_stable 0
tunable straw_calc_version 0
device 0 osd.0
device 1 osd.1
device 2 osd.2
type 0 osd
type 10 root
root default {
    id -1
    alg straw
    hash 0
    item osd.0 weight 1.00000
    item osd.1 weight 1.00000
    item osd.2 weight 1.00000
}
rule replicated_rule {
    id 0
    type replicated
    step take default
    step choose firstn 0 type osd
    step emit
}
`
	check(t, controlNode.CopyToContainer(ctx, []byte(legacy), "/tmp/legacy.txt", 0600))
	code, _, err := controlNode.Exec(ctx, []string{"crushtool", "-c", "/tmp/legacy.txt", "-o", "/tmp/legacy.bin"})
	check(t, err)
	if code != 0 {
		t.Fatalf("crushtool exit %d", code)
	}
	_, err = cluster.Ceph(ctx, "osd", "setcrushmap", "-i", "/tmp/legacy.bin")
	check(t, err)
	return cluster
}
