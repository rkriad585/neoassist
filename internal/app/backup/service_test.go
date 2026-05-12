package backup

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	aliasapp "neoassist/internal/app/alias"
	historyapp "neoassist/internal/app/history"
	snippetapp "neoassist/internal/app/snippet"
	"neoassist/internal/config"
)

type aliasServiceStub struct {
	items []aliasapp.Record
	saved []aliasapp.Record
}

func (s *aliasServiceStub) List(ctx context.Context) ([]aliasapp.Record, error) {
	return append([]aliasapp.Record(nil), s.items...), nil
}

func (s *aliasServiceStub) SaveRecord(ctx context.Context, record aliasapp.Record) error {
	s.saved = append(s.saved, record)
	return nil
}

type snippetServiceStub struct {
	items []snippetapp.Record
	saved []snippetapp.Record
}

func (s *snippetServiceStub) List(ctx context.Context) ([]snippetapp.Record, error) {
	return append([]snippetapp.Record(nil), s.items...), nil
}

func (s *snippetServiceStub) SaveRecord(ctx context.Context, record snippetapp.Record) error {
	s.saved = append(s.saved, record)
	return nil
}

type historyServiceStub struct {
	items []historyapp.Entry
	saved []historyapp.Entry
}

func (s *historyServiceStub) ListAll(ctx context.Context) ([]historyapp.Entry, error) {
	return append([]historyapp.Entry(nil), s.items...), nil
}

func (s *historyServiceStub) RecordEntry(ctx context.Context, entry historyapp.Entry) error {
	s.saved = append(s.saved, entry)
	return nil
}

func TestExportIncludesCurrentData(t *testing.T) {
	cfg := newTestConfig(t)
	aliasSvc := &aliasServiceStub{items: []aliasapp.Record{{Name: "deploy", Command: "docker compose up -d"}}}
	snippetSvc := &snippetServiceStub{items: []snippetapp.Record{{Name: "venv", Body: "python -m venv .venv"}}}
	historySvc := &historyServiceStub{items: []historyapp.Entry{{Command: "docker ps", Shell: "bash", CreatedAt: time.Now().UTC()}}}

	service := NewService(cfg, aliasSvc, snippetSvc, historySvc)
	archive, err := service.Export(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if archive.Version != archiveVersion {
		t.Fatalf("expected version %q, got %q", archiveVersion, archive.Version)
	}
	if archive.Config.BaseDir != cfg.BaseDir {
		t.Fatalf("expected backup to include base dir %q, got %q", cfg.BaseDir, archive.Config.BaseDir)
	}
	if archive.Config.ActiveProfile != "default" {
		t.Fatalf("expected default active profile, got %q", archive.Config.ActiveProfile)
	}
	if len(archive.Aliases) != 1 || archive.Aliases[0].Name != "deploy" {
		t.Fatalf("expected alias data to be exported, got %#v", archive.Aliases)
	}
	if len(archive.Snippets) != 1 || archive.Snippets[0].Name != "venv" {
		t.Fatalf("expected snippet data to be exported, got %#v", archive.Snippets)
	}
	if len(archive.History) != 1 || archive.History[0].Command != "docker ps" {
		t.Fatalf("expected history data to be exported, got %#v", archive.History)
	}
}

func TestImportMergesDataAndConfig(t *testing.T) {
	cfg := newTestConfig(t)
	aliasSvc := &aliasServiceStub{}
	snippetSvc := &snippetServiceStub{}
	historySvc := &historyServiceStub{}
	service := NewService(cfg, aliasSvc, snippetSvc, historySvc)

	archive := Archive{
		Version: archiveVersion,
		Config: ConfigSnapshot{
			BaseDir:         filepath.Join(cfg.BaseDir, "..", "source-home"),
			DefaultShell:    "powershell",
			Theme:           "matrix",
			DatabasePath:    filepath.Join(cfg.BaseDir, "..", "source-home", "work.db"),
			ActiveProfile:   "work",
			SuggestionLimit: 12,
			Plugins: config.PluginSettings{
				Directory: filepath.Join(cfg.BaseDir, "..", "source-home", "plugins"),
			},
			Log: config.LogSettings{
				Level:    "info",
				FilePath: filepath.Join(cfg.BaseDir, "..", "source-home", "neoassist.log"),
			},
			Profiles: map[string]config.Profile{
				"work": {
					DefaultShell: "powershell",
					Theme:        "matrix",
					DatabasePath: filepath.Join(cfg.BaseDir, "..", "source-home", "work.db"),
				},
			},
		},
		Aliases:  []aliasapp.Record{{Name: "deploy", Command: "docker compose up -d"}},
		Snippets: []snippetapp.Record{{Name: "venv", Body: "python -m venv .venv"}},
		History:  []historyapp.Entry{{Command: "docker ps", Shell: "powershell", CreatedAt: time.Now().UTC()}},
	}

	summary, err := service.Import(context.Background(), archive, ImportOptions{
		IncludeConfig:  true,
		IncludeHistory: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	if summary.Aliases != 1 || len(aliasSvc.saved) != 1 {
		t.Fatalf("expected 1 imported alias, got summary=%d saved=%d", summary.Aliases, len(aliasSvc.saved))
	}
	if summary.Snippets != 1 || len(snippetSvc.saved) != 1 {
		t.Fatalf("expected 1 imported snippet, got summary=%d saved=%d", summary.Snippets, len(snippetSvc.saved))
	}
	if summary.History != 1 || len(historySvc.saved) != 1 {
		t.Fatalf("expected 1 imported history entry, got summary=%d saved=%d", summary.History, len(historySvc.saved))
	}
	if summary.Profiles != 1 {
		t.Fatalf("expected 1 imported profile, got %d", summary.Profiles)
	}
	if cfg.DefaultShell != "powershell" || cfg.ActiveProfile != "work" {
		t.Fatalf("expected config to switch to imported profile, got shell=%q profile=%q", cfg.DefaultShell, cfg.ActiveProfile)
	}
	if cfg.DatabasePath != filepath.Join(cfg.BaseDir, "work.db") {
		t.Fatalf("expected database path to update, got %q", cfg.DatabasePath)
	}
	if cfg.Plugins.Directory != filepath.Join(cfg.BaseDir, "plugins") {
		t.Fatalf("expected plugin directory to remap into the current home, got %q", cfg.Plugins.Directory)
	}
	if cfg.Log.FilePath != filepath.Join(cfg.BaseDir, "neoassist.log") {
		t.Fatalf("expected log file path to remap into the current home, got %q", cfg.Log.FilePath)
	}
	if _, err := os.Stat(cfg.ConfigPath); err != nil {
		t.Fatalf("expected config file to be written, got %v", err)
	}
}

func newTestConfig(t *testing.T) *config.Config {
	t.Helper()

	baseDir := t.TempDir()
	cfg := &config.Config{
		BaseDir:         baseDir,
		ConfigPath:      filepath.Join(baseDir, "config.json"),
		DefaultShell:    "bash",
		Theme:           "neo-sunrise",
		DatabasePath:    filepath.Join(baseDir, "neoassist.db"),
		ActiveProfile:   "default",
		SuggestionLimit: 8,
		Profiles: map[string]config.Profile{
			"default": {
				DefaultShell: "bash",
				Theme:        "neo-sunrise",
				DatabasePath: filepath.Join(baseDir, "neoassist.db"),
			},
		},
	}
	cfg.RefreshDefaults()
	return cfg
}
