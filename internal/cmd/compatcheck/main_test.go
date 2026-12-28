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
	want := symbols{"type Conn": "", "method Conn.Connect": "(*Conn) func()", "func NewConn": "func()", "const A": "", "const B": "", "var X": "", "type Linux": ""}
	if len(got) != 1 || !maps.Equal(got["rados"], want) {
		t.Fatal(got)
	}
}

func TestSignature(t *testing.T) {
	root := t.TempDir()
	for dir, src := range map[string]string{
		"ref": `import r "github.com/ceph/go-ceph/rados"
func (a *A) Call(x,y int, cb func(id string) error, conns ...*r.Conn) (ok bool,err error)`,
		"match": `import "github.com/JSYoo5B/ceph-client-go/compat/rados"
func (*A) Call(int,int,func(string)error,...*rados.Conn)(bool,error)`,
		"receiver": `import "github.com/ceph/go-ceph/rados"
func (A) Call(int,int,func(string)error,...*rados.Conn)(bool,error)`,
		"variadic": `import "github.com/ceph/go-ceph/rados"
func (*A) Call(int,int,func(string)error,[]*rados.Conn)(bool,error)`,
		"foreign": `import "example.org/rados"
func (*A) Call(int,int,func(string)error,...*rados.Conn)(bool,error)`,
	} {
		p := filepath.Join(root, dir)
		if err := os.Mkdir(p, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, "api.go"), []byte("package api\n"+src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	sets, err := scan(root)
	if err != nil {
		t.Fatal(err)
	}
	const key = "method A.Call"
	want := sets["ref"][key]
	if want == "" || sets["match"][key] != want {
		t.Fatal(sets)
	}
	for _, dir := range []string{"receiver", "variadic", "foreign"} {
		if got := sets[dir][key]; got == "" || got == want {
			t.Errorf("%s: %q", dir, got)
		}
	}
}
