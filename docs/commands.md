# Command Reference

Run `neoassist [command] --help` for the exact flags supported by your binary.

## Help, Explain, And Logs

```powershell
neoassist help "git merge conflict"
neoassist help "command not found"
neoassist explain logs.txt
neoassist explain "npm ERR! code EACCES"
neoassist logs analyze app.log
neoassist logs analyze app.log --ai
```

`help` uses built-in guidance for common developer workflows. `explain` diagnoses pasted output or files. `logs analyze` summarizes line counts, repeated signals, detected issues, and recommendations.

## Aliases

```powershell
neoassist alias add deploy "docker compose up -d" --description "Start local stack"
neoassist alias list
neoassist alias show deploy
neoassist alias search docker
neoassist alias run deploy
neoassist alias run deploy --print-only
neoassist alias remove deploy
```

Alias templates support `{1}`, `{2}`, `{args}`, `{all}`, and raw variants such as `{1:raw}`.

## Snippets

```powershell
neoassist snippet add install-python --body "python -m venv .venv"
neoassist snippet add docker-cleanup "docker system prune -f" --tags docker,cleanup
neoassist snippet list
neoassist snippet show install-python
neoassist snippet search docker
neoassist snippet run install-python
neoassist snippet remove install-python
```

Snippets are reusable command blocks. Like aliases, they can resolve arguments into templates and run through the configured shell.

## History, Search, And Suggestions

```powershell
neoassist history add "go test ./..." --note "full suite"
neoassist history list --limit 20
neoassist history search docker
neoassist suggest "deploy docker stack"
neoassist search docker
```

`suggest` ranks useful aliases, snippets, and recent commands. `search` queries aliases, snippets, history, and built-in help from one command.

## Agent And Sessions

```powershell
neoassist agent plan "check docker daemon"
neoassist agent inspect "git reset --hard"
neoassist agent start "fix failing tests"
neoassist agent run "git status -sb" --command
neoassist agent run "fix merge conflicts" --ai --dry-run
neoassist agent loop "fix failing tests" --ai --approval safe-auto
neoassist agent tools
neoassist agent tool-loop "fix failing tests" --ai
neoassist agent exec "git status -sb"
neoassist agent fix
neoassist agent rerun 3
neoassist agent history --limit 10
neoassist agent show 3
neoassist session list
neoassist session show 1
neoassist session fork 1 --title "Retry deploy"
neoassist session export 1 --output session-1.json
neoassist tui
```

Agent commands persist prompts, plans, command output, failures, repairs, and replay events.

Approval flags are available on execution commands:

```powershell
neoassist agent run "gofmt -w ." --command --approval manual
neoassist agent run "go test ./..." --command --approval safe-auto
neoassist agent run "git status -sb" --command --approval full-auto
```

Use `agent inspect` before running unfamiliar commands.

## Workspace Code Tools

```powershell
neoassist code map
neoassist code search startup
neoassist code show internal/app/code/service.go --start-line 1 --lines 30
neoassist code plan "fix workspace code navigation"
neoassist code plan "fix workspace code navigation" --ai
neoassist code diff
neoassist code diff --cached
neoassist code review
neoassist code patch check changes.patch
neoassist code patch apply changes.patch
```

These commands are intended for repository inspection and safer code-change workflows.

## AI

```powershell
neoassist ai status
neoassist ai providers
neoassist ai ask "why is Docker refusing connections?"
neoassist ai explain app.log
neoassist ai suggest "deploy a Go service"
```

AI commands use the active profile provider. Gemini is the default provider.

## Shell, Profiles, Themes, And Diagnostics

```powershell
neoassist shell status --shell powershell
neoassist shell install --shell powershell
neoassist shell import --shell powershell
neoassist profile list
neoassist profile add local --provider ollama --model gemma3
neoassist profile use local
neoassist theme list
neoassist theme preview
neoassist theme set neo-sunrise
neoassist platform
neoassist doctor
```

## Backup, Plugins, Voice, And Completion

```powershell
neoassist backup export neoassist-backup.json
neoassist backup inspect neoassist-backup.json
neoassist backup import neoassist-backup.json
neoassist plugin list
neoassist plugin dir
neoassist plugin validate .\my-plugin
neoassist plugin install .\my-plugin
neoassist plugin run my-plugin -- arg1 arg2
neoassist voice status
neoassist voice transcribe note.wav
neoassist completion powershell --output neoassist-completion.ps1
```
