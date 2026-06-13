# Troubleshooting

**Always start with `neoassist doctor`** — it checks your shell, config, database, AI provider, plugins, and voice setup in one command.

## Database / Migration Errors

**Error:** `neoassist bootstrap error: run sqlite migration: SQL logic error`

Try an isolated home to confirm whether the problem is with your existing database:

```powershell
$env:NEOASSIST_HOME=(Join-Path (Get-Location) ".neoassist-smoke")
.\bin\neoassist.exe doctor
```

If that works, export data from your old home and inspect the database path in `config.toml`.

## "NeoAssist: command not found"

```powershell
.\bin\neoassist.exe --version   # check the binary works
.\bin\neoassist.exe platform    # check OS info
```

To use `neoassist` globally, add the `bin` folder to your `PATH`.

## Shell Integration Not Loading

```powershell
neoassist shell status --shell powershell   # check current status
neoassist shell install --shell powershell  # reinstall helpers
```

Restart your terminal after installing. For Bash or Zsh, check that the correct profile file is sourced by your terminal.

## AI Key Is Missing

```powershell
neoassist ai status       # check provider health
neoassist profile show    # confirm active profile
```

Set the key in your **current** terminal:

```powershell
$env:NEORWC_GEMINI_KEY="your-key"    # Gemini (default)
$env:OPENAI_API_KEY="your-key"        # OpenAI
```

> Environment variables are per-terminal. Set them again in each new terminal session.

## Ollama Not Responding

```powershell
neoassist profile show   # check the configured base URL
neoassist ai status      # test the connection
```

The default Ollama URL is `http://localhost:11434/api`. Make sure the service is running and the model is downloaded.

## Alias Or Snippet Runs Wrong Command

Preview the resolved command without executing:

```powershell
neoassist alias run deploy --print-only
neoassist snippet run install-python --print-only
```

If using placeholders (`{1}`, `{args}`, etc.), check whether you need `{1}` (quoted) or `{1:raw}` (unquoted).

## Agent Plan Has Too Many Steps

Run one step at a time or all at once:

```powershell
neoassist agent run "inspect repo" --step 1
neoassist agent run "inspect repo" --all
```

Use `--dry-run` first to review the plan.

## Agent Command Needs Approval

In `safe-auto` mode, low-risk commands run automatically. For higher-risk commands:

```powershell
neoassist agent inspect "gofmt -w ."                     # check risk level
neoassist agent run "gofmt -w ." --command --approval manual  # approve manually
neoassist agent run "gofmt -w ." --command --yes              # skip approval
```

If a command is denied by policy, check `agent.deny_patterns` in `config.toml`.

## Patch Fails To Apply

```powershell
neoassist code patch check changes.patch   # validate first
```

Common causes:
- The patch was generated against different file contents
- The patch references files outside the workspace
- The repo has uncommitted changes that conflict

## Permission Errors On Windows

Use a local Go build cache:

```powershell
New-Item -ItemType Directory -Force .gocache | Out-Null
$env:GOCACHE=(Resolve-Path .gocache).Path
go build -o bin\neoassist.exe ./cmd/neoassist
```
