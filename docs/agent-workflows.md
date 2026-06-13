# Agent Workflows

Turn terminal goals into step-by-step plans, execute them safely, and review what happened — all without leaving your terminal.

## Planning

See what NeoAssist would do before it does anything:

```powershell
# Plan a task
neoassist agent plan "check docker daemon"
neoassist agent plan "fix failing tests" --ai

# Inspect a single command's risk level
neoassist agent inspect "git reset --hard"

# Plan with a single command
neoassist agent plan "git status -sb" --command
```

Planning uses aliases, snippets, history, and your shell's capabilities. Add `--ai` to include AI-powered suggestions.

## Running Commands

```powershell
# Run a single command
neoassist agent run "git status -sb" --command

# Run a specific step from a plan
neoassist agent run "check docker daemon" --step 1

# Run all steps at once
neoassist agent run "inspect this repo" --all

# Preview without executing
neoassist agent run "fix failing tests" --ai --dry-run

# Exec with timeout
neoassist agent exec "go test ./..." --timeout 2m

# Auto-repair loop
neoassist agent loop "fix failing tests" --ai --approval safe-auto

# Tool loop (uses internal tools before planning)
neoassist agent tool-loop "fix failing tests" --ai
```

**Useful flags:**

| Flag | What it does |
|---|---|
| `--dry-run` | Show the plan without executing |
| `--step <n>` | Run one specific step |
| `--all` | Run all steps |
| `--continue-on-error` | Keep going after a failure |
| `--cwd <path>` | Work from a specific directory |
| `--session <id>` | Attach to an existing session |
| `--approval` | Set `manual`, `safe-auto`, or `full-auto` |

## Repairing Failures

When a command fails, NeoAssist remembers the output. Use it to build a fix:

```powershell
# Fix the latest failure
neoassist agent fix

# Fix a specific run (run ID from agent history)
neoassist agent fix 12
neoassist agent fix 12 --ai
```

## Sessions

Sessions keep your work organized across multiple terminal sessions:

```powershell
neoassist session list                        # see all sessions
neoassist session search docker               # find sessions about Docker
neoassist session show 1                      # see details
neoassist session resume 1                    # continue a session
neoassist session fork 1 --title "Retry deploy"  # branch from a session
neoassist session export 1 --output session-1.json
```

## Interactive Console

```powershell
neoassist tui              # launch the terminal UI
neoassist tui --session 1  # attach to a session
```

Once inside the console, type any of these:

```
list           show recent sessions
open <id>      open a session
search <q>     search sessions
agent <goal>   run an agent task
exec <cmd>     run a command directly
diff [path]    view Git diff
review [path]  review code changes
fix <run-id>   repair a failed run
fork <id>      branch a session
quit           exit
```

## Workspace Code Mode

Inspect and modify code safely:

```powershell
neoassist code map                                  # show repo structure
neoassist code search "TODO"                        # find code patterns
neoassist code show internal/app/agent/service.go --start-line 1 --lines 40
neoassist code diff                                 # view changes
neoassist code review                               # review changes
neoassist code patch check changes.patch            # validate a patch
neoassist code patch apply changes.patch             # apply a patch
```

## Safety Model

- Use `--dry-run` before risky plans.
- Use `agent inspect <command>` before unfamiliar commands.
- Use `--print-only` to see what an alias/snippet would run.
- Read `code diff` before applying patches.
- Keep plugins from trusted sources only.
