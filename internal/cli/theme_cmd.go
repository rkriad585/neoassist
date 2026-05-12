package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"neoassist/internal/app/profile"
	"neoassist/internal/bootstrap"
	"neoassist/internal/ui"
)

func newThemeCmd(app *bootstrap.App) *cobra.Command {
	command := &cobra.Command{
		Use:   "theme",
		Short: "Manage NeoAssist terminal themes",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List available terminal themes",
		RunE: func(cmd *cobra.Command, args []string) error {
			themes := ui.Themes()
			rows := make([][]string, 0, len(themes))
			for _, theme := range themes {
				active := ""
				if theme.Name == app.Renderer.Theme().Name {
					active = "yes"
				}
				rows = append(rows, []string{theme.Name, active, theme.Description})
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Theme", "Active", "Description"}, rows))
			return nil
		},
	}

	previewCmd := &cobra.Command{
		Use:   "preview [name]",
		Short: "Preview the active theme or a named theme",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			themeName := app.Renderer.Theme().Name
			if len(args) == 1 {
				themeName = args[0]
			}
			if !ui.HasTheme(themeName) {
				return fmt.Errorf("unknown theme %q", themeName)
			}

			renderer := ui.NewRenderer(themeName)
			theme := renderer.Theme()
			fmt.Fprintln(cmd.OutOrStdout(), renderer.Card("Theme preview", renderer.KeyValue([][2]string{
				{"Theme", theme.Name},
				{"Description", theme.Description},
				{"Profile", app.Config.ActiveProfile},
			})))
			fmt.Fprintln(cmd.OutOrStdout(), renderer.Section("Sample bullets"))
			fmt.Fprintln(cmd.OutOrStdout(), renderer.Bullets([]string{
				"Command guidance stays readable with strong section contrast.",
				"Warnings and failures retain theme-specific coloring.",
				"Tables use the same palette so long outputs remain scan-friendly.",
			}))
			fmt.Fprintln(cmd.OutOrStdout(), renderer.Section("Sample table"))
			fmt.Fprintln(cmd.OutOrStdout(), renderer.Table([]string{"Status", "Command", "Note"}, [][]string{
				{renderer.Success("OK"), "neoassist search docker", "Unified search output"},
				{renderer.Warning("WARN"), "neoassist doctor", "Local environment warning"},
				{renderer.Error("FAIL"), "neoassist alias run deploy", "Simulated command failure"},
			}))
			return nil
		},
	}

	setCmd := &cobra.Command{
		Use:   "set <name>",
		Short: "Set the active profile theme",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !ui.HasTheme(args[0]) {
				return fmt.Errorf("unknown theme %q", args[0])
			}
			if err := app.ProfileService.Save(app.Config.ActiveProfile, profile.UpdateInput{Theme: args[0]}); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Theme for profile %q set to %q. New NeoAssist invocations will use it immediately.", app.Config.ActiveProfile, args[0])))
			return nil
		},
	}

	command.AddCommand(listCmd, previewCmd, setCmd)
	return command
}
