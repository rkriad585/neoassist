# NeoAssist

NeoAssist is a professional cross-platform CLI assistant for developers. It helps with command recall, terminal error explanation, alias management, snippet storage, and lightweight automation from a single Go binary.

## Status

Phase 1, Phase 2, and the requested Phase 3 foundations are implemented in this repository with:

- `help` command guidance for common terminal and DevOps workflows
- `agent` planning, execution, repair, and run-history workflows for terminal tasks
- persistent agent sessions with append-only event timelines and JSON export
- interactive `tui` session console for browsing, replaying, repairing, and exporting agent workflows
- `explain` log and error analysis with rule-based diagnosis
- `logs analyze` automatic log analyzer with repeated-signal grouping
- alias management with real command execution and argument-aware templates
- snippet management with SQLite persistence
- snippet execution through the configured shell with history recording and argument-aware templates
- command history search and storage
- backup export, inspection, and import for local NeoAssist data
- shell completion generation for Bash, Zsh, and PowerShell
- command suggestions across aliases, snippets, and recent successful history
- unified cross-source search across aliases, snippets, history, and help topics
- workspace code tools for repo mapping, file search, file excerpts, diff review, deterministic code review, patch application, and draft code plans
- local `doctor` diagnostics for shell, config, database, AI, plugins, and voice setup
- shell integration script generation, installation, and shell-history import
- config profile management with profile-specific shell and AI settings
- theme-aware terminal rendering with built-in preview and switching commands
- optional AI augmentation via Gemini, OpenAI, and Ollama providers
- plugin discovery, validation, installation, and execution
- optional voice-to-command transcription through a configurable local speech engine
- OS, shell, and environment detection
- colorful terminal output using Lip Gloss

## Tech stack

- Go
- Cobra
- SQLite via `modernc.org/sqlite`
- JSON configuration stored in the NeoAssist home directory
- HTTP-based provider clients in `providers/` for Gemini, OpenAI, and Ollama

## Project structure

```text
NeoAssist/
├── providers/                # Gemini, OpenAI, and Ollama clients
├── cmd/neoassist/            # Application entrypoint
├── docs/                     # Architecture and roadmap docs
├── internal/app/             # Core business services
│   ├── ai/
│   ├── agent/
│   ├── alias/
│   ├── backup/
│   ├── doctor/
│   ├── explain/
│   ├── help/
│   ├── history/
│   ├── logs/
│   ├── plugin/
│   ├── profile/
│   ├── search/
│   ├── session/
│   ├── shell/
│   ├── snippet/
│   └── voice/
├── internal/bootstrap/       # Dependency wiring
├── internal/cli/             # Cobra commands
├── internal/config/          # JSON config loading and defaults
├── internal/logx/            # Lightweight runtime logging
├── internal/platform/        # OS and shell detection, command execution
├── internal/storage/sqlite/  # SQLite schema and repositories
└── internal/ui/              # Terminal rendering helpers
```

## Quick start

### 1. Build

```powershell
go build -o bin/neoassist.exe ./cmd/neoassist
```

On Linux or macOS:

```bash
go build -o bin/neoassist ./cmd/neoassist
```

### 2. Run

```powershell
.\bin\neoassist.exe platform
.\bin\neoassist.exe help "git merge conflict"
.\bin\neoassist.exe agent plan "check docker daemon"
.\bin\neoassist.exe agent exec "git status -sb"
.\bin\neoassist.exe session list
.\bin\neoassist.exe tui
.\bin\neoassist.exe alias add deploy "docker compose up -d"
.\bin\neoassist.exe alias run deploy
.\bin\neoassist.exe snippet add install-python --body "python -m venv .venv"
.\bin\neoassist.exe history add "go test ./..." --note "full suite"
.\bin\neoassist.exe history search go
.\bin\neoassist.exe backup export backup.json
.\bin\neoassist.exe completion powershell --output neoassist.ps1
.\bin\neoassist.exe logs analyze app.log
.\bin\neoassist.exe suggest "deploy docker stack"
.\bin\neoassist.exe search docker
.\bin\neoassist.exe doctor
.\bin\neoassist.exe theme preview
.\bin\neoassist.exe profile list
.\bin\neoassist.exe ai status
.\bin\neoassist.exe plugin dir
.\bin\neoassist.exe voice status
```

### 3. Test

```powershell
$env:GOCACHE=(Resolve-Path .gocache).Path
go test ./...
```

## Commands

### Help and analysis

```bash
neoassist help "docker daemon"
neoassist explain logs.txt
neoassist explain "npm ERR! code EACCES"
neoassist logs analyze app.log
neoassist logs analyze app.log --ai
```

### Agent terminal workflow

```bash
neoassist agent plan "check docker daemon"
neoassist agent start "fix failing tests"
neoassist agent run "inspect the current git repo"
neoassist agent run "deploy the local stack" --ai
neoassist agent run "git status -sb" --command --session 1
neoassist agent run "fix merge conflicts" --all
neoassist agent exec "git status -sb"
neoassist agent exec "Get-Content .\\missing-file.txt"
neoassist agent fix
neoassist agent rerun 3
neoassist agent history --limit 10
neoassist agent show 3
```

Agent behavior:

- `agent plan` builds a validated command plan from local aliases, snippets, history, shell discovery, and optional AI suggestions.
- `agent start` creates a persistent session and stores the initial prompt and plan without executing anything.
- `agent run` executes a selected plan step or all runnable steps with live terminal output and stores the captured stdout, stderr, exit code, duration, shell, and working directory.
- `agent exec` runs a direct command through the same captured execution pipeline.
- `agent fix` diagnoses the most recent or selected failed agent run and proposes concrete next commands.
- `agent rerun` replays a recorded command into the original session, another session, or a new session.

### Sessions

```bash
neoassist session list
neoassist session search docker
neoassist session show 1
neoassist session resume 1
neoassist session fork 1 --title "Retry clean deploy"
neoassist session export 1 --output session-1.json
```

Sessions persist agent prompts, plans, command runs, repair plans, and resume events as an append-only timeline. They are the foundation for future interactive/TUI workflows.

### Interactive TUI console

```bash
neoassist tui
neoassist tui --session 1
```

Inside the console, use commands such as `list`, `open <id>`, `search <query>`, `exec <command>`, `diff [path]`, `review [path]`, `patch-check <path>`, `patch-apply <path>`, `fix <run-id>`, `rerun <run-id>`, `fork <id>`, `export <id> <path>`, and `quit`.

### Workspace code tools

```bash
neoassist code map
neoassist code search startup
neoassist code show internal/app/code/service.go --start-line 1 --lines 20
neoassist code plan "fix workspace code navigation" --ai
neoassist code diff
neoassist code review
neoassist code patch check changes.patch
neoassist code patch apply changes.patch
```

Use `code map` to inspect the repository shape, `code search` to find text matches, `code show` to open file excerpts with line numbers, `code diff` to review Git changes, `code review` to flag common risks before committing, `code patch check|apply` to validate and apply unified diffs safely, and `code plan` to generate a workspace-aware change plan.

### Alias manager

```bash
neoassist alias add deploy "docker compose up -d" --description "Start local stack"
neoassist alias show deploy
neoassist alias list
neoassist alias search docker
neoassist alias run deploy --print-only -- api
neoassist alias run deploy -- --build api
neoassist alias run deploy --timeout 30s -- --build api
neoassist alias remove deploy
```

Alias and snippet command templates support:

- `{1}`, `{2}`, ... for quoted positional arguments
- `{1:raw}`, `{2:raw}` for raw positional arguments
- `{args}` or `{all}` for all quoted arguments
- `{args:raw}` or `{all:raw}` for all raw arguments

If no placeholders are present, extra arguments are appended automatically using shell-safe quoting.

### Snippet manager

```bash
neoassist snippet add install-python --body "python -m venv .venv"
neoassist snippet list
neoassist snippet show install-python
neoassist snippet search python
neoassist snippet run install-python --print-only -- .venv
neoassist snippet run install-python --timeout 45s -- .venv
```

If `--body` is omitted, NeoAssist reads the snippet body from standard input.

### History

```bash
neoassist history add "kubectl logs api-7d8c9f" --note "prod debugging"
neoassist history list --limit 50
neoassist history search kubectl --limit 10
```

Alias execution automatically records the executed command in history.

Repeated `shell import` runs dedupe previously imported commands by shell and import note, so importing the same saved history file twice will not keep re-adding the same entries.

### Backup and completion

```bash
neoassist backup export backup.json
neoassist backup inspect backup.json
neoassist backup import backup.json --include-config --include-history
neoassist completion bash --output ./neoassist.bash
neoassist completion powershell > neoassist.ps1
```

When `backup import --include-config` is used, NeoAssist remaps home-relative database, plugin, and log paths into the current `NEOASSIST_HOME` instead of pointing back at the original machine or workspace.

### Suggestions

```bash
neoassist suggest "deploy docker"
neoassist suggest "python virtualenv" --ai
```

### Search and diagnostics

```bash
neoassist search docker
neoassist search deploy --kind alias
neoassist doctor
neoassist doctor --strict
```

### Shell integration

```bash
neoassist shell status
neoassist shell print --shell bash
neoassist shell install --shell powershell
neoassist shell import --shell bash
neoassist shell import --shell powershell --path ./ConsoleHost_history.txt
```

Persistent install is supported for Bash, Zsh, and PowerShell. CMD integration is generated as a helper batch file because CMD does not have a standard persistent profile mechanism.

### Profiles

```bash
neoassist profile list
neoassist profile add work --shell bash --provider openai --model gpt-5.2
neoassist profile use work
neoassist profile show
```

### Themes

```bash
neoassist theme list
neoassist theme preview matrix
neoassist theme set iceberg
```

### AI providers

```bash
neoassist ai status
neoassist ai providers
neoassist ai ask "Why is Docker refusing connections?"
neoassist ai explain logs.txt
neoassist ai suggest "deploy docker stack"
```

### Plugins

```bash
neoassist plugin dir
neoassist plugin validate ./my-plugin
neoassist plugin install ./my-plugin
neoassist plugin list
neoassist plugin remove docker-doctor
neoassist plugin run docker-doctor --timeout 20s -- --verbose
```

Each plugin lives in its own directory under the NeoAssist plugins directory and must include a `plugin.json` manifest.

### Voice input

```bash
neoassist voice status
neoassist voice transcribe ./note.wav
neoassist voice ask ./incident-briefing.wav
```

Voice support is local-command based: NeoAssist runs the configured speech-to-text command and uses its standard output as the transcript.

## Configuration

NeoAssist creates a JSON config file automatically on first run.

- Default home: `%USERPROFILE%\.neoassist` on Windows, `~/.neoassist` on Linux and macOS
- Override home: set `NEOASSIST_HOME`
- Optional runtime logging overrides: `NEOASSIST_LOG_LEVEL`, `NEOASSIST_LOG_FILE`
- Default config path: `~/.neoassist/config.json`
- Default database path: `~/.neoassist/neoassist.db`

Example config:

```json
{
  "default_shell": "powershell",
  "theme": "neo-sunrise",
  "database_path": "C:\\Users\\you\\.neoassist\\neoassist.db",
  "active_profile": "default",
  "suggestion_limit": 8,
  "plugins": {
    "directory": "C:\\Users\\you\\.neoassist\\plugins"
  },
  "voice": {
    "transcriber_command": "whisper-cli",
    "transcriber_args": [
      "-f",
      "{input}",
      "--language",
      "{language}"
    ],
    "language": "en",
    "prompt": "Transcribe this developer voice note into a concise terminal-focused request.",
    "timeout_seconds": 120
  },
  "log": {
    "level": "off",
    "file_path": "C:\\Users\\you\\.neoassist\\neoassist.log"
  },
  "ai": {
    "provider": "gemini",
    "model": "gemini-2.5-flash",
    "base_url": "https://generativelanguage.googleapis.com/v1beta",
    "api_key_env": "NEORWC_GEMINI_KEY",
    "temperature": 0.2,
    "max_output_tokens": 900,
    "timeout_seconds": 45
  },
  "profiles": {
    "default": {
      "default_shell": "powershell",
      "theme": "neo-sunrise",
      "ai": {
        "provider": "gemini",
        "model": "gemini-2.5-flash",
        "base_url": "https://generativelanguage.googleapis.com/v1beta",
        "api_key_env": "NEORWC_GEMINI_KEY"
      }
    }
  }
}
```

## AI configuration

NeoAssist now supports three provider files:

- `providers/gemini.go`
- `providers/openai.go`
- `providers/ollama.go`

Default behavior:

- default provider: `gemini`
- default Gemini env var: `NEORWC_GEMINI_KEY`
- default OpenAI env var: `OPENAI_API_KEY`
- default Ollama base URL: `http://localhost:11434/api`

Example PowerShell setup:

```powershell
$env:NEORWC_GEMINI_KEY = "your-key"
$env:NEOASSIST_LOG_LEVEL = "debug"
.\bin\neoassist.exe ai status
.\bin\neoassist.exe help "git merge conflict" --ai
```

Provider API choices in `providers/` follow the official docs:

- Gemini: https://ai.google.dev/gemini-api/docs/text-generation
- OpenAI Responses API: https://platform.openai.com/docs/api-reference/responses
- Ollama generate API: https://docs.ollama.com/api

## Plugin manifest

Plugins are discovered from `%USERPROFILE%\\.neoassist\\plugins` on Windows or `~/.neoassist/plugins` on Linux and macOS.

Minimal manifest:

```json
{
  "id": "docker-doctor",
  "name": "Docker Doctor",
  "version": "1.0.0",
  "description": "Checks Docker daemon state before deployment commands.",
  "executable": "python",
  "args": ["doctor.py"],
  "working_dir": ".",
  "timeout_seconds": 60
}
```

Manifest behavior:

- relative `executable` and `working_dir` values are resolved from the plugin directory
- plugin environment variables can be declared in `env`
- `plugin install` copies a whole plugin directory into the NeoAssist plugins directory
- `plugin run` streams the plugin's stdout and stderr directly back to the terminal

## Voice configuration

NeoAssist does not embed a speech model. Instead, it integrates with a local transcription tool that you choose.

Examples:

- `whisper-cli -f {input} --language {language}`
- `python transcribe.py {input}`

Supported argument placeholders:

- `{input}` absolute path to the audio file
- `{language}` requested language override
- `{prompt}` transcription prompt override

## Windows notes

- NeoAssist defaults to PowerShell on Windows and uses `-NoLogo -NoProfile -Command` for alias execution.
- `neoassist platform` shows the active shell, config file, and database path so troubleshooting stays local and explicit.
- `neoassist completion powershell` generates a native PowerShell completion script you can load from your profile.
- `neoassist shell install --shell powershell` appends helper functions to the current user PowerShell profile.
- If you want to run the binary from anywhere, add the `bin` directory to your user `Path`.
- Modern Windows Terminal and PowerShell render the color output correctly. Legacy shells may show reduced styling.

## Security and operational choices

- SQLite is local-only; deterministic features do not send commands or logs anywhere.
- Alias execution happens through the configured shell, so only run aliases you trust.
- The explainer is rule-based, deterministic, and suitable for offline use.
- AI features are opt-in and use whichever provider is configured in the active profile.
- Voice transcription is opt-in and only runs the local command configured in `config.json`.
- Plugins run as local executables, so install only plugins you trust.
- Configuration and data are stored in the user’s home directory instead of the repository.

## Roadmap

- package release builds for Windows, Linux, and macOS
- optional richer local-model workflows on top of Ollama
- a signed plugin marketplace once the manifest contract stabilizes

More detail is in [docs/architecture.md](docs/architecture.md).
