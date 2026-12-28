// Package rados provides a subset of the go-ceph v0.43.0 RADOS API.
//
// Exported names and signatures match the rados package of go-ceph, so code
// that uses only what exists here compiles after changing the import path.
// A go-ceph API that this package cannot carry out yet is absent instead of
// returning an error at run time.
//
//	conn, err := rados.NewConnWithUser("admin")
//	err = conn.SetConfigOption("mon_host", "192.0.2.10:3300")
//	err = conn.SetConfigOption("key", key)
//	err = conn.Connect()
//	defer conn.Shutdown()
//	out, status, err := conn.MonCommand([]byte(`{"prefix":"status","format":"json"}`))
package rados
