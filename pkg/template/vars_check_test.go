package template

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
)

const varsCheckTemplate = `apiVersion: v1
kind: ConfigMap
metadata:
  name: '{{INSTANCE}}-cm'
data:
  plain: {{A}}
  quoted: "{{B}}"
  single: '{{C}}'
  prefix: pre-{{D}}-post
  flow: [x, {{E}}]
  block: |
    line {{F}}
`

func TestBuildObjects_varsCheck(t *testing.T) {
	words := map[string]string{"A": "a", "B": "b", "C": "c", "D": "d", "E": "e", "F": "f"}
	with := func(kv ...string) map[string]string {
		m := make(map[string]string, len(words))
		for k, v := range words {
			m[k] = v
		}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return m
	}
	tests := []struct {
		name         string
		rawYaml      string
		vars         map[string]string
		requiredVars []cosmov1alpha1.RequiredVarSpec
		wantErr      string
	}{
		{name: "✅ words", vars: words},
		{name: "✅ spaces", vars: with("A", "a b c", "D", "x y")},
		{name: "✅ a number in a plain scalar", vars: with("A", "8080")},
		{name: "✅ a boolean in a plain scalar", vars: with("A", "true")},
		{name: "✅ an empty value", vars: with("A", "", "B", "")},
		{name: "✅ spaces around a plain scalar", vars: with("A", " a ")},
		{name: "✅ quoted plain scalar", vars: with("A", `"a b"`)},
		{name: "✅ symbols in a double-quoted scalar", vars: with("B", `a, b: c # d [e] {f} 'g'`)},
		{name: "✅ symbols in a single-quoted scalar", vars: with("C", `a, b: c # d [e] {f} "g"`)},
		{name: "✅ symbols in a block scalar", vars: with("F", `a: "b" # 'c' [d] {e}`)},
		{name: "✅ a var in the value of another var", vars: with("B", "{{A}}")},
		{name: "✅ a var which is not in the template", vars: with("Z", "z\n---\nz: z")},
		{
			name:         "✅ the default of the template",
			rawYaml:      varsCheckTemplate + "  extra: {{G}}\n",
			vars:         with("G", "[x, y]"),
			requiredVars: []cosmov1alpha1.RequiredVarSpec{{Var: "G", Default: "[x, y]"}},
		},
		{
			name:         "❌ not the default of the template",
			rawYaml:      varsCheckTemplate + "  extra: {{G}}\n",
			vars:         with("G", "[x, z]"),
			requiredVars: []cosmov1alpha1.RequiredVarSpec{{Var: "G", Default: "[x, y]"}},
			wantErr:      "var {{G}}",
		},
		{name: "✅ a key which is not a single var is not replaced", vars: with("{{D}}-post\n  flow: [x, {{E}}", "d")},
		{
			name:         "✅ a plain value which is not the default of the template",
			rawYaml:      varsCheckTemplate + "  extra: {{G}}\n",
			vars:         with("G", "v1"),
			requiredVars: []cosmov1alpha1.RequiredVarSpec{{Var: "G", Default: "v2"}},
		},
		{name: "❌ a key", vars: with("A", "a\nkey: value"), wantErr: "var {{A}}"},
		{name: "❌ a document", vars: with("A", "a\n---\napiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: x"), wantErr: "var {{A}}"},
		{name: "❌ a sequence instead of a scalar", vars: with("A", "[a, b]"), wantErr: "var {{A}}"},
		{name: "❌ a mapping instead of a scalar", vars: with("A", "{a: b}"), wantErr: "var {{A}}"},
		{name: "❌ an item of a flow sequence", vars: with("E", "e, f"), wantErr: "var {{E}}"},
		{name: "❌ the end of a double-quoted scalar", vars: with("B", `b", "c`), wantErr: "var {{B}}"},
		{name: "❌ an escape in a double-quoted scalar", vars: with("B", `b\`), wantErr: "var {{B}}"},
		{name: "❌ the end of a single-quoted scalar", vars: with("C", `c' # `), wantErr: "var {{C}}"},
		{name: "❌ the end of a block scalar", vars: with("F", "f\nkey: value"), wantErr: "var {{F}}"},
		{name: "❌ a line in a block scalar", vars: with("F", "f\n    g"), wantErr: "var {{F}}"},
		{name: "❌ a var in the value of another var in a plain scalar", vars: with("A", "{{B}}"), wantErr: "var {{A}}"},
		{name: "❌ an alias", vars: with("A", "*a"), wantErr: "var {{A}}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rawYaml := tt.rawYaml
			if rawYaml == "" {
				rawYaml = varsCheckTemplate
			}
			inst := &cosmov1alpha1.Instance{ObjectMeta: metav1.ObjectMeta{Name: "inst", Namespace: "ns"}}
			inst.Spec.Vars = tt.vars
			objects, err := BuildObjects(cosmov1alpha1.TemplateSpec{RawYaml: rawYaml, RequiredVars: tt.requiredVars}, inst, "example.com")
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("BuildObjects() error = %v", err)
				}
				if len(objects) != 1 {
					t.Fatalf("BuildObjects() = %d objects, want 1", len(objects))
				}
				return
			}
			if err == nil {
				t.Fatalf("BuildObjects() = %d objects, want an error", len(objects))
			}
			if !errors.Is(err, ErrVarChangesStructure) || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("BuildObjects() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestBuildObjects_varNameSpanningTheTemplate(t *testing.T) {
	inst := &cosmov1alpha1.Instance{ObjectMeta: metav1.ObjectMeta{Name: "inst", Namespace: "ns"}}
	inst.Spec.Vars = map[string]string{"{{A}}'\n  b: '{{B}}": "x"}
	objects, err := BuildObjects(cosmov1alpha1.TemplateSpec{RawYaml: `apiVersion: v1
kind: ConfigMap
metadata:
  name: cm
data:
  a: '{{A}}'
  b: '{{B}}'
`}, inst, "example.com")
	if err != nil {
		t.Fatalf("BuildObjects() error = %v", err)
	}
	data, _, _ := unstructured.NestedStringMap(objects[0].Object, "data")
	if want := map[string]string{"a": "{{A}}", "b": "{{B}}"}; !reflect.DeepEqual(data, want) {
		t.Errorf("BuildObjects() data = %v, want %v", data, want)
	}
}
