/*
Copyright © 2024 cosmo-workspace
*/
package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"github.com/cosmo-workspace/cosmo/internal/cmd/create"
	del "github.com/cosmo-workspace/cosmo/internal/cmd/delete"
	"github.com/cosmo-workspace/cosmo/internal/cmd/get"
	"github.com/cosmo-workspace/cosmo/internal/cmd/login"
	"github.com/cosmo-workspace/cosmo/internal/cmd/resume"
	"github.com/cosmo-workspace/cosmo/internal/cmd/suspend"
	"github.com/cosmo-workspace/cosmo/internal/cmd/template"
	"github.com/cosmo-workspace/cosmo/internal/cmd/update"
	"github.com/cosmo-workspace/cosmo/internal/cmd/user"
	"github.com/cosmo-workspace/cosmo/internal/cmd/version"
	"github.com/cosmo-workspace/cosmo/internal/cmd/workspace"
	"github.com/cosmo-workspace/cosmo/pkg/cli"
)

func NewRootCmd(o *cli.RootOptions) *cobra.Command {

	rootCmd := &cobra.Command{
		Use:   "cosmoctl",
		Short: "Command line tool for cosmo API",
		Long: `
Command line tool for cosmo API
Complete documentation is available at http://github.com/cosmo-workspace/cosmo

MIT 2024 cosmo-workspace/cosmo
`,
		// Execute prints the errors, so that they are printed once
		SilenceErrors: true,
	}
	o.AddFlags(rootCmd)

	version.AddCommand(rootCmd, o)
	login.AddCommand(rootCmd, o)

	create.AddCommand(rootCmd, o)
	get.AddCommand(rootCmd, o)
	del.AddCommand(rootCmd, o)
	resume.AddCommand(rootCmd, o)
	suspend.AddCommand(rootCmd, o)
	update.AddCommand(rootCmd, o)

	user.AddCommand(rootCmd, o)
	workspace.AddCommand(rootCmd, o)
	template.AddCommand(rootCmd, o)

	// add the completion command now, which cobra adds when it runs, so that it is checked below too
	rootCmd.InitDefaultCompletionCmd()
	failOnUnknownSubcommands(rootCmd)

	return rootCmd
}

// failOnUnknownSubcommands makes the commands that only group subcommands fail on an unknown subcommand,
// as the root command does. Cobra checks it only for the root command: the other commands print their help
// and exit with 0.
func failOnUnknownSubcommands(cmd *cobra.Command) {
	for _, c := range cmd.Commands() {
		if c.HasSubCommands() && !c.Runnable() {
			c.Args = unknownSubcommand
			// the help, as cobra prints for a command without arguments
			c.RunE = func(c *cobra.Command, _ []string) error { return c.Help() }
		}
		failOnUnknownSubcommands(c)
	}
}

// unknownSubcommand is the error of the root command of cobra for an unknown subcommand, for other commands.
func unknownSubcommand(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	var suggestions strings.Builder
	if s := cmd.SuggestionsFor(args[0]); len(s) > 0 {
		suggestions.WriteString("\n\nDid you mean this?\n")
		for _, v := range s {
			fmt.Fprintf(&suggestions, "\t%v\n", v)
		}
	}
	return fmt.Errorf("unknown command %q for %q%s", args[0], cmd.CommandPath(), suggestions.String())
}

func Execute(v cli.VersionInfo) {
	o := cli.NewRootOptions()
	o.Versions = v
	rootCmd := NewRootCmd(o)

	if cmd, err := rootCmd.ExecuteC(); err != nil {
		printError(rootCmd.ErrOrStderr(), cmd, err)
		os.Exit(1)
	}
}

// printError prints the error of the command cmd.
func printError(w io.Writer, cmd *cobra.Command, err error) {
	fmt.Fprintln(w, color.RedString("Error: %s", err))
	// the hint that cobra prints with the error of an unknown command (only of the root command)
	if cmd == cmd.Root() && strings.HasPrefix(err.Error(), "unknown command ") {
		fmt.Fprintf(w, "Run '%v --help' for usage.\n", cmd.CommandPath())
	}
}
