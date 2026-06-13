# NeoAssist ![Version](.version)

**Version:** `v0.596.46` — [Installation](docs/installation.md) · [Documentation](docs/README.md) · [Troubleshooting](docs/troubleshooting.md)

NeoAssist is a cross-platform Go CLI assistant for developers. It helps you remember commands, explain terminal failures, manage aliases and snippets, inspect repositories, run agentic terminal workflows, and optionally use AI providers from the terminal.

It works on Windows, Linux, and macOS with PowerShell, CMD, Bash, Zsh, and sh-compatible shells.

```text
╭───────────────────── neoassist ──────────────────────╮
│      Author : RK Riad Khan                           │
│      Version: v0.596.46                              │
│      Commit : a1b2c3d4                               │
│      GitHub : rkriad585/neoassist                    │
╰──────────────────────────────────────────────────────╯
```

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

**Step 1 — Build the binary**

Windows:
```powershell
go build -o bin\neoassist.exe ./cmd/neoassist
```

Linux / macOS:
```bash
go build -o bin/neoassist ./cmd/neoassist
```

**Step 2 — Check your environment**

```powershell
.\bin\neoassist.exe platform   # show OS, shell, architecture
.\bin\neoassist.exe doctor     # run health checks
```

**Step 3 — Try your first command**

```powershell
.\bin\neoassist.exe help "git merge conflict"
.\bin\neoassist.exe alias add gs "git status -sb"
.\bin\neoassist.exe alias run gs
```

**Step 4 — Launch the interactive console**

```powershell
.\bin\neoassist.exe tui
```

> On restricted Windows:  
> ```powershell
> New-Item -ItemType Directory -Force .gocache | Out-Null
> $env:GOCACHE=(Resolve-Path .gocache).Path
> go build -o bin\neoassist.exe ./cmd/neoassist
> ```

## Install from GitHub (No Go Required)

One-liner installs the latest release binary directly:

**Windows (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/rkriad585/neoassist/main/installer.ps1 | iex
```

**Linux / macOS:**
```bash
curl -fsSL https://raw.githubusercontent.com/rkriad585/neoassist/main/installer.sh | sh
```

**Uninstall:**

If you installed via the installer, re-run it with the uninstall flag:
```powershell
# Windows (PowerShell)
Invoke-RestMethod -Uri "https://raw.githubusercontent.com/rkriad585/neoassist/main/installer.ps1" | Invoke-Expression -ArgumentList "--selfuninstall"
```
```bash
# Linux / macOS
curl -fsSL https://raw.githubusercontent.com/rkriad585/neoassist/main/installer.sh | sh -s -- --selfuninstall
```

If you built from source, use the built-in uninstall flag directly:
```powershell
.\bin\neoassist.exe --selfuninstall
```

The uninstaller removes your config directory, deletes the binary, and prints PATH cleanup instructions.

**Update:**
```powershell
.\bin\neoassist.exe self-update
```

The updater fetches the latest version from GitHub, downloads the correct binary for your OS/architecture, and performs a safe atomic replacement (`.old` backup on Windows).

The installer auto-detects your OS and CPU, downloads the right binary from GitHub Releases, and adds it to your PATH. Safe to re-run.

## Common Usage

**Aliases** — save and run frequent commands:
```powershell
.\bin\neoassist.exe alias add deploy "docker compose up -d"
.\bin\neoassist.exe alias run deploy
```

**Snippets** — save reusable command blocks:
```powershell
.\bin\neoassist.exe snippet add install-python --body "python -m venv .venv"
.\bin\neoassist.exe snippet run install-python
```

**Explain errors** — paste error output and get fixes:
```powershell
.\bin\neoassist.exe explain logs.txt
.\bin\neoassist.exe explain "npm ERR! code EACCES"
```

**Search everything** — aliases, snippets, history, help:
```powershell
.\bin\neoassist.exe search docker
.\bin\neoassist.exe suggest "deploy docker stack"
```

**Agent workflows** — plan, run, and repair terminal tasks:
```powershell
.\bin\neoassist.exe agent plan "check docker daemon"
.\bin\neoassist.exe agent run "git status -sb" --command
.\bin\neoassist.exe agent loop "fix failing tests" --ai --approval safe-auto
.\bin\neoassist.exe agent fix
```

**Workspace code tools** — inspect and review repos safely:
```powershell
.\bin\neoassist.exe code map
.\bin\neoassist.exe code diff
.\bin\neoassist.exe code review
.\bin\neoassist.exe code patch check changes.patch
```

**Themes** — change the look and feel:
```powershell
.\bin\neoassist.exe theme list
.\bin\neoassist.exe theme set sunny_beach_day
.\bin\neoassist.exe theme set --interactive   # choose from a picker
.\bin\neoassist.exe theme mode dark
```

**AI providers** — connect Gemini, OpenAI, or Ollama:
```powershell
.\bin\neoassist.exe ai provider add-compatible --interactive
.\bin\neoassist.exe ai provider add-compatible --name openrouter --base-url https://openrouter.ai/api/v1 --model openai/gpt-4o-mini --api-key-env OPENROUTER_API_KEY
```

## Configuration

NeoAssist creates its config folder automatically on first run:

| OS | Config directory |
|---|---|
| Windows | `%USERPROFILE%\.config\neostore\neoassist` |
| Linux / macOS | `$HOME/.config/neostore/neoassist` |

See your active paths:
```powershell
.\bin\neoassist.exe config show
.\bin\neoassist.exe config path
```

Override the config directory (useful for testing):
```powershell
$env:NEOASSIST_HOME="C:\Tools\neoassist-home"
```

**AI keys** — set at least one environment variable:
```powershell
$env:NEORWC_GEMINI_KEY="your-gemini-key"   # default provider
$env:OPENAI_API_KEY="your-openai-key"       # OpenAI
```

> Ollama runs locally and does not need an API key.

**Generated files** (backups, exports, completions) are saved to:
```text
~/Downloads/neostore/neoassist/
```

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
cmd/neoassist/            CLI entrypoint (version vars, ldflags target)
internal/cli/             Cobra command definitions
internal/bootstrap/       Dependency construction
internal/app/             Domain services
internal/platform/        OS, shell, and command execution behavior
internal/storage/sqlite/  SQLite schema and repositories
internal/ui/              Terminal rendering and themes
providers/                Gemini, OpenAI, and Ollama adapters
docs/                     User and contributor documentation
```

## Build Scripts

Build for all platforms (6 binaries) at once:

```bash
# Linux / macOS
./build.sh
```

```powershell
# Windows
.\build.ps1
```

Binaries are saved to `bin/` with names like `neoassist-linux-amd64`. Run `go build -o bin/neoassist ./cmd/neoassist` for a single binary.

## Release

Tag and push to trigger the [release workflow](.github/workflows/release.yml):

```bash
git tag vx.x.x          # e.g. v1.2.3, v0.1.0-beta
git push --tags
```

The workflow:

1. **Prepares metadata** — fetches version from `.version` (with GitHub raw + local + tag fallbacks), resolves commit SHA and pre-release flag
2. **Builds 6 binaries** in parallel (fail-fast disabled):
   | Platform | Binary |
   |---|---|
   | Windows AMD64 | `neoassist-windows-amd64.exe` |
   | Windows ARM64 | `neoassist-windows-arm64.exe` |
   | Linux AMD64 | `neoassist-linux-amd64` |
   | Linux ARM64 | `neoassist-linux-arm64` |
   | macOS Intel | `neoassist-darwin-amd64` |
   | macOS Silicon | `neoassist-darwin-arm64` |
3. **Generates changelog** — groups commits by `feat:`, `fix:`, `perf:`, `docs:`, and other
4. **Publishes GitHub Release** with all binaries + SHA-256 checksums
5. **Notifies on failure** via job summary (Slack optional)

The version injected via `-ldflags` populates `main.Version`, `main.Commit`, `main.PublisherName`, and `main.PublisherEmail`, which are forwarded to `internal/version` for the banner and CLI output.

## Docker

```bash
# Build the image
make docker

# Or manually:
docker build -t neoassist:latest .

# Run with help
docker run --rm neoassist:latest

# Run with a command
docker run --rm neoassist:latest doctor

# Run with environment variables
docker run --rm \
  -e NEORWC_GEMINI_KEY="your-key" \
  -e NEOASSIST_HOME=/data \
  -v neoassist-data:/data \
  neoassist:latest ai status

# Using docker-compose
docker compose up --build
```

The Docker image uses a multi-stage build with a scratch final image (~15 MB).
Configuration and AI keys are passed via environment variables.

## Development

```powershell
# Quick commands with Makefile
make build
make test
make lint
make format
make clean

# Or manually:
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

## Project Structure

```text
neoassist/
├── .github/workflows/   CI/CD pipeline
├── cmd/neoassist/        Entrypoint (main package)
├── internal/             Application code
│   ├── app/              Domain services
│   ├── bootstrap/        Dependency wiring
│   ├── cli/              Cobra command definitions
│   ├── config/           TOML config system
│   ├── logx/             Logging
│   ├── platform/         OS/shell abstraction
│   ├── storage/          SQLite repositories
│   ├── ui/               Terminal rendering + themes
│   └── version/          Version constants
├── providers/            AI provider adapters
├── docs/                 Documentation
├── build.sh              Linux/macOS build script
├── build.ps1             Windows build script
├── Dockerfile            Multi-stage production image
├── docker-compose.yml    Container orchestration
├── Makefile              Common dev commands
├── CMakeLists.txt        CMake integration
├── .version              Single source of truth for version
└── .gitattributes        Repository attributes
```

## Safety Notes

Agent, alias, snippet, plugin, and patch commands can execute local processes. Review generated commands before running them, use `--dry-run` or `--print-only` when available, and do not install untrusted plugins.
