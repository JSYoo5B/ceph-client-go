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

func TestReadSnapshotState(t *testing.T) {
	io := &IOContext{client: &clusterSession{}}
	if v, err := io.GetLastVersion(); err != nil || v != 0 {
		t.Fatal(v, err)
	}
	if err := io.SetReadSnap(9); err != nil || io.readSnap != 9 {
		t.Fatal(err)
	}
	if err := io.WriteFull("ignored", nil); code(t, err) != -30 {
		t.Fatal(err)
	}
	io.Destroy()
	if _, err := io.GetLastVersion(); err != ErrInvalidIOContext {
		t.Fatal(err)
	}
	if err := io.SetReadSnap(SnapHead); err != ErrInvalidIOContext {
		t.Fatal(err)
	}
}

func TestInvalidPoolLayout(t *testing.T) {
	io := new(IOContext)
	if n, err := io.Alignment(); n != 0 || err != ErrInvalidIOContext {
		t.Fatal(n, err)
	}
	if required, err := io.RequiresAlignment(); required || err != ErrInvalidIOContext {
		t.Fatal(required, err)
	}
}
