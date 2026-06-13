# Security Policy

## Supported Versions

| Version | Supported |
|---------|-----------|
| Latest  | ✅ Yes    |
| Older   | ❌ No     |

## Reporting a Vulnerability

If you discover a security vulnerability in NeoAssist, please:

1. **Do not** open a public GitHub issue
2. Email the details to **rkriad585@gmail.com**
3. Include a description of the vulnerability and steps to reproduce

We will respond within 48 hours and work on a fix. We ask that you give us
reasonable time to address the issue before disclosing it publicly.

## Scope

The following are in scope for security reviews:

- The CLI binary and its runtime behavior
- Config file handling and data storage
- Agent command execution and approval flows
- Plugin loading and execution
- Network requests made by the application (AI providers, self-update)

## Security Best Practices

- Keep your API keys in environment variables, not in config files
- Review agent commands before approving execution
- Do not install untrusted plugins
- Use `--dry-run` or `--print-only` when available to preview actions
- Run `neoassist doctor` regularly to check your environment
