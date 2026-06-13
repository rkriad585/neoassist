# Command Reference

Run `neoassist [command] --help` for the exact flags supported by your binary.

## Help, Explain, And Logs

Get help with command errors, diagnose log files, and analyze terminal output.

```powershell
# Get built-in guidance for a common error
neoassist help "git merge conflict"

# Diagnose error output from a log file or pasted text
neoassist explain logs.txt
neoassist explain "npm ERR! code EACCES"

# Analyze a log file for patterns and issues
neoassist logs analyze app.log
neoassist logs analyze app.log --ai     # include AI-powered analysis
```

## Aliases

Save your most-used commands as short aliases.

```powershell
# Create an alias
neoassist alias add deploy "docker compose up -d" --description "Start local stack"

# Use it
neoassist alias run deploy

# See what it would run without executing
neoassist alias run deploy --print-only

# List, search, and manage
neoassist alias list
neoassist alias show deploy
neoassist alias search docker
neoassist alias remove deploy
```

**Template placeholders:** Use `{1}`, `{2}`, `{args}`, `{all}`, or `{1:raw}` (raw = no shell quoting) in alias commands.

## Snippets

Store multi-line or tagged command blocks for reuse.

```powershell
# Create a snippet
neoassist snippet add install-python --body "python -m venv .venv"

# Tag it for easier searching
neoassist snippet add docker-cleanup "docker system prune -f" --tags docker,cleanup

# Use it
neoassist snippet run install-python

# List, search, and manage
neoassist snippet list
neoassist snippet show install-python
neoassist snippet search docker
neoassist snippet remove install-python
```

## History, Search, And Suggestions

Record commands, search across everything, and get smart suggestions.

```powershell
# Manually record a command in history
neoassist history add "go test ./..." --note "full suite"

# Browse recent history
neoassist history list --limit 20

# Search history for Docker-related commands
neoassist history search docker

# Unified search across aliases, snippets, history, and help
neoassist search docker

# Get ranked suggestions
neoassist suggest "deploy docker stack"
```

## Agent And Sessions

Plan, execute, and repair terminal tasks with persistent session history.

```powershell
# Plan without executing
neoassist agent plan "check docker daemon"
neoassist agent plan "fix failing tests" --ai

# Inspect a command's risk before running it
neoassist agent inspect "git reset --hard"

# Run a command or task
neoassist agent run "git status -sb" --command
neoassist agent run "fix merge conflicts" --ai --dry-run
neoassist agent exec "go test ./..." --timeout 2m

# Loop: auto-repair on failure
neoassist agent loop "fix failing tests" --ai --approval safe-auto

# Fix a failed run
neoassist agent fix
neoassist agent fix 12 --ai

# Browse run history and session details
neoassist agent history --limit 10
neoassist agent show 3
neoassist agent rerun 3

# Manage sessions
neoassist session list
neoassist session show 1
neoassist session fork 1 --title "Retry deploy"
neoassist session export 1 --output session-1.json

# Interactive console
neoassist tui
```

**Approval modes** control when commands execute automatically:

| Mode | Behavior |
|---|---|
| `manual` | Ask before every command |
| `safe-auto` | Auto-run low-risk commands, ask for medium/high risk |
| `full-auto` | Run commands unless they match a deny pattern |

```powershell
neoassist agent run "gofmt -w ." --command --approval manual
neoassist agent run "go test ./..." --command --approval safe-auto
```

## Workspace Code Tools

Inspect repositories, review diffs, and apply patches safely.

```powershell
# Map the repository structure
neoassist code map

# Search code for keywords
neoassist code search startup

# Read specific file sections
neoassist code show internal/app/code/service.go --start-line 1 --lines 30

# View and review Git changes
neoassist code diff
neoassist code diff --cached
neoassist code review

# Work with patches
neoassist code patch check changes.patch
neoassist code patch apply changes.patch
```

## AI

Ask questions, explain output, and get suggestions from your AI provider.

```powershell
# Check provider status
neoassist ai status
neoassist ai providers

# Ask a question
neoassist ai ask "why is Docker refusing connections?"

# Explain output with AI
neoassist ai explain app.log

# Get suggestions
neoassist ai suggest "deploy a Go service"

# Add an OpenAI-compatible provider (e.g. OpenRouter)
neoassist ai provider add-compatible --interactive
neoassist ai provider add-compatible --name openrouter --base-url https://openrouter.ai/api/v1 --model openai/gpt-4o-mini --api-key-env OPENROUTER_API_KEY
```

## Shell, Profiles, Themes, And Diagnostics

Manage your shell integration, switch profiles, and change the look.

```powershell
# Shell integration
neoassist shell status --shell powershell
neoassist shell install --shell powershell

# Profiles (switch between configs)
neoassist profile list
neoassist profile add local --provider ollama --model gemma3
neoassist profile use local

# Themes
neoassist theme list
neoassist theme preview
neoassist theme set vivid_nightfall
neoassist theme set --interactive   # or -i: choose from a picker
neoassist theme mode dark
neoassist config theme vivid_nightfall --mode dark   # set both at once

# Config and diagnostics
neoassist config show
neoassist config path
neoassist platform
neoassist doctor

# Self-update
neoassist self-update
```

## Backup, Plugins, Voice, And Completion

Export and import your data, extend with plugins, transcribe voice, and generate shell completions.

```powershell
# Backup and restore
neoassist backup export neoassist-backup.json
neoassist backup inspect neoassist-backup.json
neoassist backup import neoassist-backup.json

# Plugins
neoassist plugin list
neoassist plugin validate .\my-plugin
neoassist plugin install .\my-plugin
neoassist plugin run my-plugin -- arg1 arg2

# Voice transcription
neoassist voice status
neoassist voice transcribe note.wav

# Shell completions
neoassist completion powershell --output neoassist-completion.ps1
```

## Self-Update

Update neoassist to the latest release directly from the CLI.

```powershell
# Check for updates and apply
neoassist self-update

# Use a proxy for the download
neoassist self-update --proxy http://proxy.example.com:8080
```

The command fetches the latest version from GitHub, downloads the matching binary for your OS and architecture, and performs a safe atomic replacement. On Windows, the old binary is renamed to `.old` as a rollback safety net.

> Simple filenames (no directory separator) are saved to `~/Downloads/neostore/neoassist/`. Use an absolute path to save elsewhere.
