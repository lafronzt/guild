package integration_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tylerai/ai-router/internal/config"
	"github.com/tylerai/ai-router/internal/providers"
	"github.com/tylerai/ai-router/internal/runner"
	"github.com/tylerai/ai-router/internal/sessions"
)

// TestRunLimitFallbackFlow simulates: run → limit detected → fallback selected → session updated.
func TestRunLimitFallbackFlow(t *testing.T) {
	// Setup temp home dir for sessions/config
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	_ = os.MkdirAll(filepath.Join(dir, ".ai-router", "sessions"), 0o755)

	cfg := &config.Config{
		DefaultAgent: "claude",
		Agents: map[string]config.AgentConfig{
			"claude": {
				Command:        "false", // always fails with exit 1
				Args:           []string{},
				Enabled:        true,
				PromptTemplate: "{prompt}",
				TimeoutSeconds: 5,
			},
			"codex": {
				Command:        "echo",
				Args:           []string{},
				Enabled:        true,
				PromptTemplate: "{prompt}",
				TimeoutSeconds: 5,
			},
		},
		Limits: config.LimitsConfig{
			AutoSwitch:               true,
			FallbackOrder:            []string{"claude", "codex"},
			ClassifyNonzeroAsFailure: true,
		},
		Context: config.ContextConfig{
			MaxContextChars: 30000,
		},
	}

	adapters := providers.BuildAdapters(cfg)

	// Create a session
	sess, err := sessions.New("implement auth", "claude", "/tmp/repo", "main", "abc123")
	if err != nil {
		t.Fatalf("New session: %v", err)
	}

	// Step 1: Run claude (will fail with exit 1 via `false`)
	claudeAdapter, _ := providers.Get(adapters, "claude")
	result, err := runner.Run(claudeAdapter, "implement auth", cfg, runner.RunOpts{})
	if err != nil {
		t.Fatalf("Run claude: %v", err)
	}

	if result.ExitCode == 0 {
		t.Skip("'false' command not available; skipping integration test")
	}

	// Step 2: Detected failure should be nonzero_exit
	if result.DetectedFail != providers.FailureNonzeroExit {
		t.Errorf("DetectedFail = %q, want %q", result.DetectedFail, providers.FailureNonzeroExit)
	}

	// Step 3: Record run in session
	if err := sessions.AddRun(sess, result); err != nil {
		t.Fatalf("AddRun: %v", err)
	}

	// Step 4: Select fallback
	tried := []string{"claude"}
	next := runner.NextFallback(cfg, adapters, tried)
	if next != "codex" {
		t.Errorf("NextFallback = %q, want %q", next, "codex")
	}

	// Step 5: Switch session to fallback agent
	sess.ActiveAgent = next
	if err := sessions.Save(sess); err != nil {
		t.Fatalf("Save: %v", err)
	}

	// Step 6: Run codex (echo succeeds)
	codexAdapter, _ := providers.Get(adapters, next)
	result2, err := runner.Run(codexAdapter, "implement auth", cfg, runner.RunOpts{})
	if err != nil {
		t.Fatalf("Run codex: %v", err)
	}
	if result2.Status != "success" {
		t.Errorf("codex run status = %q, want success", result2.Status)
	}

	// Step 7: Verify session reflects updated agent and two runs
	if err := sessions.AddRun(sess, result2); err != nil {
		t.Fatalf("AddRun codex: %v", err)
	}
	loaded, err := sessions.Load(sess.ID)
	if err != nil {
		t.Fatalf("Load session: %v", err)
	}
	if loaded.ActiveAgent != "codex" {
		t.Errorf("ActiveAgent = %q, want codex", loaded.ActiveAgent)
	}
	if len(loaded.Runs) != 2 {
		t.Errorf("expected 2 runs, got %d", len(loaded.Runs))
	}
	if loaded.Runs[0].DetectedFail != providers.FailureNonzeroExit {
		t.Errorf("first run should have nonzero_exit failure")
	}
	if loaded.Runs[1].Status != "success" {
		t.Errorf("second run should be success")
	}
}
