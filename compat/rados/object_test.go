package rados

import "testing"

func TestObjectHandleLifecycle(t *testing.T) {
	c := &Conn{}
	if err := c.WaitForLatestOSDMap(); err != ErrNotConnected {
		t.Fatal(err)
	}
	io := &IOContext{client: &clusterSession{}}
	io.SetLocator("locator")
	if io.locator != "locator" {
		t.Fatal(io.locator)
	}
	if err := io.WriteFull("bad\x00name", nil); err != ErrNulInString {
		t.Fatal(err)
	}
	io.Destroy()
	if _, err := io.Stat("name"); err != ErrInvalidIOContext {
		t.Fatal(err)
	}
	if err := io.Delete("name"); err != ErrInvalidIOContext {
		t.Fatal(err)
	}
	if n, err := io.Read("name", nil, 0); n != 0 || err != ErrInvalidIOContext {
		t.Fatal(n, err)
	}
}
