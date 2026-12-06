package clog

import (
	"reflect"
	"testing"
)

func TestOptionsKeysAndValues(t *testing.T) {
	type nested struct{ A string }
	type opts struct {
		Name      string
		Port      int
		Key       string `log:"secret"`
		EmptyKey  string `log:"secret"`
		Nested    nested
		unexposed string
	}
	o := &opts{Name: "n", Port: 8443, Key: "test-key-value", Nested: nested{A: "a"}, unexposed: "u"}
	want := []any{"Name", "n", "Port", 8443, "Key", Redacted, "EmptyKey", "", "Nested", nested{A: "a"}}
	if got := OptionsKeysAndValues(o); !reflect.DeepEqual(got, want) {
		t.Errorf("OptionsKeysAndValues() = %v, want %v", got, want)
	}
	if got := OptionsKeysAndValues(*o); !reflect.DeepEqual(got, want) {
		t.Errorf("OptionsKeysAndValues() of a value = %v, want %v", got, want)
	}
}
