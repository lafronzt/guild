package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tylerai/ai-router/internal/git"
	"github.com/tylerai/ai-router/internal/sessions"
)

var shellCmd = &cobra.Command{
	Use:   "shell",
	Short: "Enter interactive shell mode",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runShell()
	},
}

func runShell() error {
	cwd, _ := os.Getwd()
	currentAgent := cfg.DefaultAgent
	var currentSession *sessions.Session
	if gitCtx := git.Collect(0); gitCtx != nil && gitCtx.IsRepo {
		cwd = gitCtx.RepoRoot
	}

	// Try to resume the latest session for this repo
	if s, err := sessions.LatestForRepo(cwd); err == nil {
		currentSession = s
		currentAgent = s.ActiveAgent
	}

	fmt.Printf("AI Router Shell (agent: %s)\n", capitalize(currentAgent))
	fmt.Println("Type /help for commands, /exit to quit.")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Printf("[%s] > ", currentAgent)
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "/") {
			parts := strings.Fields(line)
			command := parts[0]
			rest := ""
			if len(parts) > 1 {
				rest = strings.Join(parts[1:], " ")
			}

			switch command {
			case "/exit", "/quit":
				fmt.Println("Goodbye.")
				return nil

			case "/help":
				fmt.Println("Commands:")
				fmt.Println("  /agent <name>       Switch active agent")
				fmt.Println("  /ask <prompt>       Run a one-shot prompt")
				fmt.Println("  /continue [agent]   Continue current session")
				fmt.Println("  /status             Show current session status")
				fmt.Println("  /history            List recent sessions")
				fmt.Println("  /help               Show this help")
				fmt.Println("  /exit               Exit shell")

			case "/agent":
				if rest == "" {
					fmt.Println("Usage: /agent <name>")
					continue
				}
				if _, ok := adapters[rest]; !ok {
					fmt.Printf("Unknown agent %q\n", rest)
					continue
				}
				currentAgent = rest
				if currentSession != nil {
					currentSession.ActiveAgent = rest
					_ = sessions.Save(currentSession)
				}
				fmt.Printf("Switched to agent: %s\n", capitalize(currentAgent))

			case "/ask":
				if rest == "" {
					fmt.Println("Usage: /ask <prompt>")
					continue
				}
				flagAuto = true
				currentSession = runWithFallbackForSession(rest, currentAgent, currentSession)
				if currentSession != nil {
					currentAgent = currentSession.ActiveAgent
				}

			case "/continue":
				agent := currentAgent
				if rest != "" {
					agent = rest
				}
				if currentSession == nil {
					fmt.Println("No active session.")
					continue
				}
				var gitCtx *git.Context
				if !flagNoGitContext {
					gitCtx = git.Collect(cfg.Context.MaxContextChars / 2)
				}
				handoff := sessions.GenerateHandoff(currentSession, gitCtx, cfg.Context.MaxContextChars, "")
				flagAuto = true
				currentSession = runWithFallbackForSession(handoff, agent, currentSession)
				if currentSession != nil {
					currentAgent = currentSession.ActiveAgent
				}

			case "/status":
				if currentSession == nil {
					fmt.Printf("Agent: %s | No active session\n", currentAgent)
				} else {
					fmt.Printf("Session: %s | Agent: %s | Runs: %d\n",
						currentSession.ID, currentAgent, len(currentSession.Runs))
				}

			case "/history":
				all, err := sessions.List()
				if err != nil {
					fmt.Printf("Error: %v\n", err)
					continue
				}
				for _, s := range all {
					fmt.Printf("  %s  %-10s  %s\n", s.UpdatedAt.Format("2006-01-02 15:04"), s.ActiveAgent, s.ID)
				}

			default:
				fmt.Printf("Unknown command: %s (type /help)\n", command)
			}
			continue
		}

		// Plain text → treat as /ask
		flagAuto = true
		currentSession = runWithFallbackForSession(line, currentAgent, currentSession)
		if currentSession != nil {
			currentAgent = currentSession.ActiveAgent
		}
	}
	return nil
}

func init() {
	rootCmd.AddCommand(shellCmd)
}
