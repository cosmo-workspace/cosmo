package template

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"sigs.k8s.io/yaml"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
	"github.com/cosmo-workspace/cosmo/pkg/cli"
)

func TestGenerateUserAddon(t *testing.T) {
	if _, err := exec.LookPath("kustomize"); err != nil {
		if _, err := exec.LookPath("kubectl"); err != nil {
			t.Skip("neither kustomize nor kubectl is in PATH (make test installs kustomize in bin/ and puts bin/ in PATH)")
		}
	}

	input := `apiVersion: v1
kind: ServiceAccount
metadata:
  name: sa
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: "{{USER_NAME}}-view"
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: view
subjects:
- kind: ServiceAccount
  name: sa
  namespace: "{{NAMESPACE}}"
`
	tests := []struct {
		name         string
		args         []string
		wantKind     string
		wantNoPrefix bool
		wantNames    map[string]int // the names in rawYaml and the counts (the subject has the name of the ServiceAccount)
	}{
		{name: "default", wantKind: "Template", wantNoPrefix: true,
			wantNames: map[string]int{"name: sa": 2, "name: '{{USER_NAME}}-view'": 1, "name: view": 1}},
		{name: "--cluster-scope", args: []string{"--cluster-scope"}, wantKind: "ClusterTemplate", wantNoPrefix: true,
			wantNames: map[string]int{"name: sa": 2, "name: '{{USER_NAME}}-view'": 1, "name: view": 1}},
		{name: "--user-prefix", args: []string{"--user-prefix"}, wantKind: "Template", wantNoPrefix: false,
			wantNames: map[string]int{"name: '{{INSTANCE}}-sa'": 2, "name: '{{INSTANCE}}-{{USER_NAME}}-view'": 1, "name: view": 1}},
		{name: "--cluster-scope --user-prefix", args: []string{"--cluster-scope", "--user-prefix"}, wantKind: "ClusterTemplate", wantNoPrefix: false,
			wantNames: map[string]int{"name: '{{INSTANCE}}-sa'": 2, "name: '{{INSTANCE}}-{{USER_NAME}}-view'": 1, "name: view": 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := runGenerateUserAddon(t, input, tt.args...)

			var tmpl struct {
				Kind     string `json:"kind"`
				Metadata struct {
					Annotations map[string]string `json:"annotations"`
				} `json:"metadata"`
				Spec struct {
					RawYaml string `json:"rawYaml"`
				} `json:"spec"`
			}
			if err := yaml.Unmarshal(out, &tmpl); err != nil {
				t.Fatalf("failed to unmarshal the output: %v\n%s", err, out)
			}
			if tmpl.Kind != tt.wantKind {
				t.Errorf("kind = %s, want %s", tmpl.Kind, tt.wantKind)
			}
			if got := tmpl.Metadata.Annotations[cosmov1alpha1.TemplateAnnKeyDisableNamePrefix] == "true"; got != tt.wantNoPrefix {
				t.Errorf("annotation %s is %v, want %v", cosmov1alpha1.TemplateAnnKeyDisableNamePrefix, got, tt.wantNoPrefix)
			}
			for name, want := range tt.wantNames {
				if got := strings.Count(tmpl.Spec.RawYaml, name+"\n"); got != want {
					t.Errorf("rawYaml has %q %d times, want %d:\n%s", name, got, want, tmpl.Spec.RawYaml)
				}
			}
		})
	}
}

// runGenerateUserAddon runs `cosmoctl template generate useraddon` with the input as stdin and returns the output.
func runGenerateUserAddon(t *testing.T, input string, args ...string) []byte {
	t.Helper()
	tmpDir := t.TempDir()
	t.Setenv("TMPDIR", tmpDir)

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteString(input); err != nil {
		t.Fatal(err)
	}
	w.Close()
	stdin := os.Stdin
	os.Stdin = r
	defer func() {
		os.Stdin = stdin
		r.Close()
	}()

	out := bytes.Buffer{}
	cmd := &cobra.Command{}
	cmd.SetOut(&out)
	AddCommand(cmd, cli.NewRootOptions())
	cmd.SetArgs(append([]string{"template", "generate", "useraddon", "--name", "addon", "--no-header"}, args...))
	if err := cmd.Execute(); err != nil {
		t.Fatalf("cosmoctl template generate useraddon %v: %v", args, err)
	}

	// the command removes the temporary directory of kustomize
	if left, err := os.ReadDir(tmpDir); err != nil || len(left) != 0 {
		t.Errorf("TMPDIR has %v (err: %v), want nothing", left, err)
	}
	return out.Bytes()
}
