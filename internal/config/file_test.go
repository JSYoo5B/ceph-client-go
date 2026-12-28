package config

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestSections(t *testing.T) {
	const file = `[client.reader]
 key = "abc==" ; test
[client.other]
 key = wrong
[client]
 mon host = overridden
 key = fallback
[global]
 mon_host = first
 key = default`
	values, err := parse(strings.NewReader(file), "client.reader", false)
	if err != nil || values["key"] != "abc==" || values["mon_host"] != "overridden" {
		t.Fatal("wrong section", err)
	}
	values, err = parse(strings.NewReader(file), "client.reader", true)
	if err != nil || len(values) != 1 || values["key"] != "abc==" {
		t.Fatal("keyring selection", err)
	}
	if _, err := parse(strings.NewReader(file), "client.missing", true); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	for _, line := range []string{"key = 'sensitive", "!include sensitive", "unknown = sensitive", "[client] sensitive", "keyring = $sensitive"} {
		if _, err := parse(strings.NewReader(line), "client.reader", false); !errors.Is(err, ErrSyntax) || strings.Contains(err.Error(), "sensitive") {
			t.Fatal(err)
		}
	}
}

func TestMonitorAddresses(t *testing.T) {
	got := Monitors("[v2:192.0.2.1:3300/0,v1:192.0.2.1:6789/0] [v2:[2001:db8::1]:3300/0], [::1]:3300")
	if !slices.Equal(got, []string{"v2:192.0.2.1:3300/0", "v2:[2001:db8::1]:3300/0", "[::1]:3300"}) {
		t.Fatal(got)
	}
}
