package profile

import (
	"fmt"
	"sort"
	"strings"

	"neoassist/internal/config"
)

type Summary struct {
	Name      string
	Active    bool
	Shell     string
	Theme     string
	ThemeMode string
	Database  string
	Provider  string
	Model     string
	APIKeyEnv string
}

type UpdateInput struct {
	DefaultShell    string
	Theme           string
	ThemeMode       string
	DatabasePath    string
	Provider        string
	Model           string
	BaseURL         string
	APIKeyEnv       string
	SystemPrompt    string
	Temperature     float64
	MaxOutputTokens int
	TimeoutSeconds  int
}

type Service struct {
	cfg *config.Config
}

func NewService(cfg *config.Config) *Service {
	return &Service{cfg: cfg}
}

func (s *Service) List() []Summary {
	names := make([]string, 0, len(s.cfg.Profiles))
	for name := range s.cfg.Profiles {
		names = append(names, name)
	}
	sort.Strings(names)

	summaries := make([]Summary, 0, len(names))
	for _, name := range names {
		profile, _ := s.cfg.ProfileConfig(name)
		summaries = append(summaries, Summary{
			Name:      name,
			Active:    name == s.cfg.ActiveProfile,
			Shell:     profile.DefaultShell,
			Theme:     profile.Theme,
			ThemeMode: profile.ThemeMode,
			Database:  profile.DatabasePath,
			Provider:  profile.AI.Provider,
			Model:     profile.AI.Model,
			APIKeyEnv: profile.AI.APIKeyEnv,
		})
	}
	return summaries
}

func (s *Service) Show(name string) (Summary, error) {
	name = strings.TrimSpace(name)
	if name == "" || name == "active" {
		name = s.cfg.ActiveProfile
	}

	profile, err := s.cfg.ProfileConfig(name)
	if err != nil {
		return Summary{}, err
	}
	return Summary{
		Name:      name,
		Active:    name == s.cfg.ActiveProfile,
		Shell:     profile.DefaultShell,
		Theme:     profile.Theme,
		ThemeMode: profile.ThemeMode,
		Database:  profile.DatabasePath,
		Provider:  profile.AI.Provider,
		Model:     profile.AI.Model,
		APIKeyEnv: profile.AI.APIKeyEnv,
	}, nil
}

func (s *Service) Save(name string, input UpdateInput) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("profile name is required")
	}

	profile := s.cfg.Profiles[name]
	if input.DefaultShell != "" {
		profile.DefaultShell = input.DefaultShell
	}
	if input.Theme != "" {
		profile.Theme = input.Theme
	}
	if input.ThemeMode != "" {
		profile.ThemeMode = input.ThemeMode
	}
	if input.DatabasePath != "" {
		profile.DatabasePath = input.DatabasePath
	}
	if input.Provider != "" {
		profile.AI.Provider = input.Provider
	}
	if input.Model != "" {
		profile.AI.Model = input.Model
	}
	if input.BaseURL != "" {
		profile.AI.BaseURL = input.BaseURL
	}
	if input.APIKeyEnv != "" {
		profile.AI.APIKeyEnv = input.APIKeyEnv
	}
	if input.SystemPrompt != "" {
		profile.AI.SystemPrompt = input.SystemPrompt
	}
	if input.Temperature != 0 {
		profile.AI.Temperature = input.Temperature
	}
	if input.MaxOutputTokens != 0 {
		profile.AI.MaxOutputTokens = input.MaxOutputTokens
	}
	if input.TimeoutSeconds != 0 {
		profile.AI.TimeoutSeconds = input.TimeoutSeconds
	}

	s.cfg.Profiles[name] = profile
	if s.cfg.ActiveProfile == "" {
		s.cfg.ActiveProfile = name
	}
	s.cfg.RefreshDefaults()
	return s.cfg.Save()
}

func (s *Service) Use(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("profile name is required")
	}
	if _, ok := s.cfg.Profiles[name]; !ok {
		return fmt.Errorf("profile %q was not found", name)
	}
	s.cfg.ActiveProfile = name
	s.cfg.RefreshDefaults()
	return s.cfg.Save()
}

func (s *Service) Delete(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("profile name is required")
	}
	if name == s.cfg.ActiveProfile {
		return fmt.Errorf("cannot delete the active profile %q", name)
	}
	if _, ok := s.cfg.Profiles[name]; !ok {
		return fmt.Errorf("profile %q was not found", name)
	}
	delete(s.cfg.Profiles, name)
	return s.cfg.Save()
}
