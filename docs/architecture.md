# NeoAssist Architecture

**Version:** `v0.596.46`

Related docs: [Installation](installation.md), [Configuration](configuration.md), [Command Reference](commands.md), [Agent Workflows](agent-workflows.md), [AI Providers](ai-providers.md), and [Development](development.md).

## Goal

NeoAssist is designed as a production-leaning CLI product instead of a demo script. The codebase is structured so the shell interface, business logic, persistence, and platform-specific behavior remain separated.

## Architecture layers

### 1. CLI layer

`internal/cli` owns Cobra commands, flags, examples, and output formatting orchestration.

Responsibilities:

- parse user input
- validate command arguments
- call application services
- render output with the terminal UI package

### 2. Application services

`internal/app` contains the real domain behavior.

Responsibilities:

- alias lifecycle and execution
- agent planning, execution capture, repair planning, and run history
- agent command risk classification, approval policy enforcement, tool loops, and observe-plan-execute-repair loops
- persistent agent sessions with append-only timeline events
- interactive terminal console for browsing sessions, replaying runs, and triggering repair actions
- backup export/import orchestration
- snippet storage rules
- snippet execution through the configured shell
- shell-aware command-template expansion for aliases and snippets
- command history recording and search
- help topic lookup
- log and terminal error diagnosis
- automatic log summarization
- command suggestion ranking
- cross-source search orchestration
- local environment diagnostics
- lightweight runtime logging
- profile-aware AI orchestration
- plugin manifest loading and execution
- voice transcription orchestration through local speech-to-text commands

This is the layer to extend when additional provider, plugin, or workflow features are added.

### 3. Platform layer

`internal/platform` isolates OS and shell-specific behavior.

Responsibilities:

- detect OS and architecture
- determine the active shell
- execute alias commands across PowerShell, CMD, Bash, Zsh, and sh-compatible shells
- stream and capture shell execution results for agent workflows

### 4. Persistence layer

`internal/storage/sqlite` owns SQLite schema creation and repository implementations.

Responsibilities:

- initialize the local database
- enforce table/index creation
- keep alias, snippet, and history queries isolated from CLI code
- persist agent run records with captured stdout/stderr, exit code, duration, shell, and working directory
- persist sessions and timeline events for resumable agent workflows
- persist approval, denial, repair, replay, and command-run events as auditable session timeline entries

### 5. Bootstrap layer

`internal/bootstrap` wires config, storage, services, UI, and platform detection together in one place.

This keeps command constructors simple and avoids scattered dependency creation.

## Why this structure scales

- New commands can be added without putting SQL or shell logic inside Cobra handlers.
- Phase 2 features such as shell hooks or config profiles fit naturally into `internal/platform` and `internal/config`.
- The top-level `providers/` folder keeps Gemini, OpenAI, and Ollama HTTP clients separate from business logic.
- Theme-aware terminal rendering stays isolated inside `internal/ui` instead of leaking style choices into services.
- Plugins and voice transcription fit as separate service packages without rewriting the MVP foundation.
- Shell quoting and placeholder expansion live in `internal/platform`, so alias and snippet execution share the same cross-shell behavior.
- Tests can target rule-based services directly without spinning up the full CLI.
- Backup archives can move between NeoAssist homes while remapping home-relative database, plugin, and log paths safely.

## Data model

### Aliases

- `name`
- `command`
- `description`
- `created_at`
- `updated_at`

### Snippets

- `name`
- `body`
- `description`
- `tags`
- `created_at`
- `updated_at`

### Command history

- `command`
- `shell`
- `exit_code`
- `note`
- `created_at`

### Agent runs

- `goal`
- `session_id`
- `command`
- `source`
- `status`
- `shell`
- `cwd`
- `exit_code`
- `duration_ms`
- `summary`
- `stdout`
- `stderr`
- `created_at`

### Sessions

- `title`
- `objective`
- `status`
- `shell`
- `cwd`
- `created_at`
- `updated_at`

### Session events

- `session_id`
- `type`
- `summary`
- `payload`
- `created_at`

## Configuration strategy

NeoAssist creates `config.toml` automatically on first run under `~/.config/neostore/neoassist`.

Stored fields:

- default shell
- theme
- database path
- active profile
- suggestion limit
- log level and log file path
- plugin directory
- voice transcription command, args, and language defaults
- global AI defaults
- per-profile provider overrides

The MVP keeps profiles lightweight in the config shape so Phase 2 can add profile switching without a format rewrite.

## How It Works — Practical Examples

When you run a command, here's what happens behind the scenes:

### Running an alias

```powershell
neoassist alias run deploy
```

1. The CLI command (`internal/cli/alias_cmd.go`) receives your request
2. It calls the alias service (`internal/app/alias/service.go`), which loads `deploy` from SQLite
3. The platform layer (`internal/platform`) runs the command through your configured shell (PowerShell, Bash, etc.)
4. The history service records the command, shell, and exit code
5. The UI renders a styled success or failure result

### Explaining an error

```powershell
neoassist explain "npm ERR! code EACCES"
```

1. The CLI reads your input (inline text or a file path)
2. The explain service (`internal/app/explain`) checks the input against known error patterns
3. Matched issues are ranked by severity
4. The UI prints likely causes and practical fixes

### Agent task execution

```powershell
neoassist agent run "inspect the current git repo"
```

1. The agent service creates or attaches to a persistent session
2. A plan is generated from the goal and recorded as session events
3. Each step is validated against the current shell
4. The platform runner executes and captures stdout/stderr
5. Results are stored in SQLite, linked to the session, and mirrored into command history
6. Later, `neoassist agent fix` can build repair steps from captured failure output

### Interactive console

```powershell
neoassist tui
```

1. The console loads recent sessions from SQLite
2. You navigate, search, fork, or export sessions — or run new commands
3. All execution still flows through the agent service for consistent event logging

## Phase 2 extension plan

- implemented: shell history importers and shell helper installers
- implemented: command suggestion ranking from aliases, snippets, and recent successful history
- implemented: grouped log analysis on top of deterministic error signatures
- implemented: profile commands for switching shells, data stores, and AI providers
- implemented: optional AI augmentation backed by provider-specific HTTP clients
- implemented: unified search across aliases, snippets, history, and built-in guidance
- implemented: `doctor` diagnostics for local CLI setup checks
- implemented: profile-backed terminal theme previews and switching
- implemented: backup archives and shell completion generation for day-to-day workstation use
- implemented: agent planning, captured execution, repair flows, and persistent run history for terminal-native task execution
- implemented: Phase 1 V2 session/event runtime foundation for resumable agent workflows
- implemented: Phase 2 V2 terminal console, session search/fork/export workflows, and command replay

## Phase 3 extension plan

- implemented: provider-backed AI flows support Gemini, OpenAI, and Ollama adapters
- implemented: plugins are directory-based, manifest-driven executables discovered from the NeoAssist home directory
- implemented: voice input is an optional local-command integration so users can bring Whisper or another speech engine
- implemented: workspace code tools provide repo mapping, search, excerpts, and draft code plans for agentic coding workflows
- implemented: workspace diff review surfaces real Git changes for CLI and TUI inspection before applying or approving edits
- implemented: workspace patch workflows validate unified diffs, reject unsafe paths, and apply approved patches through Git
- implemented: deterministic workspace code review flags common risk patterns in diffs and suggests validation commands
- implemented: Phase 7 agentic terminal loop with internal tool loops, command risk classification, approval modes, policy allow/deny patterns, and TUI approval support
- next: expand provider-aware multimodal workflows, release packaging, optional plugin signing, and richer patch proposal workflows
