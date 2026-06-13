package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"neoassist/internal/bootstrap"
	"neoassist/internal/logx"
	"neoassist/internal/ui/banner"
	"neoassist/internal/version"
)

func NewRootCmd() (*cobra.Command, func() error, error) {
	selectedConfig := preparseFlag(os.Args[1:], "config")
	selectedTheme := preparseFlag(os.Args[1:], "theme")
	selectedThemeMode := preparseFlag(os.Args[1:], "theme-mode")
	app, err := bootstrap.New(bootstrap.Options{
		ConfigPath: selectedConfig,
		Theme:      selectedTheme,
		ThemeMode:  selectedThemeMode,
	})
	if err != nil {
		return nil, nil, err
	}

	root := &cobra.Command{
		Use:   "neoassist",
		Short: "Smart cross-platform terminal assistant for developers",
		Long: stringsTrim(`
NeoAssist helps developers remember commands, explain terminal failures,
manage aliases and snippets, and automate repetitive shell workflows.

MVP commands:
  neoassist help "git merge conflict"
  neoassist explain logs.txt
  neoassist alias add deploy "docker compose up -d"
  neoassist alias run deploy
  neoassist snippet add install-python --body "python -m venv .venv"
  neoassist logs analyze app.log
  neoassist suggest "deploy docker stack"
  neoassist shell install --shell powershell
  neoassist profile list
  neoassist theme preview
  neoassist search docker
  neoassist doctor
  neoassist agent plan "check docker daemon"
  neoassist agent inspect "git reset --hard"
  neoassist agent loop "fix failing tests" --ai
  neoassist agent tool-loop "fix failing tests" --ai
  neoassist session list
  neoassist tui
  neoassist code map
  neoassist code diff
  neoassist code review
  neoassist code patch check changes.patch
  neoassist ai ask "why is Docker refusing connections?"
  neoassist plugin list
  neoassist voice status
  neoassist self-update
`),
		Version:       version.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}
	var verbose bool
	var logFile string
	var configFile string
	var theme string
	var themeMode string
	root.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose diagnostic logging")
	root.PersistentFlags().StringVar(&logFile, "log-file", "", "Override the configured log file path")
	root.PersistentFlags().StringVar(&configFile, "config", selectedConfig, "Path to the config.toml file for this invocation")
	root.PersistentFlags().StringVar(&theme, "theme", selectedTheme, "Theme override for this invocation")
	root.PersistentFlags().StringVar(&themeMode, "theme-mode", selectedThemeMode, "Theme mode override for this invocation: light or dark")
	root.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		level := app.Config.Log.Level
		if override := stringsTrim(os.Getenv("NEOASSIST_LOG_LEVEL")); override != "" {
			level = override
		}
		if verbose {
			level = "debug"
		}
		target := app.Config.Log.FilePath
		if override := stringsTrim(os.Getenv("NEOASSIST_LOG_FILE")); override != "" {
			target = override
		}
		if logFile != "" {
			target = logFile
		}
		return logx.Configure(level, target)
	}

	root.SetVersionTemplate(banner.String() + "\n")
	root.SetHelpCommand(newUsageCmd(root))
	root.AddCommand(
		newHelpCmd(app),
		newAgentCmd(app),
		newExplainCmd(app),
		newAliasCmd(app),
		newSnippetCmd(app),
		newHistoryCmd(app),
		newBackupCmd(app),
		newCompletionCmd(root),
		newLogsCmd(app),
		newSuggestCmd(app),
		newSessionCmd(app),
		newTUICmd(app),
		newShellCmd(app),
		newProfileCmd(app),
		newThemeCmd(app),
		newSearchCmd(app),
		newCodeCmd(app),
		newDoctorCmd(app),
		newAICmd(app),
		newConfigCmd(app),
		newPluginCmd(app),
		newVoiceCmd(app),
		newPlatformCmd(app),
		newSelfUpdateCmd(app),
	)

	return root, func() error { return app.Close() }, nil
}

func preparseFlag(args []string, name string) string {
	long := "--" + name
	prefix := long + "="
	for index, arg := range args {
		if arg == long && index+1 < len(args) {
			return stringsTrim(args[index+1])
		}
		if strings.HasPrefix(arg, prefix) {
			return stringsTrim(strings.TrimPrefix(arg, prefix))
		}
	}
	return ""
}

func newUsageCmd(root *cobra.Command) *cobra.Command {
	return &cobra.Command{
		Use:                "usage [command]",
		Short:              "Show CLI usage information",
		Hidden:             true,
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return root.Help()
			}

			target, _, err := root.Find(args)
			if err != nil {
				return err
			}
			if target == nil {
				return fmt.Errorf("unknown command %q", stringsTrimArgs(args))
			}
			return target.Help()
		},
	}
}
