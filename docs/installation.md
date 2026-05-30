# Installation

NeoAssist is a Go CLI application. It builds to a single binary and stores local data in a NeoAssist home directory.

## Requirements

- Go installed and available on `PATH`.
- Git installed for workspace diff, review, and patch workflows.
- A terminal shell: PowerShell, CMD, Bash, Zsh, or sh.
- Optional: API keys for Gemini or OpenAI, or a local Ollama server.

## Build From Source

Windows:

```powershell
go build -o bin\neoassist.exe ./cmd/neoassist
.\bin\neoassist.exe --version
.\bin\neoassist.exe platform
```

Linux or macOS:

```bash
go build -o bin/neoassist ./cmd/neoassist
./bin/neoassist --version
./bin/neoassist platform
```

## Windows Go Cache Tip

If your environment blocks the default Go build cache, use a local cache in the repository:

```powershell
New-Item -ItemType Directory -Force .gocache | Out-Null
$env:GOCACHE=(Resolve-Path .gocache).Path
go test ./...
go build -o bin\neoassist.exe ./cmd/neoassist
```

## First Run

NeoAssist creates its config and SQLite database automatically:

```powershell
.\bin\neoassist.exe doctor
.\bin\neoassist.exe help "command not found"
.\bin\neoassist.exe alias add gs "git status -sb"
.\bin\neoassist.exe alias run gs
```

## Shell Integration

PowerShell:

```powershell
.\bin\neoassist.exe shell status --shell powershell
.\bin\neoassist.exe shell install --shell powershell
```

Bash or Zsh:

```bash
neoassist shell status --shell bash
neoassist shell install --shell bash
neoassist shell install --shell zsh
```

Restart the terminal after installing shell helpers.

## Completions

```powershell
.\bin\neoassist.exe completion powershell --output neoassist-completion.ps1
```

```bash
neoassist completion bash > neoassist.bash
neoassist completion zsh > _neoassist
```

## Uninstall

Delete the built binary and remove shell profile lines that were added by `neoassist shell install`. Runtime data lives in the NeoAssist home directory, which defaults to `%USERPROFILE%\.neoassist` on Windows and `$HOME/.neoassist` on Linux/macOS.
