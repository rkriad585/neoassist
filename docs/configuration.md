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
.\bin\neoassist.exe theme list                       # show available themes
.\bin\neoassist.exe theme preview                    # preview the active theme
.\bin\neoassist.exe theme set vivid_nightfall        # change theme
.\bin\neoassist.exe theme set -i                     # choose theme interactively
.\bin\neoassist.exe theme mode dark                  # switch light/dark
.\bin\neoassist.exe config theme vivid_nightfall --mode dark   # set both via config
```

**Available themes:**

| Theme | Mode | Colors |
|---|---|---|
| `dark` | dark | `#0f172a`, `#111827`, `#1e293b`, `#334155`, `#64748b`, `#e2e8f0` |
| `light` | light | `#ffffff`, `#f8fafc`, `#e2e8f0`, `#cbd5e1`, `#475569`, `#0f172a` |
| `sunny_beach_day` (default) | light | `#264653`, `#2a9d8f`, `#e9c46a`, `#f4a261`, `#e76f51` |
| `olive_garden_feast` | light | `#606c38`, `#283618`, `#fefae0`, `#dda15e`, `#bc6c25` |
| `summer_ocean_breeze` | light | `#e63946`, `#f1faee`, `#a8dadc`, `#457b9d`, `#1d3557` |
| `refreshing_summer_fun` | light | `#8ecae6`, `#219ebc`, `#023047`, `#ffb703`, `#fb8500` |
| `black_gold_elegance` | dark | `#000000`, `#14213d`, `#fca311`, `#e5e5e5`, `#ffffff` |
| `vibrant_color_fiesta` | dark | `#ffbe0b`, `#fb5607`, `#ff006e`, `#8338ec`, `#3a86ff` |
| `light_steel` | light | `#f8f9fa`, `#e9ecef`, `#dee2e6`, `#ced4da`, `#adb5bd`, `#6c757d`, `#495057`, `#343a40`, `#212529` |
| `golden_twilight` | dark | `#000814`, `#001d3d`, `#003566`, `#ffc300`, `#ffd60a` |
| `deep_sea` | dark | `#0d1b2a`, `#1b263b`, `#415a77`, `#778da9`, `#e0e1dd` |
| `bright_green` | dark | `#004b23`, `#006400`, `#007200`, `#008000`, `#38b000`, `#70e000`, `#9ef01a`, `#ccff33` |
| `vivid_nightfall` | dark | `#10002b`, `#240046`, `#3c096c`, `#5a189a`, `#7b2cbf`, `#9d4edd`, `#c77dff`, `#e0aaff` |

Use `--theme` and `--theme-mode` flags to override for a single command:

```powershell
.\bin\neoassist.exe --theme deep_sea --theme-mode dark doctor
```

### Theme API (for developers)

Each theme exposes its colors through named roles:

| Role | Index | Usage |
|---|---|---|
| Primary | 0 | Title backgrounds, dominant tint |
| Success | 1 | OK status, success messages |
| Warning | 2 | Warning messages, card borders |
| Error | 3 | Failure messages, table borders |
| Accent | 4 | Section headers, bullet points |

Access colors in Go:

```go
import "neoassist/internal/ui"

colors := ui.Resolve("vivid_nightfall")
fmt.Println(colors.Primary)  // #10002b
fmt.Println(colors.Success)  // #240046
fmt.Println(colors.Accent)   // #7b2cbf

// Or from a Theme value
theme, _ := ui.Find("deep_sea")
fmt.Println(theme.Hex(ui.RoleWarning)) // #415a77
```

Direct ANSI colorized output:

```go
import "neoassist/internal/ui"

fmt.Println(ui.Colorize("bright green text", "#38b000"))
fmt.Println(ui.ColorizeBold("bold gold text", "#ffc300"))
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
