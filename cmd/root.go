package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tylerai/ai-router/internal/config"
	"github.com/tylerai/ai-router/internal/logger"
	"github.com/tylerai/ai-router/internal/providers"
)

var (
	flagDryRun         bool
	flagAuto           bool
	flagNoAutoSwitch   bool
	flagNoGitContext    bool
	flagMaxContextChars int
	flagYes            bool
	flagJSON           bool
	flagAgent          string

	cfg      *config.Config
	adapters map[string]*providers.Adapter
)

var rootCmd = &cobra.Command{
	Use:   "ai-router",
	Short: "Route coding tasks across multiple AI CLIs",
	Long:  "ai-router lets you run prompts through any configured AI coding CLI and seamlessly switch providers when limits or failures occur.",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		var err error
		cfg, err = config.Load()
		if err != nil {
			return fmt.Errorf("load config: %w", err)
		}
		logger.Init(cfg.Logging.RedactPatterns)
		adapters = providers.BuildAdapters(cfg)
		if flagMaxContextChars > 0 {
			cfg.Context.MaxContextChars = flagMaxContextChars
		}
		if flagNoAutoSwitch {
			cfg.Limits.AutoSwitch = false
		}
		if flagNoGitContext {
			cfg.Context.IncludeGitDiff = false
		}
		return nil
	},
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&flagDryRun, "dry-run", false, "Print commands without executing")
	rootCmd.PersistentFlags().BoolVar(&flagAuto, "auto", false, "Non-interactive fallback to next provider")
	rootCmd.PersistentFlags().BoolVar(&flagNoAutoSwitch, "no-auto-switch", false, "Disable auto provider switching")
	rootCmd.PersistentFlags().BoolVar(&flagNoGitContext, "no-git-context", false, "Skip git context collection")
	rootCmd.PersistentFlags().IntVar(&flagMaxContextChars, "max-context-chars", 0, "Override max context characters")
	rootCmd.PersistentFlags().BoolVar(&flagYes, "yes", false, "Auto-confirm interactive prompts")
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "Machine-readable JSON output")
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func confirm(question string) bool {
	if flagYes || flagAuto {
		return true
	}
	fmt.Printf("%s [y/N] ", question)
	var answer string
	fmt.Scanln(&answer)
	return answer == "y" || answer == "Y" || answer == "yes"
}
