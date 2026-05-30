# NeoAssist Documentation

This folder contains the practical documentation for using, configuring, extending, and troubleshooting NeoAssist.

## User Guides

- [Installation](installation.md): build and run NeoAssist on Windows, Linux, and macOS.
- [Configuration](configuration.md): NeoAssist home, `config.json`, profiles, logging, shells, themes, plugins, voice, and AI settings.
- [Command Reference](commands.md): examples for each main CLI command group.
- [Agent Workflows](agent-workflows.md): terminal agent sessions, planning, execution, repair, replay, TUI usage, and workspace code workflows.
- [AI Providers](ai-providers.md): Gemini, OpenAI, and Ollama setup with environment variables and profile configuration.
- [Plugins and Voice](plugins-and-voice.md): plugin manifests, install/run lifecycle, and local voice transcription setup.
- [Troubleshooting](troubleshooting.md): common setup, database, shell, AI, and runtime issues.

## Contributor Guides

- [Architecture](architecture.md): package layout, layers, data model, and extension points.
- [Development](development.md): build, test, formatting, migrations, and change workflow.

## Fast Path

```powershell
go build -o bin\neoassist.exe ./cmd/neoassist
.\bin\neoassist.exe platform
.\bin\neoassist.exe doctor
.\bin\neoassist.exe help "git merge conflict"
.\bin\neoassist.exe tui
```

Use `neoassist [command] --help` for exact flags supported by the local binary.
