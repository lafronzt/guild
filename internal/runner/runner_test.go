package runner_test

import (
	"testing"
	"time"

	"github.com/tylerai/ai-router/internal/config"
	"github.com/tylerai/ai-router/internal/providers"
	"github.com/tylerai/ai-router/internal/runner"
)

func TestRun_CommandNotFound(t *testing.T) {
	cfg := &config.Config{
		Limits: config.LimitsConfig{ClassifyNonzeroAsFailure: true},
	}
	adapter := providers.NewAdapter("missing", config.AgentConfig{
		Command:        "__ai_router_missing_binary__",
		Enabled:        true,
		PromptTemplate: "{prompt}",
		TimeoutSeconds: 1,
	})

	result, err := runner.Run(adapter, "hello", cfg, runner.RunOpts{})
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result.DetectedFail != providers.FailureCmdNotFound {
		t.Fatalf("DetectedFail = %q, want %q", result.DetectedFail, providers.FailureCmdNotFound)
	}
	if result.Status != "failure" {
		t.Fatalf("Status = %q, want failure", result.Status)
	}
	if result.ExitCode != 127 {
		t.Fatalf("ExitCode = %d, want 127", result.ExitCode)
	}
}

func TestRun_TimeoutCancelsProcess(t *testing.T) {
	cfg := &config.Config{
		Limits: config.LimitsConfig{ClassifyNonzeroAsFailure: true},
	}
	adapter := providers.NewAdapter("slow", config.AgentConfig{
		Command:        "/bin/sh",
		Args:           []string{"-c", "sleep 2"},
		Enabled:        true,
		PromptTemplate: "{prompt}",
		TimeoutSeconds: 1,
	})

	start := time.Now()
	result, err := runner.Run(adapter, "ignored", cfg, runner.RunOpts{})
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 1500*time.Millisecond {
		t.Fatalf("Run() took %s, timeout did not cancel promptly", elapsed)
	}
	if result.DetectedFail != providers.FailureTimeout {
		t.Fatalf("DetectedFail = %q, want %q", result.DetectedFail, providers.FailureTimeout)
	}
	if result.Status != "failure" {
		t.Fatalf("Status = %q, want failure", result.Status)
	}
}
