# Configuration

NeoAssist writes its config automatically on first run. You can change settings at any time.

## Config Directory

NeoAssist stores its config and SQLite database at:

| OS | Location |
|---|---|
| Windows | `%USERPROFILE%\.config\neostore\neoassist` |
| Linux / macOS | `$HOME/.config/neostore/neoassist` |

The main config file is `config.toml` inside that directory.

### Override for Testing

```powershell
# Override the whole config directory
$env:NEOASSIST_HOME="C:\Tools\neoassist-home"
.\bin\neoassist.exe doctor

# Or override just the config file for one command
.\bin\neoassist.exe --config C:\Tools\neoassist\config.toml doctor
```

```bash
export NEOASSIST_HOME="$PWD/.neoassist-home"
./bin/neoassist doctor
```

### Check Active Paths

```powershell
neoassist config show       # full config overview
neoassist config path       # config file location
neoassist config output-dir # where generated files are saved
```

## Output Directory

Generated files (backups, exports, completions) with simple filenames go to:

- Windows: `%USERPROFILE%\Downloads\neostore\neoassist`
- Linux / macOS: `$HOME/Downloads/neostore/neoassist`

```powershell
# These save to the output directory
neoassist backup export backup.json
neoassist completion powershell --output neoassist-completion.ps1
neoassist session export 1 --output session-1.json

# Use an absolute path to save elsewhere
neoassist backup export C:\Backups\my-backup.json
```

## Config File Reference

Here is a full `config.toml` with common fields:

```toml
default_shell = "powershell"
theme = "sunny_beach_day"
theme_mode = "light"
database_path = "C:\\Users\\you\\.config\\neostore\\neoassist\\neoassist.db"
active_profile = "default"
suggestion_limit = 8

[ai]
provider = "gemini"
model = "gemini-2.5-flash"
base_url = "https://generativelanguage.googleapis.com/v1beta"
api_key_env = "NEORWC_GEMINI_KEY"
timeout_seconds = 45

[plugins]
directory = "C:\\Users\\you\\.config\\neostore\\neoassist\\plugins"

[voice]
transcriber_command = ""
transcriber_args = ["{input}"]
language = "en"
timeout_seconds = 120

[log]
level = "off"
file_path = "C:\\Users\\you\\.config\\neostore\\neoassist\\history.log"

[agent]
approval_mode = "safe-auto"
max_iterations = 3
command_timeout_seconds = 0
allow_patterns = []
deny_patterns = ["rm -rf *", "git reset --hard", "git clean *", "terraform destroy*"]
```

> Missing fields are filled with defaults automatically when NeoAssist loads.

## Profiles

Switch between different configurations (shell, database, AI provider, theme):

```powershell
.\bin\neoassist.exe profile list                                    # see all profiles
.\bin\neoassist.exe profile add local --provider ollama --model gemma3  # create one
.\bin\neoassist.exe profile use local                                   # switch to it
.\bin\neoassist.exe profile show                                        # see current
```

Use separate databases for isolated histories:

```powershell
.\bin\neoassist.exe profile add work --database "C:\Users\you\.config\neostore\neoassist\work.db"
```

## Logging

Off by default. Enable it with:

```powershell
$env:NEOASSIST_LOG_LEVEL="debug"
$env:NEOASSIST_LOG_FILE="C:\Temp\history.log"
.\bin\neoassist.exe --verbose doctor
.\bin\neoassist.exe --log-file C:\Temp\history.log doctor
```

## Themes

NeoAssist ships with 14 built-in themes (light and dark variants):

```powershell
.\bin\neoassist.exe theme list          # show available themes
.\bin\neoassist.exe theme preview       # preview the active theme
.\bin\neoassist.exe theme set vivid_nightfall   # change theme
.\bin\neoassist.exe theme mode dark             # switch light/dark
```

**Available themes:**

`dark`, `light`, `sunny_beach_day`, `olive_garden_feast`, `summer_ocean_breeze`, `refreshing_summer_fun`, `black_gold_elegance`, `vibrant_color_fiesta`, `light_steel`, `golden_twilight`, `deep_sea`, `bright_green`, `vivid_nightfall`

Use `--theme` and `--theme-mode` flags to override for a single command:

```powershell
.\bin\neoassist.exe --theme deep_sea --theme-mode dark doctor
```

## Data Storage

SQLite stores aliases, snippets, history, agent runs, sessions, and session events. Back up your data before switching machines:

```powershell
.\bin\neoassist.exe backup export neoassist-backup.json
.\bin\neoassist.exe backup inspect neoassist-backup.json
.\bin\neoassist.exe backup import neoassist-backup.json
```

## Agent Safety

Approval modes control when the agent can execute commands:

| Mode | Behavior |
|---|---|
| `manual` | Ask before every command |
| `safe-auto` | Auto-run low-risk commands, ask before medium/high risk |
| `full-auto` | Run validated commands unless they match a deny pattern |

Configure defaults in `config.toml`:

```toml
[agent]
approval_mode = "safe-auto"
max_iterations = 3
allow_patterns = ["go test *"]
deny_patterns = ["git reset*", "rm -rf *"]
```

Override per command:

```powershell
neoassist agent inspect "gofmt -w ."
neoassist agent run "gofmt -w ." --command --approval manual
neoassist agent loop "fix tests" --ai --approval safe-auto
```
