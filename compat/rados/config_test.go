package rados

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

var (
	_ func(string, string) (*Conn, error) = NewConnWithClusterAndUser
	_ func(*Conn, string) (string, error) = (*Conn).GetConfigOption
)

func TestNamedConnection(t *testing.T) {
	c, err := NewConnWithClusterAndUser("east", "client.reader")
	if err != nil || c.identity != "client.reader" || c.cluster != "east" {
		t.Fatal("named client", err)
	}
	for _, name := range []string{"reader", "osd.1", "client."} {
		if c, err := NewConnWithClusterAndUser("east", name); c != nil || code(t, err) != -22 {
			t.Fatal(name, err)
		}
	}
	if _, err := NewConnWithClusterAndUser("east", "client.a\x00b"); err != ErrNulInString {
		t.Fatal(err)
	}
	if v, err := c.GetConfigOption("mon_host"); err != nil || v != "" {
		t.Fatal(v, err)
	}
	if v, err := c.GetConfigOption("missing"); err != ErrNotFound || v != "" {
		t.Fatal(v, err)
	}
	var wg sync.WaitGroup
	for _, value := range []string{"one", "two", strings.Repeat("a", 5000)} {
		wg.Go(func() {
			if err := c.SetConfigOption("mon_host", value); err != nil {
				t.Error(err)
			}
			if v, err := c.GetConfigOption("mon_host"); err != nil || v == "" {
				t.Error(err)
			}
		})
	}
	wg.Wait()
}

func TestPublicErrors(t *testing.T) {
	for err, n := range map[error]int{ErrPermissionDenied: -1, ErrNotFound: -2, ErrObjectExists: -17} {
		if code(t, err) != n || !errors.Is(getError(n), err) {
			t.Fatal(err)
		}
	}
	if RadosErrorNotFound != ErrNotFound || RadosErrorPermissionDenied != ErrPermissionDenied {
		t.Fatal("deprecated aliases differ")
	}
}

func TestArgumentSources(t *testing.T) {
	c, err := NewConn()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.ParseConfigArgv(nil); err != ErrEmptyArgument {
		t.Fatal(err)
	}
	if err := new(Conn).ParseConfigArgv([]string{"program"}); err != ErrNotConnected {
		t.Fatal(err)
	}
	if err := c.ParseConfigArgv([]string{"program", "--mon-host", "first", "--key=abc=="}); err != nil {
		t.Fatal(err)
	}
	assert := func(name, want string) {
		t.Helper()
		if v, err := c.GetConfigOption(name); err != nil || v != want {
			t.Errorf("unexpected %s value or error: %v", name, err)
		}
	}
	assert("key", "abc==")
	assert("mon_host", "first")
	t.Setenv("CEPH_ARGS", "--mon_host=second   -m third")
	if err := c.ParseDefaultConfigEnv(); err != nil {
		t.Fatal(err)
	}
	assert("mon_host", "third")
	for _, args := range [][]string{{"--mon-host=new", "--key"}, {"--key", "--mon-host=bad"}, {"--key", "x", "--unsupported=x"}, {"--key=abc\x00"}, {"positional"}} {
		if err := c.ParseCmdLineArgs(args); err == nil {
			t.Error("invalid arguments accepted")
		}
		assert("mon_host", "third")
		assert("key", "abc==")
	}
	if err := c.ParseCmdLineArgs([]string{"-m", "last", "--", "--key=ignored"}); err != nil {
		t.Fatal(err)
	}
	assert("mon_host", "last")
	assert("key", "abc==")
}

func TestFileConfiguration(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "east.conf")
	c, err := NewConnWithClusterAndUser("east", "client.reader")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("CEPH_CONF", path)
	if err := c.ReadDefaultConfigFile(); err != ErrNotFound {
		t.Fatal(err)
	}
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("[global]\nmon host = localhost:3300\n[client.reader]\nfsid = bad\n")
	if err := c.ReadDefaultConfigFile(); err != nil {
		t.Fatal(err)
	}
	if err := c.Connect(); code(t, err) != -22 {
		t.Fatal(err)
	}
	write("mon_host = other:3300\ninvalid setting = value")
	if err := c.ReadConfigFile(path); code(t, err) != -22 {
		t.Fatal(err)
	}
	if got, err := c.GetConfigOption("mon_host"); err != nil || got != "localhost:3300" {
		t.Fatal(got, err)
	}
	if err := c.SetConfigOption("fsid", ""); err != nil {
		t.Fatal(err)
	}
	if err := c.SetConfigOption("keyring", path); err != nil {
		t.Fatal(err)
	}
	write("[client.other]\nkey = bad")
	if err := c.Connect(); err != ErrNotFound {
		t.Fatal(err)
	}
	write("[client.reader]\nkey = bad")
	if err := c.Connect(); code(t, err) != -22 {
		t.Fatal(err)
	}
}
