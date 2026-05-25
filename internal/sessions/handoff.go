package sessions

import (
	"fmt"
	"strings"

	"github.com/tylerai/ai-router/internal/git"
	"github.com/tylerai/ai-router/internal/utils"
)

const handoffTemplate = `You are continuing a coding task previously attempted by another AI coding agent.

Original goal:
%s

Repository:
%s

Current branch:
%s

Previous agent:
%s

What happened so far:
%s

Changed files:
%s

Current git diff:
%s

Your task now:
Continue from current repository state, avoid duplicating prior work, complete remaining implementation, run relevant tests, and summarize changes.
`

// GenerateHandoff creates a handoff prompt for the given session and optional next instruction.
func GenerateHandoff(s *Session, gitCtx *git.Context, maxChars int, nextInstruction string) string {
	// Summarize run history
	var history strings.Builder
	for i, r := range s.Runs {
		fmt.Fprintf(&history, "%d. Agent: %s | Status: %s", i+1, r.Agent, r.Status)
		if r.DetectedFail != "" {
			fmt.Fprintf(&history, " | Failure: %s", r.DetectedFail)
		}
		if r.StdoutSummary != "" {
			fmt.Fprintf(&history, "\n   Output: %s", r.StdoutSummary)
		}
		if r.StderrSummary != "" {
			fmt.Fprintf(&history, "\n   Errors: %s", r.StderrSummary)
		}
		history.WriteString("\n")
	}

	previousAgent := s.ActiveAgent
	if len(s.Runs) > 0 {
		previousAgent = s.Runs[len(s.Runs)-1].Agent
	}

	repoPath := s.RepoPath
	branch := s.Branch
	diff := ""
	changedFiles := ""

	if gitCtx != nil && gitCtx.IsRepo {
		branch = gitCtx.Branch
		diff = gitCtx.Diff
		changedFiles = strings.Join(gitCtx.ChangedFiles, "\n")
	}

	prompt := fmt.Sprintf(handoffTemplate,
		s.OriginalPrompt,
		repoPath,
		branch,
		previousAgent,
		history.String(),
		changedFiles,
		diff,
	)

	if nextInstruction != "" {
		prompt += "\nAdditional instruction:\n" + nextInstruction + "\n"
	}

	return utils.Truncate(prompt, maxChars, "handoff prompt")
}
