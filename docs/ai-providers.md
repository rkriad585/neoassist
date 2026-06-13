# AI Providers

NeoAssist works with **Gemini** (default), **OpenAI**, **Ollama**, and any OpenAI-compatible API.

## Quick Setup

**Gemini (default):**

```powershell
$env:NEORWC_GEMINI_KEY="your-gemini-key"
neoassist ai status
neoassist ai ask "explain docker connection refused"
```

**OpenAI:**

```powershell
$env:OPENAI_API_KEY="your-openai-key"
neoassist profile add openai --provider openai --model gpt-5.2 --api-key-env OPENAI_API_KEY
neoassist profile use openai
neoassist ai status
```

**Ollama** (local, no API key needed):

```powershell
neoassist profile add local-ai --provider ollama --model gemma3 --base-url http://localhost:11434/api
neoassist profile use local-ai
neoassist ai status
```

> Make sure the Ollama service is running and the model is downloaded.

**OpenAI-compatible** (OpenRouter, etc.):

```powershell
# Interactive setup
neoassist ai provider add-compatible --interactive

# Or all at once
neoassist ai provider add-compatible --name openrouter --base-url https://openrouter.ai/api/v1 --model openai/gpt-4o-mini --api-key-env OPENROUTER_API_KEY
neoassist profile use openrouter
$env:OPENROUTER_API_KEY="your-key"
neoassist ai status
```

## AI Commands

```powershell
neoassist ai status                          # check provider health
neoassist ai providers                       # list configured providers
neoassist ai ask "why is npm failing?"       # ask a question
neoassist ai explain app.log                 # explain with AI
neoassist ai suggest "deploy Docker stack"   # get suggestions
neoassist logs analyze app.log --ai          # analyze logs with AI
neoassist agent plan "fix tests" --ai        # plan with AI
```

## Profile Overrides

Customize provider settings per profile:

```powershell
neoassist profile update default `
  --provider gemini `
  --model gemini-2.5-flash `
  --api-key-env NEORWC_GEMINI_KEY `
  --timeout 45 `
  --max-output-tokens 900
```

## If Something Goes Wrong

- Run `neoassist ai status` and check `API key present`
- Run `neoassist profile show` to confirm the active profile
- Make sure the API key environment variable is set in your **current** terminal
- For Ollama, check the service is running at the configured base URL
- Run `neoassist doctor` for a complete environment check
