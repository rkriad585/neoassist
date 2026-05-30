# Plugins And Voice

Plugins and voice input are optional integrations. They are local-command based so NeoAssist stays lightweight.

## Plugin Directory

Default plugin directory:

```text
<neoassist-home>/plugins
```

Inspect it:

```powershell
neoassist plugin dir
neoassist plugin list
```

## Plugin Manifest

Each plugin has a `plugin.json` manifest:

```json
{
  "id": "hello.plugin",
  "name": "Hello Plugin",
  "version": "0.1.0",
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

Valid plugin IDs use lowercase letters, numbers, dots, underscores, or hyphens. The executable can be a command on `PATH` or a file inside the plugin directory.

Runtime tokens:

- `{plugin_dir}` resolves to the installed plugin directory.
- `{plugin_id}` resolves to the plugin ID.

## Plugin Lifecycle

```powershell
neoassist plugin validate .\my-plugin
neoassist plugin install .\my-plugin
neoassist plugin show hello.plugin
neoassist plugin run hello.plugin -- arg1 arg2
neoassist plugin remove hello.plugin
```

Use `--force` with install only when you intend to replace an existing plugin:

```powershell
neoassist plugin install .\my-plugin --force
```

## Plugin Security

Plugins execute local processes. Treat them like scripts:

- Install plugins only from trusted sources.
- Read `plugin.json` before install.
- Prefer short `timeout_seconds` values.
- Avoid plugin manifests that run shell interpreters with opaque remote commands.

## Voice Configuration

Voice support runs a local transcriber command that you configure in `config.json`.

Example shape:

```json
{
  "voice": {
    "transcriber_command": "whisper",
    "transcriber_args": ["{input}", "--language", "{language}"],
    "language": "en",
    "prompt": "Transcribe this developer voice note into a concise terminal-focused request.",
    "timeout_seconds": 120
  }
}
```

The transcriber should write transcript text to stdout.

## Voice Commands

```powershell
neoassist voice status
neoassist voice transcribe note.wav
neoassist voice transcribe note.wav --language en
neoassist voice ask note.wav
```

`voice ask` transcribes the file first, then sends the transcript to the active AI provider.
