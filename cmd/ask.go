package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var askCmd = &cobra.Command{
	Use:   "ask \"<prompt>\"",
	Short: "One-shot prompt using the default agent",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		agent := cfg.DefaultAgent
		if agent == "" {
			return fmt.Errorf("no default_agent set in config")
		}
		runWithFallback(args[0], agent)
		return nil
	},
}

var runCmd = &cobra.Command{
	Use:   "run \"<prompt>\"",
	Short: "One-shot prompt using an explicit agent",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagAgent == "" {
			flagAgent = cfg.DefaultAgent
		}
		if flagAgent == "" {
			fmt.Fprintln(os.Stderr, "specify --agent or set default_agent in config")
			os.Exit(1)
		}
		runWithFallback(args[0], flagAgent)
		return nil
	},
}

func init() {
	runCmd.Flags().StringVar(&flagAgent, "agent", "", "Agent to use")
	rootCmd.AddCommand(askCmd)
	rootCmd.AddCommand(runCmd)
}
