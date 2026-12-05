package template

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

const (
	DefaultVarsInstance  = "{{INSTANCE}}"
	DefaultVarsNamespace = "{{NAMESPACE}}"
	DefaultVarsTemplate  = "{{TEMPLATE}}"
	DefaultVarsDomain    = "{{DOMAIN}}"
)

var (
	ErrInvalidVars = errors.New("invalid Vars string")
)

type RawYAMLBuilder struct {
	rawYaml string
}

func NewRawYAMLBuilder(rawYaml string) *RawYAMLBuilder {
	return &RawYAMLBuilder{
		rawYaml: rawYaml,
	}
}

func (t *RawYAMLBuilder) Build() ([]unstructured.Unstructured, error) {
	splitString := regexp.MustCompile(`(?m)^---$`).Split(t.rawYaml, -1)
	resources := make([]unstructured.Unstructured, 0, len(splitString))
	for _, v := range splitString {
		if strings.TrimSpace(v) == "" {
			continue
		}
		_, obj, err := StringToUnstructured(v)
		if err != nil {
			return nil, fmt.Errorf("failed to parse yaml: %w: \n--- YAML ---\n%v", err, v)
		}
		resources = append(resources, *obj)
	}
	return resources, nil
}

func (t *RawYAMLBuilder) ReplaceDefaultVars(inst cosmov1alpha1.InstanceObject, domain string) *RawYAMLBuilder {
	t.rawYaml = strings.ReplaceAll(t.rawYaml, DefaultVarsInstance, inst.GetName())
	t.rawYaml = strings.ReplaceAll(t.rawYaml, DefaultVarsTemplate, inst.GetSpec().Template.Name)
	t.rawYaml = strings.ReplaceAll(t.rawYaml, DefaultVarsDomain, domain)

	if inst.GetScope() == meta.RESTScopeNamespace {
		t.rawYaml = strings.ReplaceAll(t.rawYaml, DefaultVarsNamespace, inst.GetNamespace())
	}
	return t
}

// varPattern matches a var in a template, e.g. {{IMAGE_TAG}}. A var name has no braces and no line breaks, so a var
// does not span other vars or lines of the template.
var varPattern = regexp.MustCompile(`\{\{[^{}\r\n]+\}\}`)

// validVarKey matches a var name in braces.
var validVarKey = regexp.MustCompile(`^\{\{[^{}\r\n]+\}\}$`)

// ReplaceCustomVars replaces the vars of the instance in one pass, so that a var in the value of another var is not
// replaced, and the result does not depend on the order of the vars. Only the vars in the template are replaced, so a
// key of the vars which is not a var name, e.g. a key with a line break, replaces nothing.
func (t *RawYAMLBuilder) ReplaceCustomVars(inst cosmov1alpha1.InstanceObject) *RawYAMLBuilder {
	t.rawYaml = replaceVars(t.rawYaml, NormalizeVars(inst.GetSpec().Vars))
	return t
}

// replaceVars replaces the vars in s with the values of the normalized vars.
func replaceVars(s string, vars map[string]string) string {
	return varPattern.ReplaceAllStringFunc(s, func(v string) string {
		if val, ok := vars[v]; ok {
			return val
		}
		return v
	})
}

// NormalizeVars returns the vars with the keys in braces. When two keys are the same var, e.g. USER and {{USER}}, the
// key in braces is used, so that the vars which COSMO sets in braces are not overridden. Otherwise, the first key in
// sorted order is used.
func NormalizeVars(vars map[string]string) map[string]string {
	normalized := make(map[string]string, len(vars))
	for _, key := range slices.Sorted(maps.Keys(vars)) {
		k := FixupTemplateVarKey(key)
		if _, ok := normalized[k]; ok && key != k {
			continue
		}
		normalized[k] = vars[key]
	}
	return normalized
}

// ValidateVarNames returns an error when a key of vars is not a var name, when it is one of the reserved vars, which
// COSMO sets, or when two keys are the same var, e.g. FOO and {{FOO}}. A reserved var is accepted when the template
// requires it, e.g. a template which was written before COSMO set it, but its value is not used.
func ValidateVarNames(vars map[string]string, reserved []string, requiredVars []cosmov1alpha1.RequiredVarSpec) error {
	seen := make(map[string]string, len(vars))
	for _, key := range slices.Sorted(maps.Keys(vars)) {
		k := FixupTemplateVarKey(key)
		if !validVarKey.MatchString(k) {
			return fmt.Errorf("invalid var name %q: a var name must not be empty or contain '{', '}' or line breaks", key)
		}
		required := slices.ContainsFunc(requiredVars, func(v cosmov1alpha1.RequiredVarSpec) bool { return FixupTemplateVarKey(v.Var) == k })
		if slices.Contains(reserved, k) && !required {
			return fmt.Errorf("var %s is set by COSMO and cannot be set in vars", k)
		}
		if prev, ok := seen[k]; ok {
			return fmt.Errorf("vars %s and %s are the same var", prev, key)
		}
		seen[k] = key
	}
	return nil
}

// WithoutReservedVars returns a copy of vars without the keys which are one of the reserved vars.
func WithoutReservedVars(vars map[string]string, reserved []string) map[string]string {
	m := make(map[string]string, len(vars))
	for key, val := range vars {
		if !slices.Contains(reserved, FixupTemplateVarKey(key)) {
			m[key] = val
		}
	}
	return m
}

func FixupTemplateVarKey(key string) string {
	if !strings.HasPrefix(key, "{{") {
		key = "{{" + key
	}
	if !strings.HasSuffix(key, "}}") {
		key = key + "}}"
	}
	return key
}

func ValidCustomVars(varString string) error {
	if strings.HasPrefix(varString, "{{") && strings.HasSuffix(varString, "}}") {
		return nil
	}
	return ErrInvalidVars
}
