package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tylerai/ai-router/internal/config"
)

func TestLoadCreatesDefaultWhenMissing(t *testing.T) {
	dir := t.TempDir()
	// Point the config to a temp dir by overriding the home dir via env
	t.Setenv("HOME", dir)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.DefaultAgent != "claude" {
		t.Errorf("DefaultAgent = %q, want %q", cfg.DefaultAgent, "claude")
	}
	if _, ok := cfg.Agents["claude"]; !ok {
		t.Error("expected claude agent in config")
	}
	if _, ok := cfg.Agents["codex"]; !ok {
		t.Error("expected codex agent in config")
	}

	// File should now exist
	cfgPath := filepath.Join(dir, ".ai-router", "config.yaml")
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		t.Error("config file was not created")
	}
}

func TestLoadExistingConfig(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	// Write a custom config
	aiDir := filepath.Join(dir, ".ai-router")
	_ = os.MkdirAll(aiDir, 0o755)
	customYAML := `default_agent: codex
agents:
  codex:
    command: codex
    args: []
    enabled: true
    mode: one_shot
    prompt_template: "{prompt}"
    timeout_seconds: 60
limits:
  auto_switch: false
  fallback_order: [codex]
  classify_nonzero_exit_as_failure: false
context:
  max_history_messages: 5
  include_git_diff: false
  include_recent_files: false
  max_context_chars: 5000
logging:
  level: debug
  redact_patterns: []
`
	_ = os.WriteFile(filepath.Join(aiDir, "config.yaml"), []byte(customYAML), 0o644)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.DefaultAgent != "codex" {
		t.Errorf("DefaultAgent = %q, want %q", cfg.DefaultAgent, "codex")
	}
	if cfg.Context.MaxContextChars != 5000 {
		t.Errorf("MaxContextChars = %d, want 5000", cfg.Context.MaxContextChars)
	}
	if cfg.Limits.AutoSwitch {
		t.Error("AutoSwitch should be false")
	}
}
