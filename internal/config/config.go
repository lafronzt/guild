package config

import (
	"fmt"
	"os"

	"github.com/lafronzt/guild/internal/utils"
	"github.com/spf13/viper"
)

// AgentConfig holds per-agent configuration.
type AgentConfig struct {
	Command        string   `mapstructure:"command"`
	Args           []string `mapstructure:"args"`
	Enabled        bool     `mapstructure:"enabled"`
	Mode           string   `mapstructure:"mode"`
	PromptTemplate string   `mapstructure:"prompt_template"`
	TimeoutSeconds int      `mapstructure:"timeout_seconds"`
}

// LimitsConfig controls auto-switch/fallback behavior.
type LimitsConfig struct {
	AutoSwitch               bool     `mapstructure:"auto_switch"`
	FallbackOrder            []string `mapstructure:"fallback_order"`
	ClassifyNonzeroAsFailure bool     `mapstructure:"classify_nonzero_exit_as_failure"`
}

// ContextConfig controls how much context is included in handoffs.
type ContextConfig struct {
	MaxHistoryMessages int  `mapstructure:"max_history_messages"`
	IncludeGitDiff     bool `mapstructure:"include_git_diff"`
	IncludeRecentFiles bool `mapstructure:"include_recent_files"`
	MaxContextChars    int  `mapstructure:"max_context_chars"`
}

// LoggingConfig controls logging behavior.
type LoggingConfig struct {
	Level          string   `mapstructure:"level"`
	RedactPatterns []string `mapstructure:"redact_patterns"`
}

// Config is the top-level config structure.
type Config struct {
	DefaultAgent string                 `mapstructure:"default_agent"`
	Agents       map[string]AgentConfig `mapstructure:"agents"`
	Limits       LimitsConfig           `mapstructure:"limits"`
	Context      ContextConfig          `mapstructure:"context"`
	Logging      LoggingConfig          `mapstructure:"logging"`
}

var defaultYAML = `default_agent: claude

agents:
  claude:
    command: claude
    args: ["--print"]
    enabled: true
    mode: one_shot
    prompt_template: "{prompt}"
    timeout_seconds: 180

  codex:
    command: codex
    args: ["exec"]
    enabled: true
    mode: one_shot
    prompt_template: "{prompt}"
    timeout_seconds: 180

  copilot:
    command: gh
    args: ["copilot", "--", "--prompt"]
    enabled: true
    mode: one_shot
    prompt_template: "{prompt}"
    timeout_seconds: 180

  gemini:
    command: gemini
    args: ["--skip-trust"]
    enabled: true
    mode: one_shot
    prompt_template: "--prompt={prompt}"
    timeout_seconds: 180

limits:
  auto_switch: true
  fallback_order: [claude, codex, gemini, copilot]
  classify_nonzero_exit_as_failure: true

context:
  max_history_messages: 20
  include_git_diff: true
  include_recent_files: true
  max_context_chars: 30000

logging:
  level: info
  redact_patterns:
    - "(?i)api[_-]?key"
    - "(?i)authorization:"
`

// Load reads config from disk (or creates defaults) and returns a Config.
func Load() (*Config, error) {
	if err := utils.EnsureDirs(); err != nil {
		return nil, fmt.Errorf("ensure dirs: %w", err)
	}

	cfgPath := utils.ConfigPath()
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		if err := os.WriteFile(cfgPath, []byte(defaultYAML), 0o644); err != nil {
			return nil, fmt.Errorf("write default config: %w", err)
		}
	}

	v := viper.New()
	v.SetConfigFile(cfgPath)
	v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return &cfg, nil
}

// WriteDefault writes the default config file and returns its path.
func WriteDefault() (string, error) {
	if err := utils.EnsureDirs(); err != nil {
		return "", err
	}
	cfgPath := utils.ConfigPath()
	if err := os.WriteFile(cfgPath, []byte(defaultYAML), 0o644); err != nil {
		return "", err
	}
	return cfgPath, nil
}
