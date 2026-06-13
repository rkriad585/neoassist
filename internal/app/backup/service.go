package backup

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	aliasapp "neoassist/internal/app/alias"
	historyapp "neoassist/internal/app/history"
	snippetapp "neoassist/internal/app/snippet"
	"neoassist/internal/config"
)

const archiveVersion = "1"

type Archive struct {
	Version    string              `json:"version"`
	ExportedAt time.Time           `json:"exported_at"`
	Config     ConfigSnapshot      `json:"config"`
	Aliases    []aliasapp.Record   `json:"aliases"`
	Snippets   []snippetapp.Record `json:"snippets"`
	History    []historyapp.Entry  `json:"history"`
}

type ConfigSnapshot struct {
	BaseDir         string                    `json:"base_dir,omitempty"`
	DefaultShell    string                    `json:"default_shell"`
	Theme           string                    `json:"theme"`
	ThemeMode       string                    `json:"theme_mode"`
	DatabasePath    string                    `json:"database_path"`
	ActiveProfile   string                    `json:"active_profile"`
	SuggestionLimit int                       `json:"suggestion_limit"`
	AI              config.AISettings         `json:"ai"`
	Plugins         config.PluginSettings     `json:"plugins"`
	Voice           config.VoiceSettings      `json:"voice"`
	Log             config.LogSettings        `json:"log"`
	Profiles        map[string]config.Profile `json:"profiles"`
}

type ImportOptions struct {
	IncludeConfig  bool
	IncludeHistory bool
}

type ImportSummary struct {
	Aliases  int
	Snippets int
	History  int
	Profiles int
}

type aliasService interface {
	List(ctx context.Context) ([]aliasapp.Record, error)
	SaveRecord(ctx context.Context, record aliasapp.Record) error
}

type snippetService interface {
	List(ctx context.Context) ([]snippetapp.Record, error)
	SaveRecord(ctx context.Context, record snippetapp.Record) error
}

type historyService interface {
	ListAll(ctx context.Context) ([]historyapp.Entry, error)
	RecordEntry(ctx context.Context, entry historyapp.Entry) error
}

type Service struct {
	cfg      *config.Config
	aliases  aliasService
	snippets snippetService
	history  historyService
}

func NewService(cfg *config.Config, aliases aliasService, snippets snippetService, history historyService) *Service {
	return &Service{
		cfg:      cfg,
		aliases:  aliases,
		snippets: snippets,
		history:  history,
	}
}

func (s *Service) Export(ctx context.Context) (Archive, error) {
	aliases, err := s.aliases.List(ctx)
	if err != nil {
		return Archive{}, err
	}
	snippets, err := s.snippets.List(ctx)
	if err != nil {
		return Archive{}, err
	}
	history, err := s.history.ListAll(ctx)
	if err != nil {
		return Archive{}, err
	}

	profiles := make(map[string]config.Profile, len(s.cfg.Profiles))
	for name, profile := range s.cfg.Profiles {
		profiles[name] = profile
	}

	return Archive{
		Version:    archiveVersion,
		ExportedAt: time.Now().UTC(),
		Config: ConfigSnapshot{
			BaseDir:         s.cfg.BaseDir,
			DefaultShell:    s.cfg.DefaultShell,
			Theme:           s.cfg.Theme,
			ThemeMode:       s.cfg.ThemeMode,
			DatabasePath:    s.cfg.DatabasePath,
			ActiveProfile:   s.cfg.ActiveProfile,
			SuggestionLimit: s.cfg.SuggestionLimit,
			AI:              s.cfg.AI,
			Plugins:         s.cfg.Plugins,
			Voice:           s.cfg.Voice,
			Log:             s.cfg.Log,
			Profiles:        profiles,
		},
		Aliases:  aliases,
		Snippets: snippets,
		History:  history,
	}, nil
}

func (s *Service) ExportJSON(ctx context.Context) ([]byte, error) {
	archive, err := s.Export(ctx)
	if err != nil {
		return nil, err
	}
	contents, err := json.MarshalIndent(archive, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal backup archive: %w", err)
	}
	return contents, nil
}

func (s *Service) Import(ctx context.Context, archive Archive, options ImportOptions) (ImportSummary, error) {
	summary := ImportSummary{}

	for _, item := range archive.Aliases {
		if err := s.aliases.SaveRecord(ctx, item); err != nil {
			return summary, err
		}
		summary.Aliases++
	}

	for _, item := range archive.Snippets {
		if err := s.snippets.SaveRecord(ctx, item); err != nil {
			return summary, err
		}
		summary.Snippets++
	}

	if options.IncludeHistory {
		for _, item := range archive.History {
			if err := s.history.RecordEntry(ctx, item); err != nil {
				return summary, err
			}
			summary.History++
		}
	}

	if options.IncludeConfig {
		if err := s.applyConfigSnapshot(archive.Config); err != nil {
			return summary, err
		}
		summary.Profiles = len(archive.Config.Profiles)
	}

	return summary, nil
}

func ReadArchive(path string) (Archive, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return Archive{}, fmt.Errorf("read backup archive: %w", err)
	}
	var archive Archive
	if err := json.Unmarshal(contents, &archive); err != nil {
		return Archive{}, fmt.Errorf("parse backup archive: %w", err)
	}
	if strings.TrimSpace(archive.Version) == "" {
		return Archive{}, fmt.Errorf("backup archive version is missing")
	}
	if archive.Version != archiveVersion {
		return Archive{}, fmt.Errorf("backup archive version %q is not supported", archive.Version)
	}
	return archive, nil
}

func (s *Service) applyConfigSnapshot(snapshot ConfigSnapshot) error {
	s.cfg.DefaultShell = snapshot.DefaultShell
	s.cfg.Theme = snapshot.Theme
	s.cfg.ThemeMode = snapshot.ThemeMode
	if snapshot.DatabasePath != "" {
		s.cfg.DatabasePath = remapImportedPath(snapshot.BaseDir, s.cfg.BaseDir, snapshot.DatabasePath)
	}
	s.cfg.ActiveProfile = snapshot.ActiveProfile
	if snapshot.SuggestionLimit > 0 {
		s.cfg.SuggestionLimit = snapshot.SuggestionLimit
	}
	s.cfg.AI = snapshot.AI
	s.cfg.Plugins = snapshot.Plugins
	s.cfg.Plugins.Directory = remapImportedPath(snapshot.BaseDir, s.cfg.BaseDir, snapshot.Plugins.Directory)
	s.cfg.Voice = snapshot.Voice
	s.cfg.Log = snapshot.Log
	s.cfg.Log.FilePath = remapImportedPath(snapshot.BaseDir, s.cfg.BaseDir, snapshot.Log.FilePath)
	if s.cfg.Profiles == nil {
		s.cfg.Profiles = make(map[string]config.Profile)
	}
	for name, profile := range snapshot.Profiles {
		profile.DatabasePath = remapImportedPath(snapshot.BaseDir, s.cfg.BaseDir, profile.DatabasePath)
		s.cfg.Profiles[name] = profile
	}
	s.cfg.RefreshDefaults()
	return s.cfg.Save()
}

func remapImportedPath(sourceBaseDir, targetBaseDir, value string) string {
	value = strings.TrimSpace(value)
	sourceBaseDir = strings.TrimSpace(sourceBaseDir)
	targetBaseDir = strings.TrimSpace(targetBaseDir)
	if value == "" || sourceBaseDir == "" || targetBaseDir == "" {
		return value
	}

	absoluteBase, err := filepath.Abs(sourceBaseDir)
	if err != nil {
		return value
	}
	absoluteTarget, err := filepath.Abs(targetBaseDir)
	if err != nil {
		return value
	}
	absoluteValue, err := filepath.Abs(value)
	if err != nil {
		return value
	}

	relative, err := filepath.Rel(absoluteBase, absoluteValue)
	if err != nil {
		return value
	}
	if relative == "." {
		return absoluteTarget
	}
	if strings.HasPrefix(relative, "..") || filepath.IsAbs(relative) {
		return value
	}
	return filepath.Join(absoluteTarget, relative)
}
