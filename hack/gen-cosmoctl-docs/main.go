// gen-cosmoctl-docs writes the reference of the commands of cosmoctl as Markdown, one file per command.
// Usage: go run ./hack/gen-cosmoctl-docs <output directory>
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra/doc"

	"github.com/cosmo-workspace/cosmo/internal/cmd"
	"github.com/cosmo-workspace/cosmo/pkg/cli"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: gen-cosmoctl-docs <output directory>")
		os.Exit(2)
	}
	dir := os.Args[1]

	root := cmd.NewRootCmd(cli.NewRootOptions())
	// cosmoctl has the completion command, which cobra adds when it runs.
	root.InitDefaultCompletionCmd()
	// No date in the files, so that they change only when the commands change.
	root.DisableAutoGenTag = true

	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	written := map[string]bool{}
	prepender := func(path string) string {
		written[filepath.Base(path)] = true
		return ""
	}
	link := func(name string) string { return name }
	if err := doc.GenMarkdownTreeCustom(root, dir, prepender, link); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// The files of the commands that no longer exist are left. Report them, to be removed by hand.
	files, err := filepath.Glob(filepath.Join(dir, "cosmoctl*.md"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	stale := false
	for _, f := range files {
		if !written[filepath.Base(f)] {
			fmt.Fprintf(os.Stderr, "%s is not of a command of cosmoctl. Remove it.\n", f)
			stale = true
		}
	}
	if stale {
		os.Exit(1)
	}
}
