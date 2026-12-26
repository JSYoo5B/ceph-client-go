# ceph-client-go

Use Ceph from Go without cgo or a local Ceph installation.

The first goal is to provide the go-ceph APIs whose signatures can be kept
unchanged. So far the [`rados`](rados/doc.go) package can connect to a cluster
and send a monitor command with `Conn.MonCommand`. An API that is not
implemented is absent, so unsupported use fails at compile time.

Communication uses [ceph-msgr-go](https://github.com/JSYoo5B/ceph-msgr-go).
