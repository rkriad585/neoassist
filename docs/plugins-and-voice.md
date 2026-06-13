# Plugins And Voice

Plugins and voice transcription are optional — they extend NeoAssist without bloating the core.

## Plugins

Plugins are local executables that NeoAssist discovers and runs. Each plugin lives in its own directory with a `plugin.json` manifest.

### Plugin Directory

```powershell
neoassist plugin dir    # show the plugins directory
neoassist plugin list   # list installed plugins
```

### Creating a Plugin

Each plugin needs a `plugin.json` manifest:

```json
{
  "id": "hello.plugin",
  "name": "Hello Plugin",
  "version": "0.596.46",
  "description": "Prints a greeting.",
  "executable": "hello.ps1",
  "args": ["{plugin_dir}"],
  "working_dir": "{plugin_dir}",
  "env": {
    "HELLO_PLUGIN_MODE": "local"
  },
  "timeout_seconds": 30
}
```

**Tokens** in args/working_dir/env values:
- `{plugin_dir}` → the installed plugin folder
- `{plugin_id}` → the plugin ID

### Plugin Lifecycle

```powershell
# Validate a plugin before installing it
neoassist plugin validate .\my-plugin

# Install it
neoassist plugin install .\my-plugin
neoassist plugin install .\my-plugin --force   # replace existing

# Use it
neoassist plugin show hello.plugin
neoassist plugin run hello.plugin -- arg1 arg2

# Remove it
neoassist plugin remove hello.plugin
```

### Plugin Security

Plugins run as local processes. Only install plugins from trusted sources, and review the manifest before installing.

## Voice Transcription

Voice support uses a local speech-to-text command (like Whisper) that you configure in `config.toml`:

```toml
[voice]
transcriber_command = "whisper"
transcriber_args = ["{input}", "--language", "{language}"]
language = "en"
timeout_seconds = 120
```

The transcriber must write the transcript to stdout.

### Voice Commands

```powershell
neoassist voice status                    # check voice setup
neoassist voice transcribe note.wav       # transcribe a file
neoassist voice transcribe note.wav --language en
neoassist voice ask note.wav              # transcribe + ask AI about it
```
