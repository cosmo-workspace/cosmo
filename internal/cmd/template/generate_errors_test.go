package template

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/cosmo-workspace/cosmo/pkg/cli"
)

// An error of the command is returned to cosmoctl, which prints it. Cobra prints neither the error nor the usage.
func TestGenerateErrorOutput(t *testing.T) {
	for _, name := range []string{"workspace", "useraddon"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("TMPDIR", t.TempDir())
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			// not YAML, so both commands fail after the options are completed
			if _, err := w.WriteString("{"); err != nil {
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
			root := &cobra.Command{}
			root.SetOut(&out)
			root.SetErr(&out)
			AddCommand(root, cli.NewRootOptions())
			root.SetArgs([]string{"template", "generate", name, "--name", "t"})
			if err := root.Execute(); err == nil {
				t.Fatal("want an error")
			}
			if s := out.String(); strings.Contains(s, "Error:") || strings.Contains(s, "Usage:") {
				t.Errorf("cobra printed:\n%s", s)
			}
		})
	}
}
