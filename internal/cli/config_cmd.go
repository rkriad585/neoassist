package cli

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"neoassist/internal/app/profile"
	"neoassist/internal/bootstrap"
	"neoassist/internal/config"
	"neoassist/internal/ui"
)

func newConfigCmd(app *bootstrap.App) *cobra.Command {
	command := &cobra.Command{
		Use:   "config",
		Short: "Show NeoAssist configuration paths and active settings",
	}

	showCmd := &cobra.Command{
		Use:   "show",
		Short: "Show the active global configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Configuration", app.Renderer.KeyValue([][2]string{
				{"Config file", app.Config.ConfigPath},
				{"Config dir", app.Config.BaseDir},
				{"Output dir", config.OutputDir()},
				{"Active profile", app.Config.ActiveProfile},
				{"Shell", app.Config.Shell()},
				{"Theme", app.Config.ActiveTheme()},
				{"Theme mode", app.Config.ActiveThemeMode()},
				{"Database", app.Config.ActiveDatabase()},
				{"Log file", app.Config.Log.FilePath},
				{"AI provider", app.Config.ActiveAI().Provider},
				{"AI model", app.Config.ActiveAI().Model},
			})))
			return nil
		},
	}

	pathCmd := &cobra.Command{
		Use:   "path [name]",
		Short: "Print the config file path or a named config file path",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Config.ConfigPath)
				return nil
			}
			fmt.Fprintln(cmd.OutOrStdout(), filepath.Join(app.Config.BaseDir, filepath.Base(args[0])))
			return nil
		},
	}

	dirCmd := &cobra.Command{
		Use:   "dir",
		Short: "Print the active config directory",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintln(cmd.OutOrStdout(), app.Config.BaseDir)
			return nil
		},
	}

	outputDirCmd := &cobra.Command{
		Use:   "output-dir",
		Short: "Print the default user output directory",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintln(cmd.OutOrStdout(), config.OutputDir())
			return nil
		},
	}

	var themeMode string
	themeCmd := &cobra.Command{
		Use:   "theme [name]",
		Short: "Show or persist the active profile theme",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 && strings.TrimSpace(themeMode) == "" {
				theme := app.Renderer.Theme()
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Theme config", app.Renderer.KeyValue([][2]string{
					{"Theme", theme.Name},
					{"Label", theme.Label},
					{"Mode", app.Config.ActiveThemeMode()},
					{"Colors", strings.Join(theme.Colors, " ")},
					{"Config", app.Config.ConfigPath},
				})))
				return nil
			}
			update := profileUpdateTheme{}
			if len(args) == 1 {
				if !ui.HasTheme(args[0]) {
					return fmt.Errorf("unknown theme %q", args[0])
				}
				update.theme = args[0]
			}
			if strings.TrimSpace(themeMode) != "" {
				update.mode = ui.NormalizeThemeMode(themeMode)
			}
			if err := update.apply(app); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Theme config updated: %s/%s.", app.Config.ActiveTheme(), app.Config.ActiveThemeMode())))
			return nil
		},
	}
	themeCmd.Flags().StringVar(&themeMode, "mode", "", "Persist theme mode: light or dark")

	command.AddCommand(showCmd, pathCmd, dirCmd, outputDirCmd, themeCmd)
	return command
}

type profileUpdateTheme struct {
	theme string
	mode  string
}

func (u profileUpdateTheme) apply(app *bootstrap.App) error {
	input := profile.UpdateInput{}
	if u.theme != "" {
		input.Theme = u.theme
	}
	if u.mode != "" {
		input.ThemeMode = u.mode
	}
	if err := app.ProfileService.Save(app.Config.ActiveProfile, input); err != nil {
		return err
	}
	app.Renderer = ui.NewRendererWithMode(app.Config.ActiveTheme(), app.Config.ActiveThemeMode())
	return nil
}
