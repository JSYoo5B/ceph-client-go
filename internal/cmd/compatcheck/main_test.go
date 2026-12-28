package main

import (
	"maps"
	"os"
	"path/filepath"
	"testing"
)

func TestScan(t *testing.T) {
	root := t.TempDir()
	for path, src := range map[string]string{
		"rados/main.go": `package rados
 import "C"
 type Conn struct{ ID int }
 type hidden int
 func (*Conn) Connect(){}
 func (hidden) Skip(){}
 func NewConn(){}
 const (A,B=1,2)
 var X,y int`,
		"rados/linux_linux.go":   "package rados; type Linux int",
		"rados/other_windows.go": "package rados; type Windows int",
		"rados/other_test.go":    "package rados; type Test int",
		"rados/old.go":           "//go:build octopus\n\npackage rados; type Old int",
		"internal/sub/hidden.go": "package sub; type C int",
	} {
		path = filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := scan(root)
	if err != nil {
		t.Fatal(err)
	}
	want := symbols{"type Conn": true, "method Conn.Connect": true, "func NewConn": true, "const A": true, "const B": true, "var X": true, "type Linux": true}
	if len(got) != 1 || !maps.Equal(got["rados"], want) {
		t.Fatal(got)
	}
}
