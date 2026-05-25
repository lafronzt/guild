package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/tylerai/ai-router/internal/git"
	"github.com/tylerai/ai-router/internal/logger"
	"github.com/tylerai/ai-router/internal/providers"
	"github.com/tylerai/ai-router/internal/runner"
	"github.com/tylerai/ai-router/internal/sessions"
)

func runWithFallback(prompt, agentName string) {
	tried := []string{}

	for {
		adapter, err := providers.Get(adapters, agentName)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		cwd, _ := os.Getwd()
		repoName := filepath.Base(cwd)

		var gitCtx *git.Context
		if !flagNoGitContext {
			gitCtx = git.Collect(cfg.Context.MaxContextChars / 2)
		}

		repoPath := cwd
		branch := ""
		commit := ""
		if gitCtx != nil && gitCtx.IsRepo {
			repoPath = gitCtx.RepoRoot
			branch = gitCtx.Branch
			commit = gitCtx.LatestCommit
		}

		// Create session on first run
		var sess *sessions.Session
		if len(tried) == 0 {
			sess, err = sessions.New(prompt, agentName, repoPath, branch, commit)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: could not create session: %v\n", err)
			}
		}

		printHeader(agentName, repoName, sess)

		logger.Infof("run start agent=%s session=%s", agentName, sessionID(sess))

		result, err := runner.Run(adapter, prompt, cfg, runner.RunOpts{DryRun: flagDryRun})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Run error: %v\n", err)
			return
		}

		if sess != nil {
			_ = sessions.AddRun(sess, result)
		}

		logger.Infof("run end agent=%s exit=%d failure=%s session=%s",
			agentName, result.ExitCode, result.DetectedFail, sessionID(sess))

		if result.Status == "success" {
			printSummary(result, gitCtx)
			return
		}

		// Failure or limit hit
		tried = append(tried, agentName)

		if !cfg.Limits.AutoSwitch || flagNoAutoSwitch {
			fmt.Printf("\nAgent %s failed (status: %s).\n", agentName, result.Status)
			return
		}

		next := runner.NextFallback(cfg, adapters, tried)
		if next == "" {
			fmt.Println("\nAll fallback providers exhausted. Final failure summary:")
			printFailSummary(tried, result)
			return
		}

		fmt.Printf("\n%s hit %s.\nSwitching to %s with generated handoff context...\n\n",
			capitalize(agentName), string(result.DetectedFail), capitalize(next))

		if !flagAuto && !flagYes {
			if !confirm(fmt.Sprintf("Switch to %s?", next)) {
				fmt.Println("Aborted.")
				return
			}
		}

		// Build handoff prompt for the next agent
		if sess != nil {
			prompt = sessions.GenerateHandoff(sess, gitCtx, cfg.Context.MaxContextChars, "")
			sess.ActiveAgent = next
			_ = sessions.Save(sess)
		}
		agentName = next
	}
}

func printHeader(agent, repo string, sess *sessions.Session) {
	fmt.Println("AI Router")
	fmt.Printf("Agent:   %s\n", capitalize(agent))
	if repo != "" {
		fmt.Printf("Repo:    %s\n", repo)
	}
	if sess != nil {
		fmt.Printf("Session: %s\n", sess.ID)
	}
	fmt.Printf("Time:    %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Println()
	fmt.Println("Running...")
	fmt.Println()
}

func printSummary(result *providers.RunResult, gitCtx *git.Context) {
	fmt.Println("\nDone.")
	fmt.Printf("\nAgent used: %s\n", capitalize(result.Agent))
	if gitCtx != nil && len(gitCtx.ChangedFiles) > 0 {
		fmt.Println("Files changed:")
		for _, f := range gitCtx.ChangedFiles {
			fmt.Printf("  - %s\n", f)
		}
	}
}

func printFailSummary(tried []string, last *providers.RunResult) {
	fmt.Printf("Tried: %v\n", tried)
	fmt.Printf("Last exit code: %d\n", last.ExitCode)
	if last.StderrSummary != "" {
		fmt.Printf("Last error: %s\n", last.StderrSummary)
	}
}

func sessionID(s *sessions.Session) string {
	if s == nil {
		return ""
	}
	return s.ID
}

func capitalize(s string) string {
	if len(s) == 0 {
		return s
	}
	return string(s[0]-32) + s[1:]
}
