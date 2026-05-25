package runner_test

import (
	"testing"

	"github.com/tylerai/ai-router/internal/config"
	"github.com/tylerai/ai-router/internal/providers"
	"github.com/tylerai/ai-router/internal/runner"
)

func buildAdapters(names ...string) map[string]*providers.Adapter {
	m := make(map[string]*providers.Adapter)
	for _, n := range names {
		m[n] = providers.NewAdapter(n, config.AgentConfig{
			Command:        "echo", // always available
			Enabled:        true,
			PromptTemplate: "{prompt}",
		})
	}
	return m
}

func TestNextFallback_SkipsTried(t *testing.T) {
	cfg := &config.Config{
		Limits: config.LimitsConfig{
			FallbackOrder: []string{"claude", "codex", "gemini"},
		},
	}
	adapters := buildAdapters("claude", "codex", "gemini")
	next := runner.NextFallback(cfg, adapters, []string{"claude"})
	if next != "codex" {
		t.Errorf("got %q, want %q", next, "codex")
	}
}

func TestNextFallback_AllTried(t *testing.T) {
	cfg := &config.Config{
		Limits: config.LimitsConfig{
			FallbackOrder: []string{"claude", "codex"},
		},
	}
	adapters := buildAdapters("claude", "codex")
	next := runner.NextFallback(cfg, adapters, []string{"claude", "codex"})
	if next != "" {
		t.Errorf("expected empty, got %q", next)
	}
}

func TestNextFallback_SkipsMissingFromAdapters(t *testing.T) {
	cfg := &config.Config{
		Limits: config.LimitsConfig{
			FallbackOrder: []string{"claude", "codex", "gemini"},
		},
	}
	// codex not in adapters
	adapters := buildAdapters("claude", "gemini")
	next := runner.NextFallback(cfg, adapters, []string{"claude"})
	if next != "gemini" {
		t.Errorf("got %q, want %q", next, "gemini")
	}
}
