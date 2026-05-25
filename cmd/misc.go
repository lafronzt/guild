package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
	"github.com/tylerai/ai-router/internal/config"
	"github.com/tylerai/ai-router/internal/sessions"
	"github.com/tylerai/ai-router/internal/utils"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current session status and active agent",
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, _ := os.Getwd()
		sess, err := resolveSession("")
		if flagJSON {
			type out struct {
				CWD          string `json:"cwd"`
				DefaultAgent string `json:"default_agent"`
				Session      any    `json:"session"`
				Error        string `json:"error,omitempty"`
			}
			o := out{CWD: cwd, DefaultAgent: cfg.DefaultAgent}
			if err != nil {
				o.Error = err.Error()
			} else {
				o.Session = sess
			}
			printJSON(o)
			return nil
		}
		fmt.Printf("CWD:           %s\n", cwd)
		fmt.Printf("Default agent: %s\n", cfg.DefaultAgent)
		if err != nil {
			fmt.Printf("Session:       none (%v)\n", err)
		} else {
			fmt.Printf("Session:       %s\n", sess.ID)
			fmt.Printf("Active agent:  %s\n", sess.ActiveAgent)
			fmt.Printf("Runs:          %d\n", len(sess.Runs))
			fmt.Printf("Updated:       %s\n", sess.UpdatedAt.Format("2006-01-02 15:04:05"))
		}
		return nil
	},
}

var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "List recent sessions",
	RunE: func(cmd *cobra.Command, args []string) error {
		all, err := sessions.List()
		if err != nil {
			return err
		}
		if flagJSON {
			printJSON(all)
			return nil
		}
		if len(all) == 0 {
			fmt.Println("No sessions found.")
			return nil
		}
		fmt.Printf("%-40s %-10s %-20s %s\n", "ID", "AGENT", "UPDATED", "PROMPT")
		for _, s := range all {
			prompt := s.OriginalPrompt
			if len(prompt) > 40 {
				prompt = prompt[:37] + "..."
			}
			fmt.Printf("%-40s %-10s %-20s %s\n",
				s.ID, s.ActiveAgent,
				s.UpdatedAt.Format("2006-01-02 15:04"), prompt)
		}
		return nil
	},
}

var agentsCmd = &cobra.Command{
	Use:   "agents",
	Short: "List configured agents and their availability",
	RunE: func(cmd *cobra.Command, args []string) error {
		type agentInfo struct {
			ID        string `json:"id"`
			Command   string `json:"command"`
			Enabled   bool   `json:"enabled"`
			Available bool   `json:"available"`
		}
		var info []agentInfo
		for id, a := range adapters {
			info = append(info, agentInfo{
				ID:        id,
				Command:   a.Config().Command,
				Enabled:   a.Config().Enabled,
				Available: a.IsAvailable(),
			})
		}
		if flagJSON {
			printJSON(info)
			return nil
		}
		fmt.Printf("%-12s %-12s %-10s %s\n", "NAME", "COMMAND", "ENABLED", "AVAILABLE")
		for _, i := range info {
			avail := "no"
			if i.Available {
				avail = "yes"
			}
			fmt.Printf("%-12s %-12s %-10v %s\n", i.ID, i.Command, i.Enabled, avail)
		}
		return nil
	},
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Create default config at ~/.ai-router/config.yaml",
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := config.WriteDefault()
		if err != nil {
			return err
		}
		fmt.Printf("Config written to %s\n", path)
		return nil
	},
}

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check provider executables and configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		type check struct {
			Agent     string `json:"agent"`
			Command   string `json:"command"`
			Available bool   `json:"available"`
			Path      string `json:"path,omitempty"`
			Error     string `json:"error,omitempty"`
		}
		var checks []check
		for id, a := range adapters {
			path, err := exec.LookPath(a.Config().Command)
			c := check{Agent: id, Command: a.Config().Command}
			if err != nil {
				c.Available = false
				c.Error = err.Error()
			} else {
				c.Available = true
				c.Path = path
			}
			checks = append(checks, c)
		}

		if flagJSON {
			printJSON(checks)
			return nil
		}

		fmt.Println("AI Router Doctor")
		fmt.Println("Config:", utils.ConfigPath())
		fmt.Println()
		for _, c := range checks {
			status := "✓"
			if !c.Available {
				status = "✗"
			}
			if c.Available {
				fmt.Printf("  %s %s → %s\n", status, c.Agent, c.Path)
			} else {
				fmt.Printf("  %s %s → not found (%s)\n", status, c.Agent, c.Error)
			}
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(historyCmd)
	rootCmd.AddCommand(agentsCmd)
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(doctorCmd)
}
