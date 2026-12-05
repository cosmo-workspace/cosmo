package template

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/cosmo-workspace/cosmo/pkg/cli"
)

// a cluster that refuses the connections, so that the validation fails at the first dry-run
const validateKubeconfig = `apiVersion: v1
kind: Config
clusters: [{name: c, cluster: {server: "https://127.0.0.1:1"}}]
users: [{name: u, user: {}}]
contexts: [{name: c, context: {cluster: c, user: u}}]
current-context: c
`

func validateTemplate(requiredVar string) string {
	return `apiVersion: cosmo-workspace.github.io/v1alpha1
kind: Template
metadata:
  name: t
spec:
  requiredVars:
  - var: "` + requiredVar + `"
  rawYaml: |
    apiVersion: v1
    kind: ConfigMap
    metadata:
      name: cm
    data:
      x: "{{X}}"
`
}

func runValidate(t *testing.T, requiredVar string, args ...string) error {
	t.Helper()
	dir := t.TempDir()
	kubeconfig := filepath.Join(dir, "kubeconfig")
	if err := os.WriteFile(kubeconfig, []byte(validateKubeconfig), 0600); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "template.yaml")
	if err := os.WriteFile(file, []byte(validateTemplate(requiredVar)), 0600); err != nil {
		t.Fatal(err)
	}
	// no config file of cosmoctl
	t.Setenv("HOME", dir)

	o := cli.NewRootOptions()
	root := &cobra.Command{}
	o.AddFlags(root)
	out := bytes.Buffer{}
	root.SetOut(&out)
	root.SetErr(&out)
	AddCommand(root, o)
	// --dashboard-url as for a user logged in to the dashboard: the dry-run still uses the Kubernetes API
	root.SetArgs(append([]string{"template", "validate", "-f", file, "--kubeconfig", kubeconfig,
		"--dashboard-url", "https://127.0.0.1:1"}, args...))
	return root.Execute()
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name        string
		requiredVar string
		args        []string
		wantErr     string
	}{
		// the vars are given, so the validation goes on to the dry-run
		{"without -k", "X", []string{"--vars", "X:v"}, "dryrun failed"},
		{"with -k", "X", []string{"--vars", "X:v", "-k"}, "dryrun failed"},
		{"with braces in the var given", "X", []string{"--vars", "{{X}}:v"}, "dryrun failed"},
		{"with braces in the template", "{{X}}", []string{"--vars", "X:v"}, "dryrun failed"},
		{"with braces in both", "{{X}}", []string{"--vars", "{{X}}:v"}, "dryrun failed"},
		{"without the var", "{{X}}", []string{"--vars", "Y:v"}, "required vars not given. set --vars {{X}}:<TEST_VAR>"},
		{"without vars", "X", nil, "required vars not given. set --vars X:<TEST_VAR>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := runValidate(t, tt.requiredVar, tt.args...)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("want an error with %q, got %v", tt.wantErr, err)
			}
		})
	}
}
