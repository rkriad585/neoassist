# Repository Guidelines

## Project Structure & Module Organization

NeoAssist is a Go CLI application. The entrypoint is `cmd/neoassist`, Cobra command wiring lives in `internal/cli`, and dependency construction is centralized in `internal/bootstrap`. Core behavior is split by domain under `internal/app`, including `agent`, `alias`, `snippet`, `history`, `logs`, `plugin`, and `voice`. Cross-platform shell and OS behavior belongs in `internal/platform`; SQLite repositories and migrations belong in `internal/storage/sqlite`; terminal rendering belongs in `internal/ui`. AI provider adapters are kept in the top-level `providers` package. Documentation lives in `README.md` and `docs/`.

## Build, Test, and Development Commands

Use a workspace-local Go cache on Windows when needed:

```powershell
New-Item -ItemType Directory -Force .gocache | Out-Null
$env:GOCACHE=(Resolve-Path .gocache).Path
```

Common commands:

```powershell
go test ./...                              # run all tests
go build -o bin\neoassist.exe ./cmd/neoassist  # build Windows binary
gofmt -w cmd internal providers            # format Go source
.\bin\neoassist.exe platform               # smoke-test runtime config
.\bin\neoassist.exe agent plan "git status" # smoke-test agent planning
```

## Coding Style & Naming Conventions

Use idiomatic Go and `gofmt` for all source changes. Package names should be short, lowercase, and domain-oriented, matching existing packages such as `agent`, `backup`, and `suggest`. Keep Cobra handlers thin: parse flags, call an app service, and render output. Put business logic in `internal/app`, not in CLI files. Prefer explicit errors with context, for example `fmt.Errorf("open sqlite database: %w", err)`.

## Testing Guidelines

Tests use Go’s standard `testing` package. Place tests next to the package under test and name files `*_test.go`. Favor focused service and repository tests over broad CLI tests unless command behavior is the feature. Use temporary directories for filesystem or SQLite tests, and avoid relying on the user’s real NeoAssist home. Run `go test ./...` before handing off changes.

## Commit & Pull Request Guidelines

This workspace does not include Git history, so use clear imperative commit messages such as `Add agent session persistence` or `Fix PowerShell command inspection`. Pull requests should include a short behavior summary, tests run, linked issue or task when available, and terminal output examples for user-facing CLI changes.

## Security & Configuration Tips

Do not commit local runtime data such as `.neoassist-*`, `.gocache`, `bin`, backups, logs, or generated completions. Keep provider keys in environment variables like `NEORWC_GEMINI_KEY` and `OPENAI_API_KEY`. Agent and plugin features execute local commands, so validate paths, preserve workspace boundaries, and require explicit approval for risky or destructive behavior.
