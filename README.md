# ai-router

A local CLI that routes coding tasks across multiple AI coding CLIs through one unified interface.

## What it does

- Run prompts through any configured AI provider (Claude, Codex, Gemini, Copilot)
- Automatically switch providers when rate/usage limits or failures are detected
- Preserve session context so another provider can continue seamlessly
- Generate structured handoff prompts that include git context, changed files, and run history

## Install

```bash
git clone <repo>
cd ai-router-cli
go build -o ai-router .
mv ai-router /usr/local/bin/   # or any directory in your PATH
```

Run `ai-router init` to create the default config at `~/.ai-router/config.yaml`.

## Quick Start

```bash
# One-shot with the default agent
ai-router ask "Add JWT auth middleware to the Express app"

# One-shot with an explicit agent
ai-router run --agent codex "Refactor the database layer"

# Continue the most recent session for this repo
ai-router continue

# Continue with a different agent and additional instruction
ai-router continue --agent gemini --next "focus on the edge cases"

# Switch the active agent for a session
ai-router switch --to gemini

# Interactive shell
ai-router shell
```

## Commands

| Command | Description |
|---|---|
| `ask "<prompt>"` | One-shot using the default agent |
| `run --agent <name> "<prompt>"` | One-shot using explicit agent |
| `continue [--agent <name>] [--session <id>] [--next "<instruction>"]` | Continue a session with handoff context |
| `switch --to <name> [--session <id>]` | Change active agent for a session |
| `status` | Show current session and agent |
| `history` | List all sessions |
| `agents` | List configured agents and availability |
| `init` | Create/reset default config |
| `doctor` | Check provider executables |
| `shell` | Interactive shell mode |

## Global Flags

| Flag | Description |
|---|---|
| `--dry-run` | Print commands without executing |
| `--auto` | Non-interactive fallback (skip confirmations) |
| `--no-auto-switch` | Disable automatic provider switching |
| `--no-git-context` | Skip git context collection |
| `--max-context-chars <n>` | Override max context characters |
| `--yes` | Auto-confirm interactive prompts |
| `--json` | Machine-readable JSON output (status, doctor, agents) |

## Shell Mode

```bash
ai-router shell
```

Available shell commands:

```
/agent <name>       Switch active agent
/ask <prompt>       Run a one-shot prompt
/continue [agent]   Continue current session with handoff
/status             Show current session status
/history            List recent sessions
/help               Show help
/exit               Exit shell
```

Any plain text input is treated as `/ask <text>`.

## Configuration

Config file: `~/.ai-router/config.yaml`

```yaml
default_agent: claude

agents:
  claude:
    command: claude
    args: []
    enabled: true
    mode: one_shot
    prompt_template: "{prompt}"
    timeout_seconds: 180

  codex:
    command: codex
    args: []
    enabled: true
    mode: one_shot
    prompt_template: "{prompt}"
    timeout_seconds: 180

  copilot:
    command: gh
    args: ["copilot", "suggest", "-t", "shell"]
    enabled: true
    mode: one_shot
    prompt_template: "{prompt}"
    timeout_seconds: 180

  gemini:
    command: gemini
    args: []
    enabled: true
    mode: one_shot
    prompt_template: "{prompt}"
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
```

### Adding a custom provider

Add a new entry under `agents`:

```yaml
agents:
  myprovider:
    command: myprovider-cli
    args: ["--interactive"]
    enabled: true
    mode: one_shot
    prompt_template: "--prompt={prompt}"
    timeout_seconds: 120
```

Then add it to `fallback_order` if you want it used in auto-switch.

## Sessions

Sessions are stored as JSON files in `~/.ai-router/sessions/`. Each records:

- Session ID (date + prompt slug)
- Repo path, branch, commit
- Original prompt and active agent
- Full run history with exit codes, failure classifications, and output summaries

## Failure Detection

The router detects and classifies these failure types automatically:

| Class | Triggers |
|---|---|
| `rate_limit` | "rate limit" in output |
| `usage_limit` | "usage limit", "max tokens" |
| `quota_exceeded` | "quota exceeded" |
| `too_many_requests` | "429", "too many requests" |
| `auth_expired` | "401", "403", "authentication expired" |
| `command_not_found` | "executable file not found" |
| `timeout` | execution timeout |
| `nonzero_exit` | non-zero exit code (when `classify_nonzero_exit_as_failure: true`) |

## Files

```
~/.ai-router/
  config.yaml        # Configuration
  sessions/          # JSON session files
  logs/              # Daily log files
```

## Non-Goals

- Managing provider credentials
- Executing destructive git operations
- Guaranteeing exact provider CLI flags for every machine
