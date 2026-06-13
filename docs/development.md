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

## Quick Commands (Makefile)

```bash
make build        # build binary for host platform
make test         # run all tests
make lint         # run golangci-lint or go vet
make format       # gofmt all Go source
make clean        # remove build artifacts
make install      # copy binary to ~/.local/bin
make docker       # build Docker image
make docker-run   # build and run container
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

**Docker:**

```bash
docker build -t neoassist:latest .
docker run --rm neoassist:latest doctor
docker compose up --build
```

The Docker image uses a multi-stage build producing a ~15 MB scratch image.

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

## Version & Ldflags

Version variables are declared in `cmd/neoassist/main.go` and injected at build time:

```go
var (
    Version        string  // -X main.Version=v0.596.46
    Commit         string  // -X main.Commit=a1b2c3d4
    PublisherName  string  // -X main.PublisherName=rkriad585
    PublisherEmail string  // -X main.PublisherEmail=rkriad585@gmail.com
)
```

At startup, `main()` copies these values into `internal/version` so all packages can access them. The startup banner (`internal/ui/banner`) reads from there and displays on `--version`:

```
╭───────────────────── neoassist ──────────────────────╮
│      Author : RK Riad Khan                           │
│      Version: v0.596.46                              │
│      Commit : a1b2c3d4                               │
│      GitHub : rkriad585/neoassist                    │
╰──────────────────────────────────────────────────────╯
```

The `.version` file in the repo root is the single source of truth. Build scripts and the GitHub release workflow read it automatically.

## Release Workflow

Tag and push to trigger the [release workflow](../.github/workflows/release.yml):

```bash
git tag vx.x.x        # e.g. v1.2.3, v0.1.0-beta
git push --tags
```

The workflow runs 5 sequential jobs:

### 1. Prepare (`prepare`)
- Fetches `.version` from GitHub raw URL (falls back to local `.version`, then git tag)
- Extracts version, commit SHA (8 chars), and pre-release flag (dash in tag → `true`)
- Outputs metadata for downstream jobs

### 2. Build (`build` — 6 parallel matrix)
Fail-fast is disabled so one platform failure doesn't cancel others:

| OS / Arch | Runner | Notes |
|---|---|---|
| `windows/amd64` | `windows-latest` | Machine type 9 |
| `windows/arm64` | `windows-latest` | Machine type 12 |
| `linux/amd64` | `ubuntu-latest` | |
| `linux/arm64` | `ubuntu-latest` | Cross-compiled with `aarch64-linux-gnu-gcc` |
| `darwin/amd64` | `macos-latest` | Intel runner |
| `darwin/arm64` | `macos-latest` | Native Apple Silicon |

LDFLAGS injected: `-X main.Version`, `-X main.Commit`, `-X main.PublisherName`, `-X main.PublisherEmail`. Each binary gets a `.sha256` checksum file.

### 3. Changelog (`changelog`)
- Gets the previous tag with `git tag --sort=-creatordate`
- Groups commits: `feat:` → ✨ New Features, `fix:` → 🐛 Bug Fixes, `perf:` → ⚡ Performance, `docs:` → 📖 Documentation, everything else → 🔧 Other Changes
- Outputs formatted release body with binary download table and checksum instructions

### 4. Publish (`release`)
- Downloads all artifacts via `actions/download-artifact@v4`
- Publishes GitHub Release via `softprops/action-gh-release@v2`
- Attaches all binaries + checksums, marks pre-release if tag contains `-`

### 5. Notify on Failure (`notify-on-failure`)
- Runs only if `failure()` (any upstream job failed)
- Writes failure summary to job summary

### Build Locally

```bash
./build.sh         # Linux / macOS
.\build.ps1        # Windows
```

## Documentation

Update the docs when you change:
- CLI commands or flags
- Config file fields
- Provider defaults
- Plugin manifest format
- Agent behavior
