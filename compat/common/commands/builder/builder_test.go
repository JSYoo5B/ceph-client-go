package builder_test

import (
	"encoding/json"
	"testing"

	"github.com/JSYoo5B/ceph-client-go/compat/common/commands/builder"
)

func TestBuild(t *testing.T) {
	var d builder.Description
	if err := json.Unmarshal([]byte(`{"sig":["osd","example",{"type":"CephInt","name":"count"},{"type":"CephChoices","name":"role","strings":"a|b","n":"N"},{"type":"CephBool","name":"verbose","req":false}]}`), &d); err != nil {
		t.Fatal(err)
	}
	b := builder.NewBuilder(d)
	if _, err := json.Marshal(b); err == nil {
		t.Fatal("missing required argument accepted")
	}
	if err := b.Apply([]string{"23", "a"}, map[string]string{"verbose": "true"}); err != nil {
		t.Fatal(err)
	}
	roles := b.ArgumentsMap()["role"]
	if err := roles.Set(b.Values, []string{"b", "c"}); err == nil {
		t.Fatal("invalid choice accepted")
	}
	data, err := json.Marshal(b)
	if err != nil || string(data) != `{"count":23,"prefix":"osd example","role":["a"],"verbose":true}` {
		t.Fatal(string(data), err)
	}
	b.Values["role"] = false
	if err := roles.Set(b.Values, "a"); err == nil {
		t.Fatal("malformed existing list accepted")
	}
	if err := b.Validate(); err == nil {
		t.Fatal("malformed existing list validated")
	}
}

func TestRepeatedTail(t *testing.T) {
	arg := &builder.SignatureVar{Name: "pg", Type: builder.CephTypePGID, Repeat: "N"}
	b := builder.NewBuilder(builder.Description{Sig: []*builder.SignatureElement{{Static: "example"}, {Variable: arg}}})
	if err := b.Apply([]string{"1.0", "1.1"}, nil); err != nil {
		t.Fatal(err)
	}
	data, err := b.MarshalJSON()
	if err != nil || string(data) != `{"pg":["1.0","1.1"],"prefix":"example"}` {
		t.Fatal(string(data), err)
	}
	arg.Type = "custom"
	if err := b.Apply([]string{"x"}, nil); err == nil {
		t.Fatal("unknown conversion accepted")
	}
}
