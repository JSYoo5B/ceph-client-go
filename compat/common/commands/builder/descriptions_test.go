package builder_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/JSYoo5B/ceph-client-go/compat/common/commands/builder"
)

type catalog struct{ err error }

func (c catalog) MonCommand(b []byte) ([]byte, string, error) {
	if string(b) != `{"prefix": "get_command_descriptions"}` {
		panic("wrong query")
	}
	return []byte(`{"b":{"sig":["osd","pool","ls",{"name":"detail","type":"CephBool","req":false}]},"a":{"sig":["osd"]}}`), "", c.err
}
func (c catalog) MgrCommand(b [][]byte) ([]byte, string, error) {
	if len(b) != 1 {
		panic("wrong query")
	}
	return c.MonCommand(b[0])
}
func TestCatalog(t *testing.T) {
	c, err := builder.QueryMonDescriptions(catalog{})
	if err != nil || len(c.Entries) != 2 || c.Entries[0].Key != "a" {
		t.Fatal(c, err)
	}
	items := c.Find("osd", "pool")
	if len(items) != 1 || items[0].PrefixString() != "osd pool ls" || items[0].Variables()[0].Required() {
		t.Fatal(items)
	}
	if len(c.Find("osd", "pool", "ls", "detail")) != 0 {
		t.Fatal("matched a variable")
	}
	if err := json.Unmarshal([]byte(`{"c":{"sig":[false]}}`), &c); err == nil || len(c.Entries) != 2 {
		t.Fatal(c, err)
	}
	denied := errors.New("denied")
	if _, err := builder.QueryMgrDescriptions(catalog{denied}); !errors.Is(err, denied) {
		t.Fatal(err)
	}
}

func TestNegotiatedRequirement(t *testing.T) {
	for marker, want := range map[string]bool{`"false"`: false, `"False"`: false, `"fasle"`: false, `"true"`: true, `"True"`: true, "true": true, "false": false, "null": true} {
		var e builder.SignatureElement
		if err := json.Unmarshal([]byte(`{"name":"example","req":`+marker+"}"), &e); err != nil || e.Variable.Required() != want {
			t.Fatal(marker, err)
		}
	}
}
