# Contributing to NeoAssist

Thank you for considering contributing to NeoAssist. This document outlines the
process for contributing code, documentation, or ideas.

## Getting Started

1. Fork the repository
2. Clone your fork: `git clone https://github.com/your-username/neoassist.git`
3. Create a feature branch: `git checkout -b feat/your-feature`
4. Install Go 1.26+
5. Run `go build ./cmd/neoassist` to verify your setup

## Development Workflow

```bash
# Format code
gofmt -w cmd internal providers

# Run tests
go test ./...

# Build for your platform
go build -o neoassist ./cmd/neoassist

# Smoke test
./neoassist platform
./neoassist doctor
```

## Code Style

- Run `gofmt` before committing
- Keep Cobra handlers thin — parse flags, call a service, render output
- Business logic goes in `internal/app/`, not in CLI files
- OS-specific behavior goes in `internal/platform/`
- Wrap errors with context: `fmt.Errorf("open database: %w", err)`
- Use existing package patterns — look at neighboring files before creating new ones

## Commit Messages

Use conventional commit format:

```
feat: add agent session persistence
fix: resolve PowerShell command inspection
docs: update configuration guide
perf: optimize suggestion query
```

## Pull Request Process

1. Ensure all tests pass: `go test ./...`
2. Run `gofmt -w cmd internal providers`
3. Update documentation if you change CLI commands, config fields, or behavior
4. Open a pull request with a clear title and description
5. Reference any related issues

## Testing

- Place tests next to the package under test, named `*_test.go`
- Use temporary directories for filesystem or SQLite tests
- Do not rely on the real NeoAssist home directory
- Run `go test ./...` before submitting

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
