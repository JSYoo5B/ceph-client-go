# ceph-client-go

Connect to Ceph from Go without cgo, librados or a local Ceph installation.
This project is in early development. [compat/rados](compat/rados/doc.go)
supports monitor, manager, OSD and PG commands, monitor pings, cluster statistics
and pool lookups. Pool lookups make a monitor request for each call and
require permission to run `osd lspools`. `MakePool` also requires `osd pool create`
and uses monitor defaults. It rejects existing names at lookup, but concurrent
creators can both receive success.

`OpenIOContext` binds the numeric pool ID to the current session.
`GetPoolStats` reports pool-wide counters, including allocated bytes and
read and write counts. Monitor reports can lag object I/O. Named pool
snapshots use monitor pool operations. A successful reply acknowledges the
monitor change. OSDs may still be catching up. Snapshot queries require
`osd pool ls detail`. Destroy the handle when done.

The RADOS connection implements the [command interfaces](compat/common/commands/interfaces.go).

The same connection can be passed to `NewFromConn` in the administration packages
for [manager modules](compat/common/admin/manager), [NFS exports](compat/common/admin/nfs),
[NVMe-oF gateways](compat/common/admin/nvmegw), the [OSD blocklist](compat/common/admin/osd),
[SMB resources](compat/common/admin/smb),
[RBD tasks and mirror schedules](compat/rbd/admin) and
[CephFS volumes, snapshots and mirroring](compat/cephfs/admin).
The caller owns the connection and shuts it down after all users finish.
[compat/rbd](compat/rbd) supports image options and feature mask conversion.
Image I/O is still under development.
[compat/cephfs](compat/cephfs) provides metadata types and user credentials.
Mounts and file I/O are still planned.

[compat/common/log](compat/common/log) accepts optional warning and debug
handlers for RADOS shutdown diagnostics. Both are silent by default.

The [command builder](compat/common/commands/builder) can query a monitor
or manager for command descriptions, match a prefix and encode typed arguments.

[RGW Admin](compat/rgw/admin) uses HTTP independently of RADOS. Pass a gateway
URL without the `/admin` suffix, an access key, a secret key and an optional
HTTP client to `admin.New`. Each operation accepts a context. Use HTTPS and
keep request URLs and response bodies out of logs.

## Getting started

Use Go 1.25 or later. Before the first release, install from main.

```sh
go get github.com/JSYoo5B/ceph-client-go/compat/rados@main
```

The following function queries cluster status. Pass a comma-separated list of
msgr2 monitor addresses (for example, `192.0.2.1:3300`), the client name without
`client.`, and its base64 CephX key. Supply the key from your secret store.

```go
package example

import "github.com/JSYoo5B/ceph-client-go/compat/rados"

func Status(monitors, user, key string) ([]byte, string, error) {
    conn, err := rados.NewConnWithUser(user)
    if err != nil {
        return nil, "", err
    }
    if err := conn.SetConfigOption("mon_host", monitors); err != nil {
        return nil, "", err
    }
    if err := conn.SetConfigOption("key", key); err != nil {
        return nil, "", err
    }
    if err := conn.Connect(); err != nil {
        return nil, "", err
    }
    defer conn.Shutdown()
    return conn.MonCommand([]byte(`{"prefix":"status","format":"json"}`))
}
```

Alternatively, call `ReadConfigFile` before connecting. The supported subset
is `mon_host`, `fsid`, `key` and `keyring` in the global, client and selected
client sections. Provide a single explicit keyring path if using a keyring.
An inline key takes precedence. Use a minimal client file because unsupported
settings in applicable sections are rejected. A configured FSID pins the
expected cluster identity.

A command can return output and a status message even on error. It has no
caller-supplied deadline. If a reply is lost, the monitor may have executed
the command. Check the outcome before repeating a change.

## Migrating from go-ceph

Replace `github.com/ceph/go-ceph/rados` with
`github.com/JSYoo5B/ceph-client-go/compat/rados`. The same change applies to
early users of `github.com/JSYoo5B/ceph-client-go/rados`. The package name
stays `rados`. Update all packages that exchange connection handles together,
since types from different import paths have distinct identities.

Compatibility covers a subset of [go-ceph v0.43.0](https://github.com/ceph/go-ceph/tree/v0.43.0).
Unsupported symbols are absent so callers find missing APIs at compile time.
Use `go doc -all ./compat/rados` in a checkout for the current API and its
limits.

## Experimental object I/O

**Default Tentacle OSDs reject the current Messenger feature set.** The
monitor can provide a usable full map even when a later OSD connection fails
with `ceph.ErrFeatures`. Object I/O has been tested on isolated Tentacle
clusters with legacy CRUSH tunables, straw buckets and replicated pools.
Changing tunables alone leaves straw2 buckets in place. Do not change a
production cluster's CRUSH map to accommodate this client.

For go-ceph callers, `IOContext` supports `Create`, `WriteFull`, `Write`,
`Append`, `Truncate`, `Read`, `Stat` and `Delete` with namespace and locator
selection. Make sure the identity has access to `osd lspools`, `osd getmap`
and the target pool. Use `SetReadSnap` to read a pool snapshot and select
`SnapHead` before writing. `RollbackSnap` restores one object from a named
snapshot. `GetLastVersion` reports the version on the last successful object
reply. Object calls use a five-minute deadline.
`WaitForLatestOSDMap` refreshes the local snapshot.

Extended attributes support `SetXattr`, `GetXattr`, `ListXattrs` and `RmXattr`.
Use `SetOmap`, `RmOmapKeys` and `CleanOmap` to modify an object's OMAP.
`GetOmapValues` and `ListOmapValues` read a single page. `GetAllOmapValues`
collects pages in memory. Each attribute reply or OMAP page is limited to
8 MiB including collection framing.

The public [objecter](objecter) package accepts a context on each remote
call. Dial a control client with the options described by `objecter.New`.
The caller owns that client and closes it after use. Each operation queries
the monitor's committed epoch, fetching a full map only when needed. The
engine checks the cluster ID and epoch, calculates placement and opens or
reuses a Messenger v2 connection to the acting primary.

Use a deadline. A stale placement can leave a request unanswered. The engine
does not follow redirects, recover failed connections or replay requests.
Check for `messenger.OutcomeUnknownError` with `errors.As` before deciding how
to recover a lost reply. Erasure-coded, tiered and self-managed snapshot pools
are outside this first implementation.

## Development

See the [roadmap](ROADMAP.md) for package boundaries and implementation order.
Run the local checks from the module root.

```sh
CGO_ENABLED=0 go test ./...
go test -race ./...
go vet ./...
```

To compare exported names with a local go-ceph checkout, run the following
from the module root. The source scan uses Linux amd64 with cgo enabled and
default release tags. It does not build or link go-ceph.

```sh
go run ./internal/cmd/compatcheck -list /path/to/go-ceph
```

Omit `-list` to hide individual names. The counts include package-level types,
functions, variables, constants and explicitly declared methods on exported
types. They exclude fields, promoted methods and interface members. The scanner
also compares the syntax of matched function and method signatures, ignoring
parameter names and normalizing import paths. It reports differences even
without `-list`. It does not resolve type aliases, check constant values or
verify behavior.

## Integration tests

The separate [integration module](integration/cluster_test.go) needs Go 1.26
or later and a Linux Docker host that can reach container bridge addresses.
It starts an isolated Tentacle v20.2.4 cluster with a monitor, manager, OSD
and CephFS. A separate gateway test checks user and quota changes with a
read-only identity and a user administrator. The [Objecter test](integration/objecter_test.go)
uses a separate three-OSD cluster. It checks hash, PG, acting set and primary
against `ceph osd map` at the same epoch and reads Go-written bytes with
`rados get`. All tests use disposable credentials.

```sh
cd integration
go test -count=1 -timeout 10m -v .
```

The test creates resources inside the disposable cluster. It checks monitor
identity against native quorum data, creates a pool and checks duplicate
creation, and verifies snapshot creation and removal against the Ceph CLI.

## Comparing against go-ceph

The [comparison module](integration/compare) imports go-ceph v0.43.0 only
in tests. The product module and ordinary integration tests do not link
librados. To run the comparison on a Linux Docker host with Go 1.26,
a C compiler, librados and its development headers, run

```sh
cd integration/compare
CGO_ENABLED=1 go test -count=1 -timeout 6m -v .
```

Both clients connect to the same disposable three-OSD Tentacle cluster.
Each writes objects that the other reads and modifies. The test checks pool
identity, binary contents, partial reads, EOF, truncation, stat results,
binary and empty attributes, short buffers, OMAP pagination, object versions,
snapshot reads, rollback and error codes. It checks that a read-only client
cannot change an object, compares pool statistics after reads and writes,
and checks `Alignment` and `RequiresAlignment`
before and after enabling overwrites on an erasure-coded pool. These two
metadata queries do not require EC object I/O.
It uses straw buckets and explicitly requests Cephx AES keys so
Squid librados 19.2.3 can read the fixture keyring. The ordinary Objecter
test keeps the Tentacle default key type.
