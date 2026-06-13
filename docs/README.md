# NeoAssist Documentation (v0.596.46)

Everything you need to use, configure, and extend NeoAssist.

## User Guides

- [Installation](installation.md): build and run NeoAssist on Windows, Linux, and macOS.
- [Configuration](configuration.md): `config.toml`, neostore paths, profiles, logging, shells, themes, plugins, voice, and AI settings.
- [Command Reference](commands.md): examples for each main CLI command group.
- [Agent Workflows](agent-workflows.md): terminal agent sessions, planning, execution, repair, replay, TUI usage, and workspace code workflows.
- [AI Providers](ai-providers.md): Gemini, OpenAI, and Ollama setup with environment variables and profile configuration.
- [Plugins and Voice](plugins-and-voice.md): plugin manifests, install/run lifecycle, and local voice transcription setup.
- [Troubleshooting](troubleshooting.md): common setup, database, shell, AI, and runtime issues.

## Contributor Guides

- [Architecture](architecture.md): package layout, layers, data model, and extension points.
- [Development](development.md): build, test, formatting, migrations, versioning, and release workflow.

## Fast Path — Try It Now

**One-liner install (no Go required):**

```powershell
# Windows
irm https://raw.githubusercontent.com/rkriad585/neoassist/main/installer.ps1 | iex
```

```bash
# Linux / macOS
curl -fsSL https://raw.githubusercontent.com/rkriad585/neoassist/main/installer.sh | sh
```

**Or build from source:**

```powershell
# 1. Build
go build -o bin\neoassist.exe ./cmd/neoassist

# 2. Quick health check
.\bin\neoassist.exe platform
.\bin\neoassist.exe doctor

# 3. Get help with a command error
.\bin\neoassist.exe help "git merge conflict"

# 4. Launch the interactive console
.\bin\neoassist.exe tui

# 5. Save an alias and run it
.\bin\neoassist.exe alias add gs "git status -sb"
.\bin\neoassist.exe alias run gs
```

Use `neoassist [command] --help` for exact flags supported by your binary.
