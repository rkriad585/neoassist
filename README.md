# NeoAssist

NeoAssist is a cross-platform Go CLI assistant for developers. It helps you remember commands, explain terminal failures, manage aliases and snippets, inspect repositories, run agentic terminal workflows, and optionally use AI providers from the terminal.

It works on Windows, Linux, and macOS with PowerShell, CMD, Bash, Zsh, and sh-compatible shells.

## Core Features

- Command help, terminal error explanation, and automatic log analysis.
- Alias, snippet, and command history management backed by SQLite.
- Agent workflows for planning, executing, recording, rerunning, and repairing terminal tasks.
- Agentic approval modes and command risk checks for safer automation.
- Interactive terminal console with session browsing, command execution, diff review, and patch workflows.
- Workspace code tools for repo maps, search, excerpts, Git diffs, deterministic reviews, and patch validation.
- AI provider adapters for Gemini, OpenAI, and Ollama.
- Config profiles, themes, shell integration, completions, backups, plugins, and optional voice transcription.

## Quick Start

Build on Windows:

```powershell
go build -o bin\neoassist.exe ./cmd/neoassist
.\bin\neoassist.exe platform
.\bin\neoassist.exe help "git merge conflict"
.\bin\neoassist.exe tui
```

Build on Linux or macOS:

```bash
go build -o bin/neoassist ./cmd/neoassist
./bin/neoassist platform
./bin/neoassist help "git merge conflict"
./bin/neoassist tui
```

Use a workspace-local Go cache on restricted Windows setups:

```powershell
New-Item -ItemType Directory -Force .gocache | Out-Null
$env:GOCACHE=(Resolve-Path .gocache).Path
go test ./...
```

## Common Usage

```powershell
.\bin\neoassist.exe explain logs.txt
.\bin\neoassist.exe logs analyze app.log
.\bin\neoassist.exe alias add deploy "docker compose up -d"
.\bin\neoassist.exe alias run deploy
.\bin\neoassist.exe snippet add install-python --body "python -m venv .venv"
.\bin\neoassist.exe history search docker
.\bin\neoassist.exe suggest "deploy docker stack"
.\bin\neoassist.exe search docker
```

Agentic terminal workflows:

```powershell
.\bin\neoassist.exe agent plan "check docker daemon"
.\bin\neoassist.exe agent inspect "git reset --hard"
.\bin\neoassist.exe agent run "git status -sb" --command
.\bin\neoassist.exe agent run "fix failing tests" --ai --dry-run
.\bin\neoassist.exe agent loop "fix failing tests" --ai --approval safe-auto
.\bin\neoassist.exe agent tool-loop "fix failing tests" --ai
.\bin\neoassist.exe agent fix
.\bin\neoassist.exe session list
.\bin\neoassist.exe tui
```

Workspace code workflows:

```powershell
.\bin\neoassist.exe code map
.\bin\neoassist.exe code search startup
.\bin\neoassist.exe code show internal/app/code/service.go --start-line 1 --lines 30
.\bin\neoassist.exe code diff
.\bin\neoassist.exe code review
.\bin\neoassist.exe code patch check changes.patch
```

## Configuration

NeoAssist creates a local home directory on first run:

- Windows: `%USERPROFILE%\.neoassist`
- Linux/macOS: `$HOME/.neoassist`
- Override: set `NEOASSIST_HOME` to another directory.

Main config file:

```text
<neoassist-home>/config.json
```

Default AI provider is Gemini and the default key environment variable is:

```powershell
$env:NEORWC_GEMINI_KEY="your-key"
```

Other supported provider key examples:

```powershell
$env:OPENAI_API_KEY="your-key"
```

Ollama uses a local HTTP endpoint by default and normally does not need an API key.

## Documentation

- [Documentation index](docs/README.md)
- [Installation guide](docs/installation.md)
- [Configuration guide](docs/configuration.md)
- [Command reference](docs/commands.md)
- [Agent workflows](docs/agent-workflows.md)
- [AI providers](docs/ai-providers.md)
- [Plugins and voice](docs/plugins-and-voice.md)
- [Architecture](docs/architecture.md)
- [Development guide](docs/development.md)
- [Troubleshooting](docs/troubleshooting.md)

## Project Layout

```text
cmd/neoassist/            CLI entrypoint
internal/cli/             Cobra command definitions
internal/bootstrap/       Dependency construction
internal/app/             Domain services
internal/platform/        OS, shell, and command execution behavior
internal/storage/sqlite/  SQLite schema and repositories
internal/ui/              Terminal rendering and themes
providers/                Gemini, OpenAI, and Ollama adapters
docs/                     User and contributor documentation
```

## Development

```powershell
gofmt -w cmd internal providers
go test ./...
go build -o bin\neoassist.exe ./cmd/neoassist
```

Run diagnostics after local changes:

```powershell
.\bin\neoassist.exe doctor
.\bin\neoassist.exe ai status
.\bin\neoassist.exe plugin list
.\bin\neoassist.exe voice status
```

## Safety Notes

Agent, alias, snippet, plugin, and patch commands can execute local processes. Review generated commands before running them, use `--dry-run` or `--print-only` when available, and do not install untrusted plugins.
