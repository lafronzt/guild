package sessions_test

import (
	"strings"
	"testing"

	"github.com/tylerai/ai-router/internal/providers"
	"github.com/tylerai/ai-router/internal/sessions"
)

func TestGenerateHandoff_ContainsRequiredSections(t *testing.T) {
	setupSessionsDir(t)

	s, _ := sessions.New("Add auth middleware", "claude", "/tmp/myrepo", "main", "abc123")

	result := &providers.RunResult{
		Agent:         "claude",
		Prompt:        "Add auth middleware",
		Status:        "limit_hit",
		ExitCode:      1,
		DetectedFail:  providers.FailureUsageLimit,
		StdoutSummary: "Partially implemented middleware",
		StderrSummary: "Usage limit reached",
	}
	sessions.AddRun(s, result)

	handoff := sessions.GenerateHandoff(s, nil, 30000, "")

	checks := []string{
		"Original goal",
		"Add auth middleware",
		"Repository",
		"Current branch",
		"Previous agent",
		"What happened so far",
		"usage_limit",
	}

	for _, check := range checks {
		if !strings.Contains(handoff, check) {
			t.Errorf("handoff missing expected section/content: %q", check)
		}
	}
}

func TestGenerateHandoff_Truncation(t *testing.T) {
	setupSessionsDir(t)

	s, _ := sessions.New("big task", "claude", "/tmp/repo", "main", "")

	// A very long prompt to force truncation
	longPrompt := strings.Repeat("x", 50000)
	s.OriginalPrompt = longPrompt

	handoff := sessions.GenerateHandoff(s, nil, 100, "next step here")

	if len(handoff) > 300 {
		t.Errorf("expected handoff to be truncated, got %d chars", len(handoff))
	}
}

func TestGenerateHandoff_WithNextInstruction(t *testing.T) {
	setupSessionsDir(t)

	s, _ := sessions.New("fix bug", "claude", "/tmp/repo", "main", "")

	handoff := sessions.GenerateHandoff(s, nil, 30000, "focus on the login handler")
	if !strings.Contains(handoff, "focus on the login handler") {
		t.Error("next instruction not found in handoff")
	}
}
