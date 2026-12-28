# Client roadmap

## First goal — go-ceph compatibility

Packages under `compat/` follow the corresponding import suffix and package
name in go-ceph v0.43.0. Keep the exported signatures that can be supported
in pure Go. Leave APIs that require native C handles out of the compatibility
surface. Keep this layer available as the independent API grows.

Start with connection setup, configuration, errors and monitor commands.
Extend the control path to manager commands and cluster administration.
For object access, build the routing and completion machinery before exposing
pool I/O. Add compound operations, metadata, snapshots and notifications as
their semantics become available. Build image and filesystem operations on
the same object path. HTTP-based RGW administration can proceed independently.

Check signatures against the reference source and compile representative
callers. Check behavior separately, including error codes, ownership, shutdown,
partial results and lost replies. For cluster operations, compare against a
stock Ceph cluster and verify changes independently. Tentacle is the first
integration target. A matching signature alone establishes no release support.

## Library boundaries

Place a helper with the library that owns the behavior it implements.
An existing workaround in the client does not rule out a convenience API
in that library. Keep client decisions here even when moving them down
would simplify the caller.

- [ceph-msgr-go](https://github.com/JSYoo5B/ceph-msgr-go) negotiates sessions,
  carries messages and validates replies. It can expose fields it already
  decodes, such as unscaled counters in a MON pool statistics reply.
- [ceph-crush-go](https://github.com/JSYoo5B/ceph-crush-go) decodes OSDMaps
  and computes placement for a supplied epoch. This includes the object hash,
  PG reduction and snapshot metadata encoded in that map.
- This client selects the map and target, manages request lifetimes and
  decides whether a retry is safe. It resolves pool names, builds commands,
  converts statistics and errors, and owns Go handles and compatibility
  tests. For example, RADOS selects the allocation counters based on
  `PerPool`, combines degraded and misplaced counts and rounds bytes to KiB.

## Objecter progress

The first [Objecter](objecter) path queries a committed map version and
decodes a full map from the monitor. It routes individual operations on
replicated pools. The [integration test](integration/objecter_test.go)
compares placement with Ceph and checks basic object I/O on a legacy map.

The next priority is OSD admission with default CRUSH features in
ceph-msgr-go. Keep the default-cluster probe alongside the legacy fixture.
Then cover changing primary intervals, backoff, connection replacement and
map subscriptions. Require evidence for safe resubmission before adding
automatic retries.

## Second goal — an independent Go API

Reserve top-level package paths for APIs designed around Go callers.
Use context.Context inside the implementation from the start. Compatibility
adapters supply defaults for calls without a context and translate handles,
results and errors. Keep unsettled contracts internal until there are concrete
callers. Independent packages must never depend on compatibility adapters.

The planned boundaries are as follows.

| Component | Responsibility |
| --- | --- |
| Shared client | Configuration, identity, connection ownership and shutdown. Allow control-only use without initializing object I/O. |
| Admin | Typed management operations and raw monitor, manager and targeted commands. |
| Public Objecter | Map selection, target selection from placement results, OSD connection reuse, request identity, budgets, retries and completion. |
| RADOS | Pool and namespace access, object operations and snapshots. |
| RBD | Image layout, striping, snapshots, cloning and locking. |
| CephFS | MDS sessions, capabilities and filesystem operations with file data routed through Objecter. |
| RGW Admin | HTTP management with its own transport lifecycle. |

Objecter combines placement results with request history. Verify routing
against stock Ceph at the same map epoch before relying on it for writes.

Remote calls in the independent API should accept a context and make resource
ownership explicit. Cancellation can stop a caller waiting after a request
has reached the server. Preserve uncertainty about execution when there is
no evidence that resubmission is safe.
