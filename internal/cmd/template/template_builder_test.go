package template

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The builder returns an error, not panic, when it cannot create the temporary directory.
func TestTempKustomizeBuilderNoTMPDIR(t *testing.T) {
	if _, err := exec.LookPath("kustomize"); err != nil {
		if _, err := exec.LookPath("kubectl"); err != nil {
			t.Skip("neither kustomize nor kubectl is in PATH (make test installs kustomize in bin/ and puts bin/ in PATH)")
		}
	}
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "not-found"))

	_, err := NewTempKustomizeBuilder().Resources("apiVersion: v1\nkind: ServiceAccount\nmetadata:\n  name: sa\n").Build(context.Background())
	if err == nil || !strings.Contains(err.Error(), "failed to create a temporary directory") {
		t.Errorf("Build() error = %v, want the error of the temporary directory", err)
	}
}
