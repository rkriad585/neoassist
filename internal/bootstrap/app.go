package bootstrap

import (
	"os"
	"strings"

	"neoassist/internal/app/agent"
	"neoassist/internal/app/ai"
	"neoassist/internal/app/alias"
	"neoassist/internal/app/backup"
	"neoassist/internal/app/code"
	"neoassist/internal/app/doctor"
	"neoassist/internal/app/explain"
	"neoassist/internal/app/help"
	"neoassist/internal/app/history"
	"neoassist/internal/app/logs"
	"neoassist/internal/app/plugin"
	"neoassist/internal/app/profile"
	"neoassist/internal/app/search"
	"neoassist/internal/app/session"
	"neoassist/internal/app/shell"
	"neoassist/internal/app/snippet"
	"neoassist/internal/app/suggest"
	"neoassist/internal/app/voice"
	"neoassist/internal/config"
	"neoassist/internal/logx"
	"neoassist/internal/platform"
	"neoassist/internal/storage/sqlite"
	"neoassist/internal/ui"
)

type App struct {
	Config         *config.Config
	Platform       platform.Info
	Renderer       *ui.Renderer
	Store          *sqlite.Store
	AgentService   *agent.Service
	SessionService *session.Service
	CodeService    *code.Service
	AliasService   *alias.Service
	SnippetService *snippet.Service
	HistoryService *history.Service
	HelpService    *help.Service
	ExplainService *explain.Service
	LogService     *logs.Service
	SuggestService *suggest.Service
	SearchService  *search.Service
	DoctorService  *doctor.Service
	BackupService  *backup.Service
	PluginService  *plugin.Service
	ProfileService *profile.Service
	ShellService   *shell.Service
	AIService      *ai.Service
	VoiceService   *voice.Service
}

type Options struct {
	ConfigPath string
	Theme      string
	ThemeMode  string
}

func New(options Options) (*App, error) {
	cfg, err := config.LoadWithPath(options.ConfigPath)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(options.Theme) != "" {
		cfg.Theme = strings.TrimSpace(options.Theme)
		cfg.Profiles[cfg.ActiveProfile] = cfg.ActiveProfileConfig()
		profile := cfg.Profiles[cfg.ActiveProfile]
		profile.Theme = cfg.Theme
		cfg.Profiles[cfg.ActiveProfile] = profile
	}
	if strings.TrimSpace(options.ThemeMode) != "" {
		cfg.ThemeMode = strings.TrimSpace(options.ThemeMode)
		cfg.Profiles[cfg.ActiveProfile] = cfg.ActiveProfileConfig()
		profile := cfg.Profiles[cfg.ActiveProfile]
		profile.ThemeMode = cfg.ThemeMode
		cfg.Profiles[cfg.ActiveProfile] = profile
	}
	cfg.RefreshDefaults()
	logLevel := cfg.Log.Level
	if override := strings.TrimSpace(os.Getenv("NEOASSIST_LOG_LEVEL")); override != "" {
		logLevel = override
	}
	logPath := cfg.Log.FilePath
	if override := strings.TrimSpace(os.Getenv("NEOASSIST_LOG_FILE")); override != "" {
		logPath = override
	}
	if err := logx.Configure(logLevel, logPath); err != nil {
		return nil, err
	}

	store, err := sqlite.Open(cfg.ActiveDatabase())
	if err != nil {
		return nil, err
	}

	renderer := ui.NewRendererWithMode(cfg.ActiveTheme(), cfg.ActiveThemeMode())
	info := platform.Detect(cfg.Shell(), cfg.BaseDir, cfg.ConfigPath, cfg.ActiveDatabase())
	runner := platform.NewShellRunner(cfg.Shell())
	historyRepository := sqlite.NewHistoryRepository(store.DB())
	historyService := history.NewService(historyRepository)
	sessionService := session.NewService(sqlite.NewSessionRepository(store.DB()))
	explainService := explain.NewService()
	aliasService := alias.NewService(sqlite.NewAliasRepository(store.DB()), runner, historyService)
	snippetService := snippet.NewService(sqlite.NewSnippetRepository(store.DB()), runner, historyService)
	helpService := help.NewService(cfg.Shell(), aliasService, snippetService, platform.NewCommandInspector(cfg.Shell()))
	shellService := shell.NewService()
	aiService := ai.NewService(cfg.ActiveAI())
	suggestService := suggest.NewService(aliasService, snippetService, historyService)
	searchService := search.NewService(aliasService, snippetService, historyService, helpService)
	pluginService := plugin.NewService(cfg.Plugins.Directory)
	doctorService := doctor.NewService(cfg, info, shellService, pluginService, aiService, store.DB())
	backupService := backup.NewService(cfg, aliasService, snippetService, historyService)
	codeService := code.NewService("", aiService)
	agentService := agent.NewService(
		sqlite.NewAgentRunRepository(store.DB()),
		aliasService,
		snippetService,
		suggestService,
		platform.NewCommandInspector(cfg.Shell()),
		explainService,
		runner,
		aiService,
		historyService,
		sessionService,
		cfg.SuggestionLimit,
	)

	return &App{
		Config:         cfg,
		Platform:       info,
		Renderer:       renderer,
		Store:          store,
		AgentService:   agentService,
		SessionService: sessionService,
		CodeService:    codeService,
		AliasService:   aliasService,
		SnippetService: snippetService,
		HistoryService: historyService,
		HelpService:    helpService,
		ExplainService: explainService,
		LogService:     logs.NewService(explainService),
		SuggestService: suggestService,
		SearchService:  searchService,
		DoctorService:  doctorService,
		BackupService:  backupService,
		PluginService:  pluginService,
		ProfileService: profile.NewService(cfg),
		ShellService:   shellService,
		AIService:      aiService,
		VoiceService:   voice.NewService(cfg.Voice),
	}, nil
}

func (a *App) Close() error {
	defer func() { _ = logx.Close() }()
	if a == nil || a.Store == nil {
		return nil
	}
	return a.Store.Close()
}
