# Development Guide

This repository is a Go CLI project organized around thin Cobra handlers and testable application services.

## Layout

```text
cmd/neoassist/            main package
internal/cli/             Cobra commands and flags
internal/bootstrap/       dependency wiring
internal/app/             domain services
internal/platform/        shell, OS, and process execution
internal/storage/sqlite/  schema and repositories
internal/ui/              terminal rendering and themes
providers/                AI provider adapters
docs/                     documentation
```

## Build And Test

```powershell
gofmt -w cmd internal providers
go test ./...
go build -o bin\neoassist.exe ./cmd/neoassist
```

Use a local cache if needed:

```powershell
New-Item -ItemType Directory -Force .gocache | Out-Null
$env:GOCACHE=(Resolve-Path .gocache).Path
go test ./...
```

## Smoke Tests

```powershell
.\bin\neoassist.exe platform
.\bin\neoassist.exe doctor
.\bin\neoassist.exe help "git merge conflict"
.\bin\neoassist.exe agent plan "git status -sb" --command
.\bin\neoassist.exe code map
```

Use an isolated home for tests that write config or SQLite data:

```powershell
$env:NEOASSIST_HOME=(Join-Path (Get-Location) ".neoassist-dev-home")
.\bin\neoassist.exe doctor
```

## Coding Rules

- Keep Cobra handlers thin: parse args, call a service, render output.
- Put business logic in `internal/app`.
- Keep OS and shell differences in `internal/platform`.
- Keep database schema and query logic in `internal/storage/sqlite`.
- Wrap errors with context, for example `fmt.Errorf("open sqlite database: %w", err)`.
- Run `gofmt` before tests.

## Testing Rules

- Use Go's standard `testing` package.
- Place tests next to the package under test with `*_test.go`.
- Prefer service and repository tests over broad CLI tests unless command wiring is the feature.
- Use temporary directories or isolated `NEOASSIST_HOME` values.
- Do not rely on the user's real NeoAssist home.

## SQLite Migrations

Schema creation and migrations live in `internal/storage/sqlite`. Migration code must support existing user databases, not only fresh installs. When adding a column or index:

- Create tables first.
- Add missing columns with idempotent checks.
- Create indexes after referenced columns exist.
- Add regression tests using a legacy temporary database.

## Documentation Changes

Update docs when changing user-facing commands, flags, config fields, provider defaults, plugin manifest shape, or agent behavior.
