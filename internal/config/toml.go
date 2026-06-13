package config

import (
	"bufio"
	"bytes"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func encodeConfigTOML(cfg *Config) ([]byte, error) {
	var b strings.Builder
	writeString(&b, "default_shell", cfg.DefaultShell)
	writeString(&b, "theme", cfg.Theme)
	writeString(&b, "theme_mode", cfg.ThemeMode)
	writeString(&b, "database_path", cfg.DatabasePath)
	writeString(&b, "active_profile", cfg.ActiveProfile)
	writeInt(&b, "suggestion_limit", cfg.SuggestionLimit)

	writeAISection(&b, "ai", cfg.AI)
	writeSection(&b, "plugins")
	writeString(&b, "directory", cfg.Plugins.Directory)
	writeSection(&b, "voice")
	writeString(&b, "transcriber_command", cfg.Voice.TranscriberCommand)
	writeStringList(&b, "transcriber_args", cfg.Voice.TranscriberArgs)
	writeString(&b, "language", cfg.Voice.Language)
	writeString(&b, "prompt", cfg.Voice.Prompt)
	writeInt(&b, "timeout_seconds", cfg.Voice.TimeoutSeconds)
	writeSection(&b, "log")
	writeString(&b, "level", cfg.Log.Level)
	writeString(&b, "file_path", cfg.Log.FilePath)
	writeSection(&b, "agent")
	writeString(&b, "approval_mode", cfg.Agent.ApprovalMode)
	writeInt(&b, "max_iterations", cfg.Agent.MaxIterations)
	writeInt(&b, "command_timeout_seconds", cfg.Agent.CommandTimeoutSeconds)
	writeStringList(&b, "allow_patterns", cfg.Agent.AllowPatterns)
	writeStringList(&b, "deny_patterns", cfg.Agent.DenyPatterns)

	for _, name := range sortedProfileNames(cfg.Profiles) {
		profile := cfg.Profiles[name]
		writeSection(&b, "profiles."+quoteTableName(name))
		writeString(&b, "default_shell", profile.DefaultShell)
		writeString(&b, "theme", profile.Theme)
		writeString(&b, "theme_mode", profile.ThemeMode)
		writeString(&b, "database_path", profile.DatabasePath)
		writeAISection(&b, "profiles."+quoteTableName(name)+".ai", profile.AI)
	}
	return []byte(b.String()), nil
}

func decodeConfigTOML(contents []byte, cfg *Config) error {
	section := ""
	scanner := bufio.NewScanner(bytes.NewReader(contents))
	for scanner.Scan() {
		line := strings.TrimSpace(stripComment(scanner.Text()))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "["), "]"))
			continue
		}
		key, raw, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("invalid TOML assignment %q", line)
		}
		key = strings.TrimSpace(key)
		raw = strings.TrimSpace(raw)
		if err := assignConfigValue(cfg, section, key, raw); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read TOML: %w", err)
	}
	return nil
}

func assignConfigValue(cfg *Config, section, key, raw string) error {
	switch section {
	case "":
		switch key {
		case "default_shell":
			cfg.DefaultShell = parseTOMLString(raw)
		case "theme":
			cfg.Theme = parseTOMLString(raw)
		case "theme_mode":
			cfg.ThemeMode = parseTOMLString(raw)
		case "database_path":
			cfg.DatabasePath = parseTOMLString(raw)
		case "active_profile":
			cfg.ActiveProfile = parseTOMLString(raw)
		case "suggestion_limit":
			cfg.SuggestionLimit = parseTOMLInt(raw)
		}
	case "ai":
		assignAIValue(&cfg.AI, key, raw)
	case "plugins":
		if key == "directory" {
			cfg.Plugins.Directory = parseTOMLString(raw)
		}
	case "voice":
		assignVoiceValue(&cfg.Voice, key, raw)
	case "log":
		assignLogValue(&cfg.Log, key, raw)
	case "agent":
		assignAgentValue(&cfg.Agent, key, raw)
	default:
		parts := parseTablePath(section)
		if len(parts) >= 2 && parts[0] == "profiles" {
			if cfg.Profiles == nil {
				cfg.Profiles = make(map[string]Profile)
			}
			name := parts[1]
			profile := cfg.Profiles[name]
			if len(parts) == 2 {
				assignProfileValue(&profile, key, raw)
			}
			if len(parts) == 3 && parts[2] == "ai" {
				assignAIValue(&profile.AI, key, raw)
			}
			cfg.Profiles[name] = profile
		}
	}
	return nil
}

func assignAIValue(settings *AISettings, key, raw string) {
	switch key {
	case "provider":
		settings.Provider = parseTOMLString(raw)
	case "model":
		settings.Model = parseTOMLString(raw)
	case "base_url":
		settings.BaseURL = parseTOMLString(raw)
	case "api_key_env":
		settings.APIKeyEnv = parseTOMLString(raw)
	case "system_prompt":
		settings.SystemPrompt = parseTOMLString(raw)
	case "temperature":
		settings.Temperature = parseTOMLFloat(raw)
	case "max_output_tokens":
		settings.MaxOutputTokens = parseTOMLInt(raw)
	case "timeout_seconds":
		settings.TimeoutSeconds = parseTOMLInt(raw)
	}
}

func assignVoiceValue(settings *VoiceSettings, key, raw string) {
	switch key {
	case "transcriber_command":
		settings.TranscriberCommand = parseTOMLString(raw)
	case "transcriber_args":
		settings.TranscriberArgs = parseTOMLStringList(raw)
	case "language":
		settings.Language = parseTOMLString(raw)
	case "prompt":
		settings.Prompt = parseTOMLString(raw)
	case "timeout_seconds":
		settings.TimeoutSeconds = parseTOMLInt(raw)
	}
}

func assignLogValue(settings *LogSettings, key, raw string) {
	switch key {
	case "level":
		settings.Level = parseTOMLString(raw)
	case "file_path":
		settings.FilePath = parseTOMLString(raw)
	}
}

func assignAgentValue(settings *AgentSettings, key, raw string) {
	switch key {
	case "approval_mode":
		settings.ApprovalMode = parseTOMLString(raw)
	case "max_iterations":
		settings.MaxIterations = parseTOMLInt(raw)
	case "command_timeout_seconds":
		settings.CommandTimeoutSeconds = parseTOMLInt(raw)
	case "allow_patterns":
		settings.AllowPatterns = parseTOMLStringList(raw)
	case "deny_patterns":
		settings.DenyPatterns = parseTOMLStringList(raw)
	}
}

func assignProfileValue(profile *Profile, key, raw string) {
	switch key {
	case "default_shell":
		profile.DefaultShell = parseTOMLString(raw)
	case "theme":
		profile.Theme = parseTOMLString(raw)
	case "theme_mode":
		profile.ThemeMode = parseTOMLString(raw)
	case "database_path":
		profile.DatabasePath = parseTOMLString(raw)
	}
}

func writeAISection(b *strings.Builder, section string, settings AISettings) {
	writeSection(b, section)
	writeString(b, "provider", settings.Provider)
	writeString(b, "model", settings.Model)
	writeString(b, "base_url", settings.BaseURL)
	writeString(b, "api_key_env", settings.APIKeyEnv)
	writeString(b, "system_prompt", settings.SystemPrompt)
	writeFloat(b, "temperature", settings.Temperature)
	writeInt(b, "max_output_tokens", settings.MaxOutputTokens)
	writeInt(b, "timeout_seconds", settings.TimeoutSeconds)
}

func writeSection(b *strings.Builder, name string) {
	b.WriteString("\n[")
	b.WriteString(name)
	b.WriteString("]\n")
}

func writeString(b *strings.Builder, key, value string) {
	b.WriteString(key)
	b.WriteString(" = ")
	b.WriteString(strconv.Quote(value))
	b.WriteByte('\n')
}

func writeInt(b *strings.Builder, key string, value int) {
	b.WriteString(key)
	b.WriteString(" = ")
	b.WriteString(strconv.Itoa(value))
	b.WriteByte('\n')
}

func writeFloat(b *strings.Builder, key string, value float64) {
	b.WriteString(key)
	b.WriteString(" = ")
	b.WriteString(strconv.FormatFloat(value, 'f', -1, 64))
	b.WriteByte('\n')
}

func writeStringList(b *strings.Builder, key string, values []string) {
	b.WriteString(key)
	b.WriteString(" = [")
	for index, value := range values {
		if index > 0 {
			b.WriteString(", ")
		}
		b.WriteString(strconv.Quote(value))
	}
	b.WriteString("]\n")
}

func stripComment(line string) string {
	inString := false
	escaped := false
	for index, r := range line {
		switch {
		case escaped:
			escaped = false
		case r == '\\':
			escaped = true
		case r == '"':
			inString = !inString
		case r == '#' && !inString:
			return line[:index]
		}
	}
	return line
}

func parseTOMLString(raw string) string {
	value, err := strconv.Unquote(strings.TrimSpace(raw))
	if err != nil {
		return strings.Trim(strings.TrimSpace(raw), `"`)
	}
	return value
}

func parseTOMLInt(raw string) int {
	value, _ := strconv.Atoi(strings.TrimSpace(raw))
	return value
}

func parseTOMLFloat(raw string) float64 {
	value, _ := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	return value
}

func parseTOMLStringList(raw string) []string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "[")
	raw = strings.TrimSuffix(raw, "]")
	items := splitTOMLList(raw)
	values := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		values = append(values, parseTOMLString(item))
	}
	return values
}

func splitTOMLList(raw string) []string {
	items := make([]string, 0)
	start := 0
	inString := false
	escaped := false
	for index, r := range raw {
		switch {
		case escaped:
			escaped = false
		case r == '\\':
			escaped = true
		case r == '"':
			inString = !inString
		case r == ',' && !inString:
			items = append(items, raw[start:index])
			start = index + 1
		}
	}
	items = append(items, raw[start:])
	return items
}

func parseTablePath(section string) []string {
	parts := make([]string, 0)
	for _, part := range splitTOMLPath(section) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		parts = append(parts, parseTOMLString(part))
	}
	return parts
}

func splitTOMLPath(raw string) []string {
	items := make([]string, 0)
	start := 0
	inString := false
	escaped := false
	for index, r := range raw {
		switch {
		case escaped:
			escaped = false
		case r == '\\':
			escaped = true
		case r == '"':
			inString = !inString
		case r == '.' && !inString:
			items = append(items, raw[start:index])
			start = index + 1
		}
	}
	items = append(items, raw[start:])
	return items
}

func quoteTableName(name string) string {
	return strconv.Quote(name)
}

func sortedProfileNames(profiles map[string]Profile) []string {
	names := make([]string, 0, len(profiles))
	for name := range profiles {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
