# AI Providers

NeoAssist supports Gemini, OpenAI, and Ollama through provider adapters in the top-level `providers/` package. The active provider comes from `config.json` and the active profile.

## Default Provider

Gemini is the default provider in this repository.

```json
{
  "provider": "gemini",
  "model": "gemini-2.5-flash",
  "api_key_env": "NEORWC_GEMINI_KEY"
}
```

Set the key:

```powershell
$env:NEORWC_GEMINI_KEY="your-gemini-key"
neoassist ai status
neoassist ai ask "explain docker connection refused"
```

## OpenAI

Create or update a profile:

```powershell
neoassist profile add openai --provider openai --model gpt-5.2 --api-key-env OPENAI_API_KEY
neoassist profile use openai
$env:OPENAI_API_KEY="your-openai-key"
neoassist ai status
neoassist ai ask "write a safe command plan for checking disk usage"
```

Default OpenAI base URL in the codebase:

```text
https://api.openai.com/v1
```

## Ollama

Ollama is local-first and does not require an API key by default:

```powershell
neoassist profile add local-ai --provider ollama --model gemma3 --base-url http://localhost:11434/api
neoassist profile use local-ai
neoassist ai status
neoassist ai ask "summarize this terminal error"
```

Make sure the Ollama service is running and the configured model is available locally.

## AI Commands

```powershell
neoassist ai status
neoassist ai providers
neoassist ai ask "why is npm install failing with EACCES?"
neoassist ai explain app.log
neoassist ai suggest "deploy a Docker Compose stack"
neoassist logs analyze app.log --ai
neoassist agent plan "fix failing tests" --ai
neoassist code plan "add tests for profile switching" --ai
```

## Profile Overrides

Profiles can override provider, model, base URL, key env, system prompt, temperature, max output tokens, and timeout:

```powershell
neoassist profile update default `
  --provider gemini `
  --model gemini-2.5-flash `
  --api-key-env NEORWC_GEMINI_KEY `
  --timeout 45 `
  --max-output-tokens 900
```

## Failure Checklist

- Run `neoassist ai status` and check `API key present`.
- Confirm the active profile with `neoassist profile show`.
- Check provider-specific environment variables in the same terminal session.
- For Ollama, confirm the local service URL and model name.
- Use `neoassist doctor` for a broader environment check.
