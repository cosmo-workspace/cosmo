package template

import (
	"reflect"
	"strings"
	"testing"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
)

func TestRawYAMLBuilder_ReplaceCustomVars_sameVarTwice(t *testing.T) {
	inst := &cosmov1alpha1.Instance{}
	inst.Spec.Vars = map[string]string{
		"USER":     "bob",
		"{{USER}}": "alice",
	}
	// the result must not depend on the order of the map
	for i := 0; i < 100; i++ {
		got := NewRawYAMLBuilder("name: cm-{{USER}}").ReplaceCustomVars(inst).rawYaml
		if got != "name: cm-alice" {
			t.Fatalf("ReplaceCustomVars() = %v, want %v", got, "name: cm-alice")
		}
	}
}

func TestRawYAMLBuilder_ReplaceCustomVars_onePass(t *testing.T) {
	inst := &cosmov1alpha1.Instance{}
	inst.Spec.Vars = map[string]string{
		"A": "{{B}}",
		"B": "x",
		"C": "{{A}}",
	}
	// a var in the value of another var is not replaced, whatever the order of the map
	for i := 0; i < 100; i++ {
		got := NewRawYAMLBuilder("{{A}} {{B}} {{C}}").ReplaceCustomVars(inst).rawYaml
		if got != "{{B}} x {{A}}" {
			t.Fatalf("ReplaceCustomVars() = %v, want %v", got, "{{B}} x {{A}}")
		}
	}
}

func TestRawYAMLBuilder_ReplaceCustomVars_notVarName(t *testing.T) {
	inst := &cosmov1alpha1.Instance{}
	inst.Spec.Vars = map[string]string{
		"{{A}}\nb: {{B}}": "x",
		"A}}x{{B":         "y",
		"B":               "b",
		"A B":             "c",
		"A\nB":            "z",
	}
	got := NewRawYAMLBuilder("a: {{A}}\nb: {{B}}\nc: {{A B}}\nd: {{A}}x{{B}}\ne: {{A\nB}}").ReplaceCustomVars(inst).rawYaml
	if want := "a: {{A}}\nb: b\nc: c\nd: {{A}}xb\ne: {{A\nB}}"; got != want {
		t.Errorf("ReplaceCustomVars() = %q, want %q", got, want)
	}
}

func TestNormalizeVars(t *testing.T) {
	tests := []struct {
		name string
		vars map[string]string
		want map[string]string
	}{
		{
			name: "nil",
			vars: nil,
			want: map[string]string{},
		},
		{
			name: "keys in braces",
			vars: map[string]string{"A": "a", "{{B}}": "b"},
			want: map[string]string{"{{A}}": "a", "{{B}}": "b"},
		},
		{
			name: "the key in braces wins",
			vars: map[string]string{"A": "1", "{{A}}": "2", "{{A": "3", "A}}": "4"},
			want: map[string]string{"{{A}}": "2"},
		},
		{
			name: "the first key in sorted order wins without the key in braces",
			vars: map[string]string{"{{A": "3", "A}}": "4"},
			want: map[string]string{"{{A}}": "4"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeVars(tt.vars); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NormalizeVars() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateVarNames(t *testing.T) {
	reserved := []string{"{{USER}}", "{{WORKSPACE}}"}
	tests := []struct {
		name         string
		vars         map[string]string
		requiredVars []cosmov1alpha1.RequiredVarSpec
		wantErr      string
	}{
		{
			name: "✅ no vars",
		},
		{
			name: "✅ other vars",
			vars: map[string]string{"IMAGE": "a", "{{TAG}}": "b"},
		},
		{
			name:    "❌ reserved var",
			vars:    map[string]string{"USER": "bob"},
			wantErr: "var {{USER}} is set by COSMO",
		},
		{
			name:    "❌ reserved var in braces",
			vars:    map[string]string{"{{WORKSPACE}}": "x"},
			wantErr: "var {{WORKSPACE}} is set by COSMO",
		},
		{
			name:         "✅ reserved var required by the template",
			vars:         map[string]string{"USER": "bob"},
			requiredVars: []cosmov1alpha1.RequiredVarSpec{{Var: "{{USER}}"}},
		},
		{
			name:         "❌ reserved var with another required var",
			vars:         map[string]string{"USER": "bob"},
			requiredVars: []cosmov1alpha1.RequiredVarSpec{{Var: "{{WORKSPACE}}"}},
			wantErr:      "var {{USER}} is set by COSMO",
		},
		{
			name: "✅ var names with '.' and '-'",
			vars: map[string]string{"CODE-SERVER_STORAGE_GB": "10", "{{a.b}}": "c"},
		},
		{
			name:    "❌ a line break in the name",
			vars:    map[string]string{"A\nB": "x"},
			wantErr: "invalid var name",
		},
		{
			name: "✅ var names with spaces and other characters, which templates may have",
			vars: map[string]string{"MY VAR": "x", "{{ドメイン}}": "y", "a/b:c": "z"},
		},
		{
			name:    "❌ a line break at the end of the name",
			vars:    map[string]string{"A\n": "x"},
			wantErr: "invalid var name",
		},
		{
			name:    "❌ braces in the name",
			vars:    map[string]string{"A}}x{{B": "x"},
			wantErr: "invalid var name",
		},
		{
			name:    "❌ an empty name",
			vars:    map[string]string{"": "x"},
			wantErr: "invalid var name",
		},
		{
			name:    "❌ same var twice",
			vars:    map[string]string{"FOO": "a", "{{FOO}}": "b"},
			wantErr: "vars FOO and {{FOO}} are the same var",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateVarNames(tt.vars, reserved, tt.requiredVars)
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("ValidateVarNames() error = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("ValidateVarNames() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestWithoutReservedVars(t *testing.T) {
	got := WithoutReservedVars(map[string]string{"USER": "bob", "{{USER}}": "carol", "IMAGE": "a"}, []string{"{{USER}}"})
	want := map[string]string{"IMAGE": "a"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("WithoutReservedVars() = %v, want %v", got, want)
	}
	if got := WithoutReservedVars(nil, []string{"{{USER}}"}); got == nil || len(got) != 0 {
		t.Errorf("WithoutReservedVars(nil) = %#v, want an empty map", got)
	}
}
