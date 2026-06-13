# Development Guide

A guide for contributors who want to build, test, and extend NeoAssist.

## Project Layout

```text
cmd/neoassist/            main package (entrypoint)
internal/cli/             Cobra command definitions and flags
internal/bootstrap/       dependency wiring (config → services → commands)
internal/app/             domain services (alias, agent, backup, voice, etc.)
internal/platform/        OS, shell, and process execution
internal/storage/sqlite/  SQLite schema and data access
internal/ui/              terminal rendering and themes
providers/                AI provider adapters (Gemini, OpenAI, Ollama)
docs/                     user and contributor documentation
```

## Build And Test

**Standard workflow:**

```powershell
gofmt -w cmd internal providers   # format all Go source
go test ./...                       # run all tests
go build -o bin\neoassist.exe ./cmd/neoassist   # build binary
```

**On restricted Windows (local Go cache):**

```powershell
New-Item -ItemType Directory -Force .gocache | Out-Null
$env:GOCACHE=(Resolve-Path .gocache).Path
go test ./...
```

## Smoke Tests (Quick Verification)

After building, run these to make sure everything works:

```powershell
.\bin\neoassist.exe platform
.\bin\neoassist.exe doctor
.\bin\neoassist.exe help "git merge conflict"
.\bin\neoassist.exe agent plan "git status -sb" --command
.\bin\neoassist.exe code map
```

**Tip:** Use an isolated home to avoid touching your real config:

```powershell
$env:NEOASSIST_HOME=(Join-Path (Get-Location) ".neoassist-dev-home")
.\bin\neoassist.exe doctor
```

## Coding Rules

| Rule | Why |
|---|---|
| Keep Cobra handlers thin | Parse args, call a service, render output — no SQL or shell logic |
| Business logic in `internal/app` | Testable without CLI or UI |
| OS/shell differences in `internal/platform` | One place to fix cross-platform issues |
| DB logic in `internal/storage/sqlite` | Keeps queries isolated from services |
| Wrap errors with context | Example: `fmt.Errorf("open sqlite database: %w", err)` |
| Run `gofmt` before tests | Consistent formatting |

## Testing Guidelines

- Use Go's standard `testing` package
- Test files go next to the package: `*_test.go`
- Prefer service tests over CLI tests (faster, more focused)
- Use temporary directories, not the real NeoAssist home

## SQLite Migrations

Migration code must work for both fresh installs and existing user databases. When adding a column or index:

1. Create tables first
2. Add missing columns with idempotent checks
3. Create indexes after referenced columns exist
4. Add regression tests using a legacy temporary database

## Documentation

Update the docs when you change:
- CLI commands or flags
- Config file fields
- Provider defaults
- Plugin manifest format
- Agent behavior
