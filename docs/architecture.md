# NeoAssist Architecture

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

NeoAssist creates `config.json` automatically on first run.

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

## MVP flow examples

### Alias execution

1. CLI parses `neoassist alias run deploy`
2. Alias service loads the alias from SQLite
3. Platform runner executes the command in the configured shell
4. History service records the command, shell, and exit code
5. UI prints a styled success or failure result

### Log explanation

1. CLI resolves a file path or inline text
2. Explain service scans the input against a library of real regex signatures
3. Matched issues are ranked by severity
4. UI prints likely causes and practical fixes

### Agent execution

1. CLI parses `neoassist agent run "inspect the current git repo"`
2. Agent service creates or attaches to a persistent session
3. Agent service records prompt and plan events before execution
4. Every suggested step is validated against the current shell before execution
5. Platform runner streams and captures stdout/stderr for the selected steps
6. Agent run records are stored in SQLite, linked to the session, and mirrored into command history
7. `neoassist agent fix` can later build repair steps from the captured failure output and append a repair event

### Interactive session console

1. CLI parses `neoassist tui`
2. The console loads recent sessions and tracks an active session
3. Users can open, resume, search, fork, export, execute commands, rerun command blocks, or trigger repair plans
4. All command execution still flows through the agent service so events, run records, and history stay consistent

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
