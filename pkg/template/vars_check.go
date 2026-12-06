package template

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"sigs.k8s.io/yaml"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
)

// ErrVarChangesStructure is the error when the value of a var changes the structure of the YAML of a template.
var ErrVarChangesStructure = errors.New("the value of a var must be a part of a scalar value of the template")

var docSeparator = regexp.MustCompile(`(?m)^---$`)

// CheckCustomVars returns an error when replacing the custom vars of the instance changes the structure of the YAML
// documents of the template: the documents, the keys of the mappings and the items of the sequences must be the same
// as when the vars are replaced by plain words, and the value of a var must only be a part of a scalar value. The
// values which are the same as the defaults of the template are not checked, because the administrator of the
// template wrote them. Call it after ReplaceDefaultVars and before ReplaceCustomVars.
func (t *RawYAMLBuilder) CheckCustomVars(inst cosmov1alpha1.InstanceObject, requiredVars []cosmov1alpha1.RequiredVarSpec) error {
	vars := NormalizeVars(inst.GetSpec().Vars)

	defaults := make(map[string]string, len(requiredVars))
	for _, v := range requiredVars {
		defaults[FixupTemplateVarKey(v.Var)] = v.Default
	}

	checked := make([]string, 0, len(vars))
	for _, key := range slices.Sorted(maps.Keys(vars)) {
		if !validVarKey.MatchString(key) {
			// not replaced
			continue
		}
		if d, ok := defaults[key]; ok && d == vars[key] {
			continue
		}
		if !strings.Contains(t.rawYaml, key) {
			continue
		}
		checked = append(checked, key)
	}
	if len(checked) == 0 {
		return nil
	}

	// a word which is not in the template
	prefix := "cosmovar"
	for strings.Contains(t.rawYaml, prefix) {
		prefix += "x"
	}
	words := make(map[string]string, len(checked))
	for i, key := range checked {
		words[key] = fmt.Sprintf("%s%dx", prefix, i)
	}

	if err := t.checkVarsStructure(vars, words, checked); err != nil {
		// find the var which changes the structure
		for _, key := range checked {
			if t.checkVarsStructure(vars, words, []string{key}) != nil {
				return fmt.Errorf("%w: var %s", ErrVarChangesStructure, key)
			}
		}
		return fmt.Errorf("%w: vars %s", ErrVarChangesStructure, strings.Join(checked, ", "))
	}
	return nil
}

// checkVarsStructure compares the documents with all the checked vars replaced by plain words with the documents with
// the values of the vars in keys and the words of the other checked vars.
func (t *RawYAMLBuilder) checkVarsStructure(vars, words map[string]string, keys []string) error {
	withWords := maps.Clone(vars)
	for key, word := range words {
		withWords[key] = word
	}
	withValues := maps.Clone(withWords)
	wordToValue := make([]string, 0, 2*len(keys))
	for _, key := range keys {
		withValues[key] = vars[key]
		wordToValue = append(wordToValue, words[key], vars[key])
	}

	want, err := parseYAMLDocuments(replaceVars(t.rawYaml, withWords))
	if err != nil {
		return fmt.Errorf("failed to parse the template with the vars as words: %w", err)
	}
	got, err := parseYAMLDocuments(replaceVars(t.rawYaml, withValues))
	if err != nil {
		return fmt.Errorf("failed to parse the template with the vars: %w", err)
	}
	if len(want) != len(got) {
		return errors.New("the number of the documents changes")
	}
	r := strings.NewReplacer(wordToValue...)
	for i := range want {
		if !sameStructure(want[i], got[i], r) {
			return errors.New("the structure changes")
		}
	}
	return nil
}

// parseYAMLDocuments parses the documents in the same way as Build.
func parseYAMLDocuments(s string) ([]any, error) {
	docs := make([]any, 0)
	for _, v := range docSeparator.Split(s, -1) {
		if strings.TrimSpace(v) == "" {
			continue
		}
		var doc any
		if err := yaml.Unmarshal([]byte(v), &doc); err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

// sameStructure returns true when b is the same as a with the words in the strings of a replaced by r.
func sameStructure(a, b any, r *strings.Replacer) bool {
	switch av := a.(type) {
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok || len(av) != len(bv) {
			return false
		}
		for k, v := range av {
			bvv, ok := bv[r.Replace(k)]
			if !ok || !sameStructure(v, bvv, r) {
				return false
			}
		}
		return true

	case []any:
		bv, ok := b.([]any)
		if !ok || len(av) != len(bv) {
			return false
		}
		for i := range av {
			if !sameStructure(av[i], bv[i], r) {
				return false
			}
		}
		return true

	case string:
		want := r.Replace(av)
		if want == av {
			return reflect.DeepEqual(a, b)
		}
		if bs, ok := b.(string); ok && bs == want {
			return true
		}
		// a plain scalar is parsed, e.g. into a number, or a string without the spaces around it
		var v any
		if err := yaml.Unmarshal([]byte(want), &v); err != nil {
			return false
		}
		switch v.(type) {
		case map[string]any, []any:
			return false
		}
		return reflect.DeepEqual(v, b)

	default:
		return reflect.DeepEqual(a, b)
	}
}
