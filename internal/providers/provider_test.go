package providers_test

import (
	"strings"
	"testing"

	"github.com/tylerai/ai-router/internal/config"
	"github.com/tylerai/ai-router/internal/providers"
)

func makeAdapter(cmd string, args []string, tmpl string) *providers.Adapter {
	return providers.NewAdapter("test", config.AgentConfig{
		Command:        cmd,
		Args:           args,
		Enabled:        true,
		Mode:           "one_shot",
		PromptTemplate: tmpl,
		TimeoutSeconds: 30,
	})
}

func TestBuildCmd_TemplateExpansion(t *testing.T) {
	a := makeAdapter("echo", []string{}, "{prompt}")
	cmd := a.BuildCmd("hello world")
	// Last arg should be the expanded prompt
	found := false
	for _, arg := range cmd.Args {
		if arg == "hello world" {
			found = true
		}
	}
	if !found {
		t.Errorf("prompt not found in cmd args: %v", cmd.Args)
	}
}

func TestBuildCmd_WithExtraArgs(t *testing.T) {
	a := makeAdapter("gh", []string{"copilot", "suggest"}, "{prompt}")
	cmd := a.BuildCmd("list files")
	joined := strings.Join(cmd.Args, " ")
	if !strings.Contains(joined, "copilot") {
		t.Errorf("expected 'copilot' in args: %v", cmd.Args)
	}
	if !strings.Contains(joined, "list files") {
		t.Errorf("expected prompt in args: %v", cmd.Args)
	}
}

func TestIsAvailable_NotFound(t *testing.T) {
	a := makeAdapter("__definitely_not_a_real_binary__", nil, "{prompt}")
	if a.IsAvailable() {
		t.Error("expected IsAvailable() = false for unknown binary")
	}
}

func TestIsAvailable_Found(t *testing.T) {
	a := makeAdapter("echo", nil, "{prompt}")
	if !a.IsAvailable() {
		t.Error("expected IsAvailable() = true for 'echo'")
	}
}

func TestBuildAdapters_OnlyEnabled(t *testing.T) {
	cfg := &config.Config{
		Agents: map[string]config.AgentConfig{
			"enabled":  {Command: "echo", Enabled: true, PromptTemplate: "{prompt}"},
			"disabled": {Command: "echo", Enabled: false, PromptTemplate: "{prompt}"},
		},
	}
	m := providers.BuildAdapters(cfg)
	if _, ok := m["enabled"]; !ok {
		t.Error("expected 'enabled' in adapters")
	}
	if _, ok := m["disabled"]; ok {
		t.Error("did not expect 'disabled' in adapters")
	}
}
