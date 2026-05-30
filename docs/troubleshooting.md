# Troubleshooting

Use `neoassist doctor` first. It checks shell, config, database, AI, plugin, voice, and local environment setup.

## Bootstrap Or SQLite Migration Errors

Example:

```text
neoassist bootstrap error: run sqlite migration: SQL logic error
```

Run with an isolated home to confirm whether the issue is an existing database:

```powershell
$env:NEOASSIST_HOME=(Join-Path (Get-Location) ".neoassist-smoke")
.\bin\neoassist.exe doctor
```

If the isolated home works, export data from the old home if possible and inspect the database path in `config.json`.

## Command Not Found

Check the binary path:

```powershell
.\bin\neoassist.exe --version
.\bin\neoassist.exe platform
```

If you want `neoassist` available globally, add the `bin` directory or installed binary directory to your shell `PATH`.

## Shell Integration Does Not Load

Check status:

```powershell
neoassist shell status --shell powershell
neoassist shell print --shell powershell
```

Then reinstall and restart the terminal:

```powershell
neoassist shell install --shell powershell
```

For Bash or Zsh, confirm the correct profile file is being loaded by your terminal.

## AI Key Missing

```powershell
neoassist ai status
neoassist profile show
```

Gemini default:

```powershell
$env:NEORWC_GEMINI_KEY="your-key"
```

OpenAI:

```powershell
$env:OPENAI_API_KEY="your-key"
```

Remember that environment variables set in one terminal are not automatically available in already-open terminals.

## Ollama Not Responding

Check the active profile:

```powershell
neoassist profile show
neoassist ai status
```

Confirm the configured base URL points to the local Ollama API, usually:

```text
http://localhost:11434/api
```

Also confirm the model configured in the profile exists locally.

## Alias Or Snippet Runs The Wrong Command

Print the resolved command before execution:

```powershell
neoassist alias run deploy --print-only -- api
neoassist snippet run install-python --print-only
```

If you use placeholders, check whether you need quoted placeholders such as `{1}` or raw placeholders such as `{1:raw}`.

## Agent Plan Has Multiple Steps

If NeoAssist refuses to execute a multi-step plan automatically, choose a step or run all steps explicitly:

```powershell
neoassist agent run "inspect repo" --step 1
neoassist agent run "inspect repo" --all
```

Use `--dry-run` before executing risky operations.

## Agent Command Requires Approval

In `safe-auto` mode, low-risk inspection commands run automatically, but medium and high risk commands ask for approval:

```powershell
neoassist agent inspect "gofmt -w ."
neoassist agent run "gofmt -w ." --command --approval manual
neoassist agent run "gofmt -w ." --command --yes
```

If a command is denied by policy, inspect `agent.deny_patterns` in `config.json` or pass a narrower command. Deny patterns still apply in `full-auto` mode.

## Patch Fails To Apply

Validate first:

```powershell
neoassist code patch check changes.patch
```

Common causes:

- The patch was generated against different file contents.
- The patch contains paths outside the workspace.
- The repository has uncommitted changes that conflict with the patch.

## Permission Errors On Windows

Use a workspace-local Go cache for builds and tests:

```powershell
New-Item -ItemType Directory -Force .gocache | Out-Null
$env:GOCACHE=(Resolve-Path .gocache).Path
go test ./...
```

Also check antivirus or controlled folder access if the binary cannot create files in the NeoAssist home.
