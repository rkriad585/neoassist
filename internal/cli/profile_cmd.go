package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"neoassist/internal/app/profile"
	"neoassist/internal/bootstrap"
	"neoassist/internal/ui"
)

func newProfileCmd(app *bootstrap.App) *cobra.Command {
	command := &cobra.Command{
		Use:   "profile",
		Short: "Manage NeoAssist config profiles",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List available profiles",
		RunE: func(cmd *cobra.Command, args []string) error {
			items := app.ProfileService.List()
			if len(items) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("No profiles configured."))
				return nil
			}
			rows := make([][]string, 0, len(items))
			for _, item := range items {
				active := ""
				if item.Active {
					active = "yes"
				}
				rows = append(rows, []string{item.Name, active, item.Shell, item.Theme, item.ThemeMode, item.Provider, item.Model, item.Database})
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Name", "Active", "Shell", "Theme", "Mode", "Provider", "Model", "Database"}, rows))
			return nil
		},
	}

	showCmd := &cobra.Command{
		Use:   "show [name]",
		Short: "Show the active profile or a named profile",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := "active"
			if len(args) == 1 {
				name = args[0]
			}
			item, err := app.ProfileService.Show(name)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Profile", app.Renderer.KeyValue([][2]string{
				{"Name", item.Name},
				{"Active", fmt.Sprintf("%v", item.Active)},
				{"Shell", item.Shell},
				{"Theme", item.Theme},
				{"Theme mode", item.ThemeMode},
				{"Database", item.Database},
				{"Provider", item.Provider},
				{"Model", item.Model},
				{"API key env", item.APIKeyEnv},
			})))
			return nil
		},
	}

	newProfileCommand := func(use, short string, save func(name string, input profile.UpdateInput) error) *cobra.Command {
		var input profile.UpdateInput
		cmd := &cobra.Command{
			Use:   use,
			Short: short,
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := save(args[0], input); err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Saved profile %q.", args[0])))
				return nil
			},
		}
		cmd.Flags().StringVar(&input.DefaultShell, "shell", "", "Default shell for the profile")
		cmd.Flags().StringVar(&input.Theme, "theme", "", "Theme name")
		cmd.Flags().StringVar(&input.ThemeMode, "theme-mode", "", "Theme mode: light or dark")
		cmd.Flags().StringVar(&input.DatabasePath, "database", "", "SQLite database path")
		cmd.Flags().StringVar(&input.Provider, "provider", "", "AI provider: gemini, openai, or ollama")
		cmd.Flags().StringVar(&input.Model, "model", "", "AI model")
		cmd.Flags().StringVar(&input.BaseURL, "base-url", "", "AI provider base URL")
		cmd.Flags().StringVar(&input.APIKeyEnv, "api-key-env", "", "Environment variable name for the provider API key")
		cmd.Flags().StringVar(&input.SystemPrompt, "system-prompt", "", "Profile-specific AI system prompt")
		cmd.Flags().Float64Var(&input.Temperature, "temperature", 0, "Sampling temperature override")
		cmd.Flags().IntVar(&input.MaxOutputTokens, "max-output-tokens", 0, "Maximum output tokens")
		cmd.Flags().IntVar(&input.TimeoutSeconds, "timeout", 0, "AI request timeout in seconds")
		return cmd
	}

	addCmd := newProfileCommand("add <name>", "Create a profile", app.ProfileService.Save)
	updateCmd := newProfileCommand("update <name>", "Update a profile", app.ProfileService.Save)

	useCmd := &cobra.Command{
		Use:   "use <name>",
		Short: "Switch the active profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.ProfileService.Use(args[0]); err != nil {
				return err
			}
			app.Renderer = ui.NewRendererWithMode(app.Config.ActiveTheme(), app.Config.ActiveThemeMode())
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Active profile set to %q.", args[0])))
			return nil
		},
	}

	removeCmd := &cobra.Command{
		Use:     "remove <name>",
		Aliases: []string{"delete", "rm"},
		Short:   "Delete a profile",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.ProfileService.Delete(args[0]); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Removed profile %q.", args[0])))
			return nil
		},
	}

	command.AddCommand(listCmd, showCmd, addCmd, updateCmd, useCmd, removeCmd)
	return command
}
