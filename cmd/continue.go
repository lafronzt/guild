package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tylerai/ai-router/internal/git"
	"github.com/tylerai/ai-router/internal/sessions"
)

var (
	flagSession  string
	flagNext     string
	flagSwitchTo string
)

var continueCmd = &cobra.Command{
	Use:   "continue",
	Short: "Continue an existing session with a new agent or handoff",
	RunE: func(cmd *cobra.Command, args []string) error {
		sess, err := resolveSession(flagSession)
		if err != nil {
			return err
		}

		agent := flagAgent
		if agent == "" {
			agent = sess.ActiveAgent
		}

		var gitCtx *git.Context
		if !flagNoGitContext {
			gitCtx = git.Collect(cfg.Context.MaxContextChars / 2)
		}

		handoff := sessions.GenerateHandoff(sess, gitCtx, cfg.Context.MaxContextChars, flagNext)

		fmt.Printf("Continuing session %s with agent %s\n\n", sess.ID, capitalize(agent))
		runWithFallbackForSession(handoff, agent, sess)
		return nil
	},
}

var switchCmd = &cobra.Command{
	Use:   "switch",
	Short: "Switch the active agent for a session",
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagSwitchTo == "" {
			return fmt.Errorf("--to is required")
		}
		sess, err := resolveSession(flagSession)
		if err != nil {
			return err
		}
		old := sess.ActiveAgent
		sess.ActiveAgent = flagSwitchTo
		if err := sessions.Save(sess); err != nil {
			return err
		}
		fmt.Printf("Session %s: switched from %s to %s\n", sess.ID, old, flagSwitchTo)
		return nil
	},
}

func resolveSession(id string) (*sessions.Session, error) {
	if id != "" {
		return sessions.Load(id)
	}
	cwd, _ := os.Getwd()
	if gitCtx := git.Collect(0); gitCtx != nil && gitCtx.IsRepo {
		cwd = gitCtx.RepoRoot
	}
	return sessions.LatestForRepo(cwd)
}

func init() {
	continueCmd.Flags().StringVar(&flagAgent, "agent", "", "Agent to continue with")
	continueCmd.Flags().StringVar(&flagSession, "session", "", "Session ID (defaults to most recent for repo)")
	continueCmd.Flags().StringVar(&flagNext, "next", "", "Additional instruction for the continuation")

	switchCmd.Flags().StringVar(&flagSwitchTo, "to", "", "Agent to switch to")
	switchCmd.Flags().StringVar(&flagSession, "session", "", "Session ID (defaults to most recent for repo)")

	rootCmd.AddCommand(continueCmd)
	rootCmd.AddCommand(switchCmd)
}
