# Agent Workflows

NeoAssist agent mode turns terminal goals into validated command plans, records execution, and gives you a repeatable session history.

## Planning

Use planning when you want to inspect the proposed commands before execution:

```powershell
neoassist agent plan "check docker daemon"
neoassist agent inspect "git reset --hard"
neoassist agent plan "git status -sb" --command
neoassist agent plan "deploy the web stack" --ai
```

Planning uses local context first: aliases, snippets, command history, shell detection, and deterministic rules. Add `--ai` to ask the configured provider for extra planning context.

`agent inspect` classifies a command before execution. It reports risk, category, policy matches, whether approval is required, and why.

## Running Commands

```powershell
neoassist agent run "git status -sb" --command
neoassist agent run "check docker daemon" --step 1
neoassist agent run "inspect this repo" --all
neoassist agent run "fix failing tests" --ai --dry-run
neoassist agent exec "go test ./..." --timeout 2m
neoassist agent loop "fix failing tests" --ai --approval safe-auto
neoassist agent tool-loop "fix failing tests" --ai
```

Useful flags:

- `--dry-run` shows a plan without executing it.
- `--step <n>` runs one numbered step.
- `--all` runs all runnable steps.
- `--continue-on-error` keeps running later steps after a failure.
- `--cwd <path>` runs planning and execution from a specific directory.
- `--session <id>` attaches work to an existing session.
- `--approval manual|safe-auto|full-auto` controls confirmation behavior.
- `--allow <pattern>` and `--deny <pattern>` override command policy for one invocation.

## Agent Loop

`agent loop` is the Phase 7 agentic workflow. It observes the goal, plans commands, checks risk, asks for approval when required, executes, inspects failures, and can run repair steps.

```powershell
neoassist agent loop "fix failing tests" --ai
neoassist agent loop "go test ./..." --command --auto-repair
neoassist agent loop "deploy local stack" --approval manual
```

Loop controls:

- `--max-iterations <n>` limits repair cycles.
- `--auto-repair=false` stops after the first failure.
- `--dry-run` prints the first plan only.
- `--yes` uses full-auto approval for the invocation while still respecting deny patterns.

## Tool Loop

`agent tool-loop` runs NeoAssist's internal tools before execution. It records a session event for the tool calls and prints the context that influenced the final plan.

```powershell
neoassist agent tools
neoassist agent tool-loop "check docker daemon"
neoassist agent tool-loop "go test ./..." --command --run
```

Internal tools include `suggest.search`, `agent.plan`, `shell.inspect`, `risk.assess`, `agent.execute`, and `agent.repair`. Only `agent.execute` mutates state, and it still goes through approval policy.

## Repairing Failures

When an agent run fails, NeoAssist stores stdout, stderr, exit code, duration, shell, and working directory. Use that record to build a repair plan:

```powershell
neoassist agent fix
neoassist agent fix 12
neoassist agent fix 12 --ai
neoassist agent fix 12 --run --step 1
```

Run repair plans carefully. They are designed to suggest practical next commands, not silently mutate your workspace without your command.

## Sessions

Sessions persist goals, plans, runs, repair attempts, forks, and exports:

```powershell
neoassist session list
neoassist session search docker
neoassist session show 1
neoassist session resume 1
neoassist session fork 1 --title "Retry clean deploy"
neoassist session export 1 --output session-1.json
```

Use sessions when work spans multiple terminal commands or when you need to explain what happened later.

## Interactive Console

```powershell
neoassist tui
neoassist tui --session 1
```

Common console commands:

```text
list
open <id>
search <query>
mode <manual|safe-auto|full-auto>
tools [goal]
agent <goal>
exec <command>
diff [path]
review [path]
patch-check <path>
patch-apply <path>
fix <run-id>
rerun <run-id>
fork <id>
export <id> <path>
quit
```

The console reuses the same app services as the normal CLI, so command output and events still persist in SQLite.

## Workspace Code Mode

Code mode provides repository-aware inspection and safer patch flows:

```powershell
neoassist code map
neoassist code search "TODO"
neoassist code show internal/app/agent/service.go --start-line 1 --lines 40
neoassist code plan "add tests for shell quoting"
neoassist code diff
neoassist code review
neoassist code patch check changes.patch
neoassist code patch apply changes.patch
```

Use `code review` before committing. Use `code patch check` before `code patch apply` when reviewing generated patches.

## Safety Model

NeoAssist does not need a background daemon for agent workflows. It executes commands through the configured shell and records what happened. Prefer these safety checks:

- Use `--dry-run` before risky plans.
- Use `agent inspect <command>` before running unfamiliar commands.
- Use `--print-only` for alias and snippet resolution.
- Read `code diff` before applying patches.
- Keep plugins from trusted sources only.
- Use short command timeouts for network or deployment operations.
