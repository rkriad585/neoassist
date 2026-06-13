package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"neoassist/internal/platform"
)

const (
	envHome              = "NEOASSIST_HOME"
	envAIProvider        = "NEOASSIST_AI_PROVIDER"
	envAIAPIKey          = "NEOASSIST_AI_API_KEY"
	envAIModel           = "NEOASSIST_AI_MODEL"
	envAIBaseURL         = "NEOASSIST_BASE_URL"
	envAIBaseURLAlias    = "NEOASSIST_AI_BASE_URL"
	envAISystemPrompt    = "NEOASSIST_AI_SYSTEM_PROMPT"
	envAITemperature     = "NEOASSIST_AI_TEMPERATURE"
	envAIMaxOutputTokens = "NEOASSIST_AI_MAX_OUTPUT_TOKENS"
	envAITimeoutSeconds  = "NEOASSIST_AI_TIMEOUT_SECONDS"
	envConfig            = "NEOASSIST_CONFIG"
	configFileName       = "config.toml"
	legacyConfigFileName = "config.json"
)

type AISettings struct {
	Provider        string  `json:"provider"`
	Model           string  `json:"model"`
	BaseURL         string  `json:"base_url,omitempty"`
	APIKeyEnv       string  `json:"api_key_env,omitempty"`
	SystemPrompt    string  `json:"system_prompt,omitempty"`
	Temperature     float64 `json:"temperature,omitempty"`
	MaxOutputTokens int     `json:"max_output_tokens,omitempty"`
	TimeoutSeconds  int     `json:"timeout_seconds,omitempty"`
}

type PluginSettings struct {
	Directory string `json:"directory"`
}

type VoiceSettings struct {
	TranscriberCommand string   `json:"transcriber_command,omitempty"`
	TranscriberArgs    []string `json:"transcriber_args,omitempty"`
	Language           string   `json:"language,omitempty"`
	Prompt             string   `json:"prompt,omitempty"`
	TimeoutSeconds     int      `json:"timeout_seconds,omitempty"`
}

type LogSettings struct {
	Level    string `json:"level,omitempty"`
	FilePath string `json:"file_path,omitempty"`
}

type AgentSettings struct {
	ApprovalMode          string   `json:"approval_mode"`
	MaxIterations         int      `json:"max_iterations"`
	CommandTimeoutSeconds int      `json:"command_timeout_seconds,omitempty"`
	AllowPatterns         []string `json:"allow_patterns,omitempty"`
	DenyPatterns          []string `json:"deny_patterns,omitempty"`
}

type Profile struct {
	DefaultShell string     `json:"default_shell"`
	Theme        string     `json:"theme"`
	ThemeMode    string     `json:"theme_mode,omitempty"`
	DatabasePath string     `json:"database_path,omitempty"`
	AI           AISettings `json:"ai"`
}

type Config struct {
	BaseDir         string             `json:"-"`
	ConfigPath      string             `json:"-"`
	DefaultShell    string             `json:"default_shell"`
	Theme           string             `json:"theme"`
	ThemeMode       string             `json:"theme_mode"`
	DatabasePath    string             `json:"database_path"`
	ActiveProfile   string             `json:"active_profile"`
	SuggestionLimit int                `json:"suggestion_limit"`
	AI              AISettings         `json:"ai"`
	Plugins         PluginSettings     `json:"plugins"`
	Voice           VoiceSettings      `json:"voice"`
	Log             LogSettings        `json:"log"`
	Agent           AgentSettings      `json:"agent"`
	Profiles        map[string]Profile `json:"profiles"`
}

func Load() (*Config, error) {
	return LoadWithPath("")
}

func LoadWithPath(configPathOverride string) (*Config, error) {
	baseDir, err := resolveBaseDir()
	if err != nil {
		return nil, err
	}
	configPathOverride = firstNonEmptyString(configPathOverride, os.Getenv(envConfig))
	configPath := filepath.Join(baseDir, configFileName)
	if strings.TrimSpace(configPathOverride) != "" {
		configPath, err = filepath.Abs(filepath.Clean(configPathOverride))
		if err != nil {
			return nil, fmt.Errorf("resolve config path: %w", err)
		}
		baseDir = filepath.Dir(configPath)
	}
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("create NeoAssist config directory: %w", err)
	}
	cfg := defaultConfig(baseDir, configPath)

	contents, err := os.ReadFile(configPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if migrated, migrateErr := loadLegacyConfig(filepath.Join(baseDir, legacyConfigFileName), cfg); migrateErr != nil {
				return nil, migrateErr
			} else if migrated {
				cfg.BaseDir = baseDir
				cfg.ConfigPath = configPath
				cfg.applyDefaults()
				if saveErr := cfg.Save(); saveErr != nil {
					return nil, saveErr
				}
				return cfg, nil
			}
			if saveErr := cfg.Save(); saveErr != nil {
				return nil, saveErr
			}
			return cfg, nil
		}
		return nil, fmt.Errorf("read config: %w", err)
	}

	if err := decodeConfigTOML(contents, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	cfg.BaseDir = baseDir
	cfg.ConfigPath = configPath
	cfg.applyDefaults()

	if err := cfg.Save(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) Save() error {
	if err := os.MkdirAll(c.BaseDir, 0o755); err != nil {
		return fmt.Errorf("ensure config directory: %w", err)
	}

	serialized, err := encodeConfigTOML(c)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	if err := writeFileSafely(c.ConfigPath, serialized, 0o644); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

func (c *Config) Shell() string {
	if profile, ok := c.Profiles[c.ActiveProfile]; ok && profile.DefaultShell != "" {
		return profile.DefaultShell
	}
	return c.DefaultShell
}

func (c *Config) ActiveDatabase() string {
	if profile, ok := c.Profiles[c.ActiveProfile]; ok && profile.DatabasePath != "" {
		return profile.DatabasePath
	}
	return c.DatabasePath
}

func (c *Config) ActiveTheme() string {
	if profile, ok := c.Profiles[c.ActiveProfile]; ok && profile.Theme != "" {
		return profile.Theme
	}
	return c.Theme
}

func (c *Config) ActiveThemeMode() string {
	if profile, ok := c.Profiles[c.ActiveProfile]; ok && profile.ThemeMode != "" {
		return profile.ThemeMode
	}
	return c.ThemeMode
}

func (c *Config) RefreshDefaults() {
	c.applyDefaults()
}

func (c *Config) ActiveAI() AISettings {
	profile := c.ActiveProfileConfig()
	return applyAIEnvironmentOverrides(mergeAISettings(c.AI, profile.AI))
}

func (c *Config) ActiveProfileConfig() Profile {
	profile, ok := c.Profiles[c.ActiveProfile]
	if !ok {
		profile = Profile{}
	}
	return c.applyProfileDefaults(profile)
}

func (c *Config) ProfileConfig(name string) (Profile, error) {
	profile, ok := c.Profiles[name]
	if !ok {
		return Profile{}, fmt.Errorf("profile %q was not found", name)
	}
	return c.applyProfileDefaults(profile), nil
}

func defaultConfig(baseDir, configPath string) *Config {
	defaultAI := defaultAISettings("gemini")
	return &Config{
		BaseDir:         baseDir,
		ConfigPath:      configPath,
		DefaultShell:    platform.DefaultShellForOS(),
		Theme:           "sunny_beach_day",
		ThemeMode:       "light",
		DatabasePath:    filepath.Join(baseDir, "neoassist.db"),
		ActiveProfile:   "default",
		SuggestionLimit: 8,
		AI:              defaultAI,
		Plugins:         defaultPluginSettings(baseDir),
		Voice:           defaultVoiceSettings(),
		Log:             defaultLogSettings(baseDir),
		Agent:           defaultAgentSettings(),
		Profiles: map[string]Profile{
			"default": {
				DefaultShell: platform.DefaultShellForOS(),
				Theme:        "sunny_beach_day",
				ThemeMode:    "light",
				AI:           defaultAI,
			},
		},
	}
}

func (c *Config) applyDefaults() {
	if c.DefaultShell == "" {
		c.DefaultShell = platform.DefaultShellForOS()
	}
	if c.Theme == "" {
		c.Theme = "sunny_beach_day"
	}
	c.ThemeMode = normalizeThemeMode(c.ThemeMode)
	if c.Theme == "neo-sunrise" {
		c.Theme = "sunny_beach_day"
	}
	if c.DatabasePath == "" {
		c.DatabasePath = filepath.Join(c.BaseDir, "neoassist.db")
	}
	if c.ActiveProfile == "" {
		c.ActiveProfile = "default"
	}
	if c.SuggestionLimit <= 0 {
		c.SuggestionLimit = 8
	}
	c.AI = normalizeAISettings(c.AI)
	c.Plugins = normalizePluginSettings(c.Plugins, c.BaseDir)
	c.Voice = normalizeVoiceSettings(c.Voice)
	c.Log = normalizeLogSettings(c.Log, c.BaseDir)
	c.Agent = normalizeAgentSettings(c.Agent)
	if c.Profiles == nil {
		c.Profiles = make(map[string]Profile)
	}
	for name, profile := range c.Profiles {
		c.Profiles[name] = c.applyProfileDefaults(profile)
	}
	c.Profiles[c.ActiveProfile] = c.applyProfileDefaults(c.Profiles[c.ActiveProfile])
}

func resolveBaseDir() (string, error) {
	if override := os.Getenv(envHome); override != "" {
		return filepath.Clean(override), nil
	}
	return EnsureProjectConfigDir(ProjectName)
}

func loadLegacyConfig(path string, cfg *Config) (bool, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("read legacy config: %w", err)
	}
	if err := json.Unmarshal(contents, cfg); err != nil {
		return false, fmt.Errorf("parse legacy config: %w", err)
	}
	return true, nil
}

func (c *Config) applyProfileDefaults(profile Profile) Profile {
	if profile.DefaultShell == "" {
		profile.DefaultShell = c.DefaultShell
	}
	if profile.Theme == "" {
		profile.Theme = c.Theme
	}
	profile.ThemeMode = normalizeThemeMode(firstNonEmptyString(profile.ThemeMode, c.ThemeMode))
	if profile.Theme == "neo-sunrise" {
		profile.Theme = "sunny_beach_day"
	}
	if profile.DatabasePath == "" {
		profile.DatabasePath = c.DatabasePath
	}
	profile.AI = mergeAISettings(c.AI, profile.AI)
	return profile
}

func normalizeThemeMode(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "dark":
		return "dark"
	case "light", "":
		return "light"
	default:
		return "light"
	}
}

func mergeAISettings(base, override AISettings) AISettings {
	base = normalizeAISettings(base)
	selectedProvider := base.Provider
	if override.Provider != "" {
		selectedProvider = strings.ToLower(strings.TrimSpace(override.Provider))
	}

	merged := defaultAISettings(selectedProvider)
	if base.Provider == selectedProvider {
		if base.Model != "" {
			merged.Model = base.Model
		}
		if base.BaseURL != "" {
			merged.BaseURL = base.BaseURL
		}
		if base.APIKeyEnv != "" {
			merged.APIKeyEnv = base.APIKeyEnv
		}
	}
	if base.SystemPrompt != "" {
		merged.SystemPrompt = base.SystemPrompt
	}
	if base.Temperature != 0 {
		merged.Temperature = base.Temperature
	}
	if base.MaxOutputTokens != 0 {
		merged.MaxOutputTokens = base.MaxOutputTokens
	}
	if base.TimeoutSeconds != 0 {
		merged.TimeoutSeconds = base.TimeoutSeconds
	}

	if override.Provider != "" {
		merged.Provider = override.Provider
	}
	if override.Model != "" {
		merged.Model = override.Model
	}
	if override.BaseURL != "" {
		merged.BaseURL = override.BaseURL
	}
	if override.APIKeyEnv != "" {
		merged.APIKeyEnv = override.APIKeyEnv
	}
	if override.SystemPrompt != "" {
		merged.SystemPrompt = override.SystemPrompt
	}
	if override.Temperature != 0 {
		merged.Temperature = override.Temperature
	}
	if override.MaxOutputTokens != 0 {
		merged.MaxOutputTokens = override.MaxOutputTokens
	}
	if override.TimeoutSeconds != 0 {
		merged.TimeoutSeconds = override.TimeoutSeconds
	}
	return normalizeAISettings(merged)
}

func normalizeAISettings(settings AISettings) AISettings {
	settings.Provider = strings.ToLower(strings.TrimSpace(settings.Provider))
	if settings.Provider == "" {
		settings.Provider = "gemini"
	}

	defaults := defaultAISettings(settings.Provider)
	if settings.Model == "" {
		settings.Model = defaults.Model
	}
	if settings.BaseURL == "" {
		settings.BaseURL = defaults.BaseURL
	}
	if settings.APIKeyEnv == "" {
		settings.APIKeyEnv = defaults.APIKeyEnv
	}
	if settings.SystemPrompt == "" {
		settings.SystemPrompt = defaults.SystemPrompt
	}
	if settings.Temperature == 0 {
		settings.Temperature = defaults.Temperature
	}
	if settings.MaxOutputTokens == 0 {
		settings.MaxOutputTokens = defaults.MaxOutputTokens
	}
	if settings.TimeoutSeconds == 0 {
		settings.TimeoutSeconds = defaults.TimeoutSeconds
	}
	return settings
}

func applyAIEnvironmentOverrides(settings AISettings) AISettings {
	settings = normalizeAISettings(settings)
	if provider := strings.ToLower(strings.TrimSpace(os.Getenv(envAIProvider))); provider != "" {
		settings = defaultAISettings(provider)
	}
	if model := strings.TrimSpace(os.Getenv(envAIModel)); model != "" {
		settings.Model = model
	}
	if baseURL := firstNonEmptyEnv(envAIBaseURL, envAIBaseURLAlias); baseURL != "" {
		settings.BaseURL = baseURL
	}
	if _, ok := os.LookupEnv(envAIAPIKey); ok && strings.TrimSpace(os.Getenv(envAIAPIKey)) != "" {
		settings.APIKeyEnv = envAIAPIKey
	}
	if systemPrompt := strings.TrimSpace(os.Getenv(envAISystemPrompt)); systemPrompt != "" {
		settings.SystemPrompt = systemPrompt
	}
	if temperature := strings.TrimSpace(os.Getenv(envAITemperature)); temperature != "" {
		if parsed, err := strconv.ParseFloat(temperature, 64); err == nil {
			settings.Temperature = parsed
		}
	}
	if maxTokens := strings.TrimSpace(os.Getenv(envAIMaxOutputTokens)); maxTokens != "" {
		if parsed, err := strconv.Atoi(maxTokens); err == nil {
			settings.MaxOutputTokens = parsed
		}
	}
	if timeoutSeconds := strings.TrimSpace(os.Getenv(envAITimeoutSeconds)); timeoutSeconds != "" {
		if parsed, err := strconv.Atoi(timeoutSeconds); err == nil {
			settings.TimeoutSeconds = parsed
		}
	}
	return normalizeAISettings(settings)
}

func firstNonEmptyEnv(names ...string) string {
	for _, name := range names {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	return ""
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func defaultAISettings(provider string) AISettings {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "openai-compatible":
		return AISettings{
			Provider:        "openai-compatible",
			Model:           "gpt-4o-mini",
			BaseURL:         "https://api.openai.com/v1",
			APIKeyEnv:       envAIAPIKey,
			SystemPrompt:    "You are NeoAssist, a pragmatic terminal assistant focused on concrete, safe developer guidance.",
			Temperature:     0.2,
			MaxOutputTokens: 900,
			TimeoutSeconds:  45,
		}
	case "openai":
		return AISettings{
			Provider:        "openai",
			Model:           "gpt-5.2",
			BaseURL:         "https://api.openai.com/v1",
			APIKeyEnv:       envAIAPIKey,
			SystemPrompt:    "You are NeoAssist, a pragmatic terminal assistant focused on concrete, safe developer guidance.",
			Temperature:     0.2,
			MaxOutputTokens: 900,
			TimeoutSeconds:  45,
		}
	case "ollama":
		return AISettings{
			Provider:        "ollama",
			Model:           "gemma3",
			BaseURL:         "http://localhost:11434/api",
			SystemPrompt:    "You are NeoAssist, a pragmatic terminal assistant focused on concrete, safe developer guidance.",
			Temperature:     0.2,
			MaxOutputTokens: 900,
			TimeoutSeconds:  45,
		}
	default:
		return AISettings{
			Provider:        "gemini",
			Model:           "gemini-2.5-flash",
			BaseURL:         "https://generativelanguage.googleapis.com/v1beta",
			APIKeyEnv:       envAIAPIKey,
			SystemPrompt:    "You are NeoAssist, a pragmatic terminal assistant focused on concrete, safe developer guidance.",
			Temperature:     0.2,
			MaxOutputTokens: 900,
			TimeoutSeconds:  45,
		}
	}
}

func defaultPluginSettings(baseDir string) PluginSettings {
	return PluginSettings{
		Directory: filepath.Join(baseDir, "plugins"),
	}
}

func normalizePluginSettings(settings PluginSettings, baseDir string) PluginSettings {
	if strings.TrimSpace(settings.Directory) == "" {
		settings.Directory = filepath.Join(baseDir, "plugins")
	}
	return settings
}

func defaultVoiceSettings() VoiceSettings {
	return VoiceSettings{
		TranscriberArgs: []string{"{input}"},
		Language:        "en",
		Prompt:          "Transcribe this developer voice note into a concise terminal-focused request.",
		TimeoutSeconds:  120,
	}
}

func normalizeVoiceSettings(settings VoiceSettings) VoiceSettings {
	defaults := defaultVoiceSettings()
	if len(settings.TranscriberArgs) == 0 {
		settings.TranscriberArgs = append([]string(nil), defaults.TranscriberArgs...)
	}
	if settings.Language == "" {
		settings.Language = defaults.Language
	}
	if settings.Prompt == "" {
		settings.Prompt = defaults.Prompt
	}
	if settings.TimeoutSeconds == 0 {
		settings.TimeoutSeconds = defaults.TimeoutSeconds
	}
	return settings
}

func defaultLogSettings(baseDir string) LogSettings {
	return LogSettings{
		Level:    "off",
		FilePath: filepath.Join(baseDir, "history.log"),
	}
}

func normalizeLogSettings(settings LogSettings, baseDir string) LogSettings {
	defaults := defaultLogSettings(baseDir)
	if strings.TrimSpace(settings.Level) == "" {
		settings.Level = defaults.Level
	}
	if strings.TrimSpace(settings.FilePath) == "" {
		settings.FilePath = defaults.FilePath
	}
	settings.Level = strings.ToLower(strings.TrimSpace(settings.Level))
	return settings
}

func defaultAgentSettings() AgentSettings {
	return AgentSettings{
		ApprovalMode:  "safe-auto",
		MaxIterations: 3,
		DenyPatterns: []string{
			"rm -rf *",
			"git reset --hard",
			"git clean *",
			"terraform destroy*",
		},
	}
}

func normalizeAgentSettings(settings AgentSettings) AgentSettings {
	defaults := defaultAgentSettings()
	switch strings.ToLower(strings.TrimSpace(settings.ApprovalMode)) {
	case "manual", "safe-auto", "full-auto":
		settings.ApprovalMode = strings.ToLower(strings.TrimSpace(settings.ApprovalMode))
	default:
		settings.ApprovalMode = defaults.ApprovalMode
	}
	if settings.MaxIterations <= 0 {
		settings.MaxIterations = defaults.MaxIterations
	}
	if settings.CommandTimeoutSeconds < 0 {
		settings.CommandTimeoutSeconds = 0
	}
	settings.AllowPatterns = compactStrings(settings.AllowPatterns)
	if len(settings.DenyPatterns) == 0 {
		settings.DenyPatterns = defaults.DenyPatterns
	} else {
		settings.DenyPatterns = compactStrings(settings.DenyPatterns)
	}
	return settings
}

func compactStrings(values []string) []string {
	items := make([]string, 0, len(values))
	seen := make(map[string]struct{})
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		key := strings.ToLower(value)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		items = append(items, value)
	}
	return items
}
