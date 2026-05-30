# Configuration

NeoAssist writes configuration on first run and keeps user data local by default.

## NeoAssist Home

Default home directory:

- Windows: `%USERPROFILE%\.neoassist`
- Linux/macOS: `$HOME/.neoassist`

Override it for testing or portable installs:

```powershell
$env:NEOASSIST_HOME="C:\Tools\neoassist-home"
.\bin\neoassist.exe doctor
```

```bash
export NEOASSIST_HOME="$PWD/.neoassist-home"
./bin/neoassist doctor
```

## Config File

Main file:

```text
<neoassist-home>/config.json
```

Important fields:

```json
{
  "default_shell": "powershell",
  "theme": "neo-sunrise",
  "database_path": "C:\\Users\\you\\.neoassist\\neoassist.db",
  "active_profile": "default",
  "suggestion_limit": 8,
  "ai": {
    "provider": "gemini",
    "model": "gemini-2.5-flash",
    "base_url": "https://generativelanguage.googleapis.com/v1beta",
    "api_key_env": "NEORWC_GEMINI_KEY",
    "timeout_seconds": 45
  },
  "plugins": {
    "directory": "C:\\Users\\you\\.neoassist\\plugins"
  },
  "voice": {
    "transcriber_command": "",
    "transcriber_args": ["{input}"],
    "language": "en",
    "timeout_seconds": 120
  },
  "log": {
    "level": "off",
    "file_path": "C:\\Users\\you\\.neoassist\\neoassist.log"
  },
  "agent": {
    "approval_mode": "safe-auto",
    "max_iterations": 3,
    "command_timeout_seconds": 0,
    "allow_patterns": [],
    "deny_patterns": [
      "rm -rf *",
      "git reset --hard",
      "git clean *",
      "terraform destroy*"
    ]
  }
}
```

NeoAssist fills missing defaults automatically when the config is loaded.

## Profiles

Profiles let you switch shell, database, theme, and AI provider settings:

```powershell
.\bin\neoassist.exe profile list
.\bin\neoassist.exe profile add local --shell powershell --provider ollama --model gemma3
.\bin\neoassist.exe profile use local
.\bin\neoassist.exe profile show
```

Use separate database paths if you want isolated histories:

```powershell
.\bin\neoassist.exe profile add work --database "C:\Users\you\.neoassist\work.db"
```

## Logging

Logging is off by default. Enable it in config, through an environment variable, or with a flag:

```powershell
$env:NEOASSIST_LOG_LEVEL="debug"
$env:NEOASSIST_LOG_FILE="C:\Temp\neoassist.log"
.\bin\neoassist.exe --verbose doctor
.\bin\neoassist.exe --log-file C:\Temp\neoassist.log doctor
```

## Themes

```powershell
.\bin\neoassist.exe theme list
.\bin\neoassist.exe theme preview
.\bin\neoassist.exe theme set neo-sunrise
```

Themes are profile-aware, so changing a theme updates the active profile.

## Data Storage

SQLite stores aliases, snippets, history, agent runs, sessions, and session events. Use backup commands before moving between machines:

```powershell
.\bin\neoassist.exe backup export neoassist-backup.json
.\bin\neoassist.exe backup inspect neoassist-backup.json
.\bin\neoassist.exe backup import neoassist-backup.json
```

## Agent Safety

Agent approval modes control when NeoAssist can execute planned commands:

- `manual`: ask before every command.
- `safe-auto`: run low-risk inspection commands automatically and ask before medium or high risk commands.
- `full-auto`: run validated commands unless they match a deny pattern.

Configure default policy in `config.json`:

```json
{
  "agent": {
    "approval_mode": "safe-auto",
    "max_iterations": 3,
    "allow_patterns": ["go test *"],
    "deny_patterns": ["git reset*", "rm -rf *"]
  }
}
```

Override per command:

```powershell
neoassist agent inspect "gofmt -w ."
neoassist agent run "gofmt -w ." --command --approval manual
neoassist agent loop "fix tests" --ai --approval safe-auto
```
