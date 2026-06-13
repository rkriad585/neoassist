package doctor

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"neoassist/internal/app/ai"
	"neoassist/internal/app/plugin"
	"neoassist/internal/app/shell"
	"neoassist/internal/config"
	"neoassist/internal/platform"
	"neoassist/internal/ui"
)

type Status string

const (
	StatusPass Status = "pass"
	StatusWarn Status = "warn"
	StatusFail Status = "fail"
)

type Check struct {
	Name   string
	Status Status
	Detail string
}

type Report struct {
	Checks []Check
}

type Service struct {
	cfg          *config.Config
	platform     platform.Info
	shellService *shell.Service
	pluginSvc    *plugin.Service
	aiService    *ai.Service
	pinger       interface {
		PingContext(ctx context.Context) error
	}
}

func NewService(cfg *config.Config, platformInfo platform.Info, shellService *shell.Service, pluginSvc *plugin.Service, aiService *ai.Service, pinger interface {
	PingContext(ctx context.Context) error
}) *Service {
	return &Service{
		cfg:          cfg,
		platform:     platformInfo,
		shellService: shellService,
		pluginSvc:    pluginSvc,
		aiService:    aiService,
		pinger:       pinger,
	}
}

func (s *Service) Run() Report {
	checks := []Check{
		s.configCheck(),
		s.databaseCheck(),
		s.shellCheck(),
		s.shellProfileCheck(),
		s.shellHistoryCheck(),
		s.themeCheck(),
		s.aiCheck(),
		s.pluginCheck(),
		s.voiceCheck(),
	}
	return Report{Checks: checks}
}

func (r Report) Count(status Status) int {
	count := 0
	for _, check := range r.Checks {
		if check.Status == status {
			count++
		}
	}
	return count
}

func (s *Service) configCheck() Check {
	if info, err := os.Stat(s.cfg.ConfigPath); err == nil && !info.IsDir() {
		return Check{Name: "config", Status: StatusPass, Detail: s.cfg.ConfigPath}
	}
	return Check{Name: "config", Status: StatusFail, Detail: "config.toml is missing or unreadable"}
}

func (s *Service) databaseCheck() Check {
	if s.pinger != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		err := s.pinger.PingContext(ctx)
		if err == nil {
			return Check{Name: "database", Status: StatusPass, Detail: s.cfg.ActiveDatabase()}
		}
		return Check{Name: "database", Status: StatusFail, Detail: "database ping failed: " + err.Error()}
	}

	path := s.cfg.ActiveDatabase()
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		return Check{Name: "database", Status: StatusPass, Detail: path}
	}
	parent := filepath.Dir(path)
	if info, err := os.Stat(parent); err == nil && info.IsDir() {
		return Check{Name: "database", Status: StatusWarn, Detail: "database file will be created at " + path}
	}
	return Check{Name: "database", Status: StatusFail, Detail: "database directory is missing: " + parent}
}

func (s *Service) shellCheck() Check {
	shellName := s.platform.Shell
	if resolved, ok := resolveCommand(shellName); ok {
		return Check{Name: "shell", Status: StatusPass, Detail: resolved}
	}
	return Check{Name: "shell", Status: StatusFail, Detail: "configured shell is not resolvable: " + shellName}
}

func (s *Service) shellProfileCheck() Check {
	status, err := s.shellService.Status(s.platform.Shell, "")
	if err != nil {
		return Check{Name: "shell-profile", Status: StatusWarn, Detail: err.Error()}
	}
	if status.Installed {
		return Check{Name: "shell-profile", Status: StatusPass, Detail: status.ProfilePath}
	}
	return Check{Name: "shell-profile", Status: StatusWarn, Detail: "NeoAssist helpers are not installed in " + status.ProfilePath}
}

func (s *Service) shellHistoryCheck() Check {
	path, err := s.shellService.DefaultHistoryPath(s.platform.Shell)
	if err != nil {
		return Check{Name: "shell-history", Status: StatusWarn, Detail: err.Error()}
	}
	if _, err := os.Stat(path); err == nil {
		return Check{Name: "shell-history", Status: StatusPass, Detail: path}
	}
	return Check{Name: "shell-history", Status: StatusWarn, Detail: "history file not found yet: " + path}
}

func (s *Service) themeCheck() Check {
	theme := s.cfg.ActiveTheme()
	if ui.HasTheme(theme) {
		return Check{Name: "theme", Status: StatusPass, Detail: theme}
	}
	return Check{Name: "theme", Status: StatusWarn, Detail: "unknown theme " + theme + "; renderer falls back to sunny_beach_day"}
}

func (s *Service) aiCheck() Check {
	if s.aiService == nil {
		return Check{Name: "ai", Status: StatusWarn, Detail: "AI service is not configured"}
	}
	status := s.aiService.Status()
	switch strings.ToLower(strings.TrimSpace(status.Provider)) {
	case "openai", "gemini":
		if status.APIKeyPresent {
			return Check{Name: "ai", Status: StatusPass, Detail: status.Provider + " / " + status.Model}
		}
		return Check{Name: "ai", Status: StatusWarn, Detail: "set " + status.APIKeyEnv + " to enable " + status.Provider}
	case "ollama":
		if strings.TrimSpace(status.BaseURL) == "" {
			return Check{Name: "ai", Status: StatusFail, Detail: "ollama base URL is empty"}
		}
		return Check{Name: "ai", Status: StatusPass, Detail: status.BaseURL + " / " + status.Model}
	default:
		return Check{Name: "ai", Status: StatusWarn, Detail: "unsupported provider " + status.Provider}
	}
}

func (s *Service) pluginCheck() Check {
	path := s.cfg.Plugins.Directory
	info, err := os.Stat(path)
	if err != nil {
		if info, statErr := os.Stat(filepath.Dir(path)); statErr == nil && info.IsDir() {
			return Check{Name: "plugins", Status: StatusWarn, Detail: "plugin directory will be created on first install: " + path}
		}
		return Check{Name: "plugins", Status: StatusFail, Detail: "plugin directory parent is missing: " + filepath.Dir(path)}
	}
	if !info.IsDir() {
		return Check{Name: "plugins", Status: StatusFail, Detail: "plugin path is not a directory: " + path}
	}
	if s.pluginSvc == nil {
		return Check{Name: "plugins", Status: StatusWarn, Detail: path}
	}
	items, err := s.pluginSvc.List()
	if err != nil {
		return Check{Name: "plugins", Status: StatusFail, Detail: err.Error()}
	}
	if len(items) == 0 {
		return Check{Name: "plugins", Status: StatusWarn, Detail: "plugin directory is ready but currently empty: " + path}
	}
	return Check{Name: "plugins", Status: StatusPass, Detail: fmt.Sprintf("%s (%d installed)", path, len(items))}
}

func (s *Service) voiceCheck() Check {
	command := strings.TrimSpace(s.cfg.Voice.TranscriberCommand)
	if command == "" {
		return Check{Name: "voice", Status: StatusWarn, Detail: "voice transcription is not configured"}
	}
	if !hasInputPlaceholder(s.cfg.Voice.TranscriberArgs) {
		return Check{Name: "voice", Status: StatusWarn, Detail: "voice transcriber args do not include {input}; verify the command can read a file path"}
	}
	if resolved, ok := resolveCommand(command); ok {
		return Check{Name: "voice", Status: StatusPass, Detail: resolved + " / " + s.cfg.Voice.Language}
	}
	return Check{Name: "voice", Status: StatusFail, Detail: "voice transcriber is not resolvable: " + command}
}

func resolveCommand(command string) (string, bool) {
	command = strings.TrimSpace(command)
	if command == "" {
		return "", false
	}
	if filepath.IsAbs(command) {
		if _, err := os.Stat(command); err == nil {
			return command, true
		}
		return "", false
	}
	resolved, err := exec.LookPath(command)
	if err != nil {
		return "", false
	}
	return resolved, true
}

func hasInputPlaceholder(args []string) bool {
	if len(args) == 0 {
		return true
	}
	for _, arg := range args {
		if strings.Contains(arg, "{input}") {
			return true
		}
	}
	return false
}
