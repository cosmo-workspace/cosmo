package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	. "github.com/cosmo-workspace/cosmo/pkg/snap"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/cosmo-workspace/cosmo/pkg/cli"
)

func TestCommandRoot(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "cosmoctl root suite")
}

var _ = Describe("help", func() {
	It("should match snapshot", func() {
		o := cli.NewRootOptions()
		rootCmd := NewRootCmd(o)

		out := bytes.Buffer{}
		rootCmd.SetOut(&out)
		rootCmd.SetArgs([]string{"--help"})
		err := rootCmd.Execute()
		Expect(err).ShouldNot(HaveOccurred())
		Expect(out.String()).To(MatchSnapShot())
	})
})

var _ = Describe("errors", func() {
	run := func(args ...string) (string, string) {
		rootCmd := NewRootCmd(cli.NewRootOptions())
		out := bytes.Buffer{}
		rootCmd.SetOut(&out)
		rootCmd.SetErr(&out)
		rootCmd.SetArgs(args)
		cmd, err := rootCmd.ExecuteC()
		Expect(err).Should(HaveOccurred())
		printed := bytes.Buffer{}
		printError(&printed, cmd, err)
		return out.String(), printed.String()
	}

	It("prints an unknown command once with the hint", func() {
		cobraOut, printed := run("nosuch")
		Expect(cobraOut).Should(BeEmpty())
		Expect(strings.Count(printed, "Error:")).Should(Equal(1))
		Expect(printed).Should(ContainSubstring(`unknown command "nosuch" for "cosmoctl"`))
		Expect(printed).Should(ContainSubstring("Run 'cosmoctl --help' for usage."))
	})

	It("prints a flag error once, with the usage", func() {
		cobraOut, printed := run("user", "get", "--bogus")
		Expect(cobraOut).Should(ContainSubstring("Usage:"))
		Expect(cobraOut).ShouldNot(ContainSubstring("Error:"))
		Expect(strings.Count(printed, "Error:")).Should(Equal(1))
		Expect(printed).Should(ContainSubstring("unknown flag: --bogus"))
		Expect(printed).ShouldNot(ContainSubstring("Run '"))
	})

	It("prints an argument error of a subcommand once, without the hint", func() {
		cobraOut, printed := run("completion", "bash", "extra")
		Expect(cobraOut).Should(ContainSubstring("Usage:"))
		Expect(cobraOut).ShouldNot(ContainSubstring("Error:"))
		Expect(strings.Count(printed, "Error:")).Should(Equal(1))
		Expect(printed).ShouldNot(ContainSubstring("Run '"))
	})
})

var _ = Describe("aliases", func() {
	It("are not the name of the command and are not repeated", func() {
		var dup []string
		var walk func(cmd *cobra.Command)
		walk = func(cmd *cobra.Command) {
			seen := map[string]bool{cmd.Name(): true}
			for _, a := range cmd.Aliases {
				if seen[a] {
					dup = append(dup, cmd.CommandPath()+": "+a)
				}
				seen[a] = true
			}
			for _, c := range cmd.Commands() {
				walk(c)
			}
		}
		walk(NewRootCmd(cli.NewRootOptions()))
		Expect(dup).Should(BeEmpty())
	})
})

var _ = Describe("commands", func() {
	DescribeTable("are found from the root command",
		func(want string, args ...string) {
			cmd, _, err := NewRootCmd(cli.NewRootOptions()).Find(args)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(cmd.CommandPath()).Should(Equal(want))
		},
		Entry(nil, "cosmoctl update user display-name", "update", "user", "display-name", "tom", "Tom"),
		Entry(nil, "cosmoctl update user deletepolicy", "update", "us", "deletepolicy", "tom", "keep"),
		Entry(nil, "cosmoctl update workspace vars", "update", "workspace", "vars", "ws1"),
		Entry(nil, "cosmoctl update workspace deletepolicy", "update", "ws", "deletepolicy", "ws1", "keep"),
		Entry(nil, "cosmoctl update network", "update", "network", "ws1", "--port", "8080"),
		Entry(nil, "cosmoctl create user", "create", "user", "tom"),
		Entry(nil, "cosmoctl get workspace", "get", "workspace"),
		Entry(nil, "cosmoctl delete user", "delete", "user", "tom"),
		Entry(nil, "cosmoctl resume workspace", "resume", "workspace", "ws1"),
		Entry(nil, "cosmoctl suspend workspace", "suspend", "workspace", "ws1"),
	)
})

var _ = Describe("arguments", func() {
	// execute runs cosmoctl with the arguments, and returns its output and error
	execute := func(args ...string) (string, error) {
		rootCmd := NewRootCmd(cli.NewRootOptions())
		out := bytes.Buffer{}
		rootCmd.SetOut(&out)
		rootCmd.SetErr(&out)
		rootCmd.SetIn(&bytes.Buffer{})
		rootCmd.SetArgs(args)
		err := rootCmd.Execute()
		return out.String(), err
	}

	// walk calls f with each command
	var walk func(cmd *cobra.Command, f func(cmd *cobra.Command))
	walk = func(cmd *cobra.Command, f func(cmd *cobra.Command)) {
		f(cmd)
		for _, c := range cmd.Commands() {
			walk(c, f)
		}
	}

	It("fail on an unknown subcommand of each command with subcommands", func() {
		walk(NewRootCmd(cli.NewRootOptions()), func(cmd *cobra.Command) {
			if !cmd.HasSubCommands() {
				return
			}
			args := append(strings.Fields(cmd.CommandPath())[1:], "nosuch")
			_, err := execute(args...)
			Expect(err).Should(MatchError(ContainSubstring(`unknown command "nosuch" for "%s"`, cmd.CommandPath())),
				cmd.CommandPath())
		})
	})

	It("suggest a subcommand", func() {
		_, err := execute("user", "creat")
		Expect(err).Should(MatchError(ContainSubstring("Did you mean this?\n\tcreate\n")))
	})

	It("are checked by each command without subcommands", func() {
		walk(NewRootCmd(cli.NewRootOptions()), func(cmd *cobra.Command) {
			// the help command of cobra takes a command
			if cmd.HasSubCommands() || cmd.Name() == "help" {
				return
			}
			Expect(cmd.Args).ShouldNot(BeNil(), cmd.CommandPath())
		})
	})

	DescribeTable("fail on extra arguments",
		func(want string, args ...string) {
			_, err := execute(args...)
			Expect(err).Should(MatchError(ContainSubstring(want)))
		},
		Entry(nil, `unknown command "extra" for "cosmoctl version"`, "version", "extra"),
		Entry(nil, `unknown command "extra" for "cosmoctl template generate workspace"`,
			"template", "generate", "workspace", "extra"),
		Entry(nil, `unknown command "extra" for "cosmoctl template validate"`, "template", "validate", "-f", "-", "extra"),
		Entry(nil, "accepts at most 1 arg(s), received 2", "workspace", "create", "ws1", "extra", "--template", "tmpl"),
		Entry(nil, "accepts at most 2 arg(s), received 3", "user", "update", "display-name", "tom", "Tom", "extra"),
		Entry(nil, "accepts at most 2 arg(s), received 3", "workspace", "update", "deletepolicy", "ws1", "keep", "extra"),
	)

	It("print the help of a command with subcommands without arguments", func() {
		out, err := execute("user")
		Expect(err).ShouldNot(HaveOccurred())
		Expect(out).Should(ContainSubstring("Available Commands:"))
	})
})
