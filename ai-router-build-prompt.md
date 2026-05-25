# Build Prompt: AI Router CLI (Improved)

Build a production-ready local CLI named `ai-router` that routes coding tasks across multiple AI coding CLIs through one unified interface.

## Product Goal

I already have these CLIs installed locally:

- Codex CLI
- Claude CLI
- GitHub Copilot CLI
- Gemini CLI

`ai-router` should let me:

- start a task with any one provider,
- switch providers when limits/failures happen,
- preserve enough context so another provider can continue from current repo state.

The tool must be local-first, repo-aware, and safe by default.

## Success Criteria

The implementation is complete when all of the following are true:

1. I can run prompts through any configured provider from one CLI.
2. Sessions are persisted locally and can be resumed/switched.
3. Handoff context is automatically generated and useful.
4. Limit/failure detection works and fallback logic is deterministic.
5. Core commands, shell mode, tests, and README are delivered.

## Scope and Constraints

1. `ai-router` is a router/wrapper only.
2. It must not run destructive git commands (`reset --hard`, force-clean, branch delete, etc.).
3. It must not log secrets or environment variable values.
4. Provider command syntax is configurable in `~/.ai-router/config.yaml`.
5. Assume provider CLIs differ; use adapter abstractions rather than hard-coding fragile behavior.

## Core Commands

Implement these commands and behavior:

```bash
ai-router ask "<prompt>"
```

- one-shot using `default_agent`

```bash
ai-router run --agent <name> "<prompt>"
```

- one-shot using explicit agent

```bash
ai-router continue --agent <name> [--session <id>] [--next "<instruction>"]
```

- continue an existing session with generated handoff prompt
- if `--session` omitted, use most recent session for current repo

```bash
ai-router switch --to <name> [--session <id>]
```

- switch active agent for session metadata

```bash
ai-router status
ai-router history
ai-router agents
ai-router init
ai-router doctor
ai-router shell
```

## Global Flags

Support these flags where relevant:

```bash
--dry-run
--auto
--no-auto-switch
--no-git-context
--max-context-chars 30000
--yes
--json
```

Semantics:

- `--auto`: non-interactive fallback to next available provider
- `--yes`: auto-confirm prompts in interactive flows
- `--json`: machine-readable output for key commands (`status`, `doctor`, `agents`, run summaries)

## Provider Abstraction

Support providers:

- `codex`
- `claude`
- `copilot`
- `gemini`

Implement a provider adapter interface with fields/behavior for:

- id + display name
- executable + default args
- enabled flag
- interaction modes supported (`one_shot`, `interactive`, both)
- prompt injection strategy (arg template/stdin/other)
- run timeout
- stdout/stderr capture
- error and limit pattern matchers
- post-run normalization to a shared `RunResult`

Design this so adding a provider is straightforward and does not affect core router logic.

## Config System

Config path:

```bash
~/.ai-router/config.yaml
```

If missing, create with defaults on first run or `init`.

Use this schema (or strict equivalent):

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
    args: ["copilot"]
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

## Session System

Store sessions in:

```bash
~/.ai-router/sessions/
```

Use JSON. One file per session.

Required fields:

- session id
- repo path
- created/updated timestamps
- original prompt
- active agent
- run history
- prompts sent
- summarized outputs
- detected errors/limits
- git metadata snapshot

Example shape:

```json
{
  "id": "2026-05-25-auth-middleware",
  "repo_path": "/Users/me/project",
  "created_at": "2026-05-25T12:00:00Z",
  "updated_at": "2026-05-25T12:10:00Z",
  "original_prompt": "Add auth middleware",
  "active_agent": "claude",
  "runs": [
    {
      "agent": "claude",
      "prompt": "Add auth middleware",
      "status": "limit_hit",
      "exit_code": 1,
      "stdout_summary": "Partial implementation completed.",
      "stderr_summary": "Usage limit reached.",
      "detected_failure": "usage_limit",
      "created_at": "2026-05-25T12:05:00Z"
    }
  ]
}
```

## Handoff Prompt Generation

When switching/continuing with another provider, generate a structured handoff prompt including:

- original goal
- repo path
- current branch
- changed files
- recent diff (truncated)
- previous provider
- concise summary of last run
- known errors/limits
- explicit next action requested

Use clear truncation markers, for example:

```markdown
[git diff truncated: 25000 shown of 80000 chars]
```

Base template:

```markdown
You are continuing a coding task previously attempted by another AI coding agent.

Original goal:
...

Repository:
...

Current branch:
...

Previous agent:
...

What happened so far:
...

Changed files:
...

Current git diff:
...

Your task now:
Continue from current repository state, avoid duplicating prior work, complete remaining implementation, run relevant tests, and summarize changes.
```

## Limit and Failure Detection

Detect and classify at least:

- `rate_limit`
- `usage_limit`
- `quota_exceeded`
- `too_many_requests`
- `auth_expired`
- `command_not_found`
- `timeout`
- `nonzero_exit`
- `unknown_failure`

Decision rules:

1. If detected class is in limit/failure classes and auto-switch is enabled, compute next provider from fallback order excluding already-tried providers in this run chain.
2. Interactive mode asks for confirmation unless `--yes`.
3. `--auto` skips confirmation and switches immediately.
4. Stop when fallback providers are exhausted and report final failure summary.

## Git Repo Awareness

If current directory is a git repo, collect:

- repo root
- current branch
- git status (porcelain summary)
- changed files
- recent diff (with truncation)
- latest commit hash

If not a git repo, continue gracefully without git context.

## Logging

Store logs in:

```bash
~/.ai-router/logs/
```

Log at minimum:

- command
- selected provider
- start/end timestamps
- exit code
- detected failure class
- session id

Redact obvious sensitive content and avoid logging raw secrets.

## Shell Mode

Implement:

```bash
ai-router shell
```

Supported shell commands:

```text
/agent <name>
/ask <prompt>
/continue [agent]
/status
/history
/help
/exit
```

Shell mode should reuse the same session and fallback logic as top-level commands.

## Suggested Stack

Choose based on repo language if one already exists.

If greenfield, use one of:

- Go (preferred for a standalone binary), or
- Node.js + TypeScript (Commander.js).

Implementation must be modular, typed, and testable.

## Suggested TypeScript Structure

```text
src/
  cli.ts
  config.ts
  types.ts
  agents/
    AgentProvider.ts
    claude.ts
    codex.ts
    copilot.ts
    gemini.ts
  sessions/
    sessionStore.ts
    handoffPrompt.ts
  git/
    gitContext.ts
  runner/
    runAgent.ts
    limitDetection.ts
    fallback.ts
  shell/
    shellMode.ts
  utils/
    logger.ts
    paths.ts
    truncate.ts
```

Equivalent clean Go layout is acceptable.

## Test Requirements

Add unit tests for:

- config load + default config creation
- executable detection (`doctor`)
- provider command construction
- limit/failure classification
- fallback selection behavior
- handoff prompt generation
- session persistence
- git context truncation behavior

Add at least one integration-style test covering:

- run -> limit detected -> fallback provider selected -> session updated

## UX Expectations

CLI output should be concise, readable, and consistent.

Sample run header:

```text
AI Router
Agent: Claude
Repo: my-service
Session: auth-middleware-20260525

Running...
```

Sample fallback message:

```text
Claude hit a usage limit.
Switching to Codex with generated handoff context...
```

Sample completion summary:

```text
Done.

Agent used: Codex
Files changed:
- src/auth/middleware.ts
- src/server.ts

Suggested next steps:
- Run npm test
- Review auth edge cases
```

## Deliverables

1. Working `ai-router` CLI with listed commands
2. Config creation/loading
3. Provider adapter layer
4. Session persistence
5. Handoff prompt generation
6. Limit/failure detection + fallback
7. Git context collection + truncation
8. Shell mode
9. Tests
10. README with install, configuration, command reference, and customization examples

## Non-Goals

1. Managing provider account credentials.
2. Executing destructive repository operations.
3. Guaranteeing exact provider CLI flags out of the box for every machine.

## Implementation Order (Required)

Implement in phases:

1. CLI skeleton, config system, provider abstraction, `doctor`.
2. Session storage, handoff prompts, git context, fallback logic.
3. Shell mode, tests, README, polish.

For each phase, ensure commands run end-to-end before moving on.
