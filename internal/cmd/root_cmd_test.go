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
