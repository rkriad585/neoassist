package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"neoassist/internal/bootstrap"
)

func newPlatformCmd(app *bootstrap.App) *cobra.Command {
	return &cobra.Command{
		Use:   "platform",
		Short: "Show OS, shell, and NeoAssist environment details",
		RunE: func(cmd *cobra.Command, args []string) error {
			rows := [][2]string{
				{"OS", app.Platform.OS},
				{"Architecture", app.Platform.Arch},
				{"Shell", app.Platform.Shell},
				{"Active profile", app.Config.ActiveProfile},
				{"Config", app.Platform.ConfigPath},
				{"Database", app.Platform.Database},
				{"Theme", app.Config.ActiveTheme()},
				{"Theme mode", app.Config.ActiveThemeMode()},
				{"Log level", app.Config.Log.Level},
				{"Log file", app.Config.Log.FilePath},
				{"Plugins", app.Config.Plugins.Directory},
				{"Voice transcriber", firstNonEmpty(app.Config.Voice.TranscriberCommand, "not configured")},
				{"AI provider", app.Config.ActiveAI().Provider},
				{"AI model", app.Config.ActiveAI().Model},
				{"Home", app.Platform.BaseDir},
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Platform", app.Renderer.KeyValue(rows)))
			return nil
		},
	}
}
