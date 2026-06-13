# Installation

NeoAssist is a Go CLI application. It builds to a single binary file — no dependencies to install.

## Requirements

- **Go** installed and on your `PATH`
- **Git** (needed for code diff, review, and patch workflows)
- A terminal: PowerShell, CMD, Bash, Zsh, or sh
- Optional: an API key for Gemini or OpenAI, or a local Ollama server

## Build From Source

**Using Makefile (Linux/macOS):**

```bash
make build
make install
make test
```

**Windows:**

```powershell
go build -o bin\neoassist.exe ./cmd/neoassist
.\bin\neoassist.exe --version
.\bin\neoassist.exe platform
```

**Linux / macOS:**

```bash
go build -o bin/neoassist ./cmd/neoassist
./bin/neoassist --version
./bin/neoassist platform
```

> **Tip:** On restricted Windows, use a workspace-local Go cache:
> ```powershell
> New-Item -ItemType Directory -Force .gocache | Out-Null
> $env:GOCACHE=(Resolve-Path .gocache).Path
> go build -o bin\neoassist.exe ./cmd/neoassist
> ```

**Docker:**

```bash
docker build -t neoassist:latest .
docker run --rm neoassist:latest doctor
docker compose up --build
```

## Automatic Install (No Go Required)

Install the latest release binary with a single command:

**Windows (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/rkriad585/neoassist/main/installer.ps1 | iex
```

**Linux / macOS:**
```bash
curl -fsSL https://raw.githubusercontent.com/rkriad585/neoassist/main/installer.sh | sh
```

The installer:
- Detects your OS and CPU architecture
- Downloads the matching binary from GitHub Releases
- Places it in `~/.config/neostore/neoassist/bin/`
- Adds the directory to your `PATH`
- Safe to re-run (idempotent)

**Uninstall via installer:**

Re-run the installer with the uninstall flag to clean everything:
```powershell
# Windows (PowerShell)
Invoke-RestMethod -Uri "https://raw.githubusercontent.com/rkriad585/neoassist/main/installer.ps1" | Invoke-Expression -ArgumentList "--selfuninstall"
```
```bash
# Linux / macOS
curl -fsSL https://raw.githubusercontent.com/rkriad585/neoassist/main/installer.sh | sh -s -- --selfuninstall
```

## First Run — What Happens

NeoAssist creates its config folder and SQLite database automatically on first launch:

```powershell
.\bin\neoassist.exe doctor                     # check everything works
.\bin\neoassist.exe help "command not found"    # get help with an error
.\bin\neoassist.exe alias add gs "git status -sb"   # save a shortcut
.\bin\neoassist.exe alias run gs                    # use your shortcut
```

Your config lives at:

| OS | Config file |
|---|---|
| Windows | `%USERPROFILE%\.config\neostore\neoassist\config.toml` |
| Linux / macOS | `$HOME/.config/neostore/neoassist/config.toml` |

Check the active path anytime:

```powershell
.\bin\neoassist.exe config show
```

## Shell Integration (Optional)

Make NeoAssist helpers available in every terminal:

**PowerShell:**

```powershell
.\bin\neoassist.exe shell status --shell powershell
.\bin\neoassist.exe shell install --shell powershell
```

**Bash / Zsh:**

```bash
neoassist shell status --shell bash
neoassist shell install --shell bash
```

> Restart your terminal after installing shell helpers.

## Command Completions (Optional)

Get tab-completion for NeoAssist commands:

```powershell
.\bin\neoassist.exe completion powershell --output neoassist-completion.ps1
```

```bash
neoassist completion bash > neoassist.bash
neoassist completion zsh > _neoassist
```

## Update

Update to the latest release with a single command:

```powershell
.\bin\neoassist.exe self-update
```

The updater fetches the latest version from GitHub, downloads the correct binary for your OS and architecture, and performs a safe atomic replacement. On Windows, the old binary is renamed to `.old` as a rollback safety net.

Use `--proxy` if you need to route the download through a proxy:

```powershell
.\bin\neoassist.exe self-update --proxy http://proxy.example.com:8080
```

## Uninstall

### Quick Uninstall (Recommended)

Use the built-in uninstall flag — it removes config files, deletes the binary, and gives you PATH cleanup instructions:

```powershell
.\bin\neoassist.exe --selfuninstall
```

On Unix, the binary is deleted immediately. On Windows, a temporary script handles delayed deletion of the running executable.

### Manual Uninstall

If the binary is already missing or broken, remove everything by hand:

1. Delete the config folder at `~/.config/neostore/neoassist` (Linux/macOS) or `%USERPROFILE%\.config\neostore\neoassist` (Windows)
2. Delete the binary (`bin/neoassist.exe` or `bin/neoassist`)
3. Remove lines added to your shell profile by `shell install`
4. Remove any `neostore/neoassist/bin` entries from your `PATH`
