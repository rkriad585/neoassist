package cli

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/huh"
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
				rows = append(rows, []string{theme.Name, theme.Mode, active, theme.Label, strings.Join(theme.Colors, " ")})
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Theme", "Mode", "Active", "Label", "Colors"}, rows))
			return nil
		},
	}

	previewCmd := &cobra.Command{
		Use:   "preview [name]",
		Short: "Preview the active theme or a named theme",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			themeName := app.Renderer.Theme().Name
			themeMode := app.Config.ActiveThemeMode()
			if len(args) == 1 {
				themeName = args[0]
			}
			if !ui.HasTheme(themeName) {
				return fmt.Errorf("unknown theme %q", themeName)
			}

			renderer := ui.NewRendererWithMode(themeName, themeMode)
			theme := renderer.Theme()
			fmt.Fprintln(cmd.OutOrStdout(), renderer.Card("Theme preview", renderer.KeyValue([][2]string{
				{"Theme", theme.Name},
				{"Label", theme.Label},
				{"Mode", theme.Mode},
				{"Colors", strings.Join(theme.Colors, " ")},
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

	var setInteractive bool
	setCmd := &cobra.Command{
		Use:   "set [name]",
		Short: "Set the active profile theme",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if setInteractive || len(args) == 0 {
				return setThemeInteractive(app, cmd)
			}
			if !ui.HasTheme(args[0]) {
				return fmt.Errorf("unknown theme %q", args[0])
			}
			if err := app.ProfileService.Save(app.Config.ActiveProfile, profile.UpdateInput{Theme: args[0]}); err != nil {
				return err
			}
			app.Renderer = ui.NewRendererWithMode(app.Config.ActiveTheme(), app.Config.ActiveThemeMode())
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Theme for profile %q set to %q.", app.Config.ActiveProfile, args[0])))
			return nil
		},
	}
	setCmd.Flags().BoolVarP(&setInteractive, "interactive", "i", false, "Choose theme interactively")

	modeCmd := &cobra.Command{
		Use:   "mode <light|dark>",
		Short: "Set the active profile theme mode",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			mode := ui.NormalizeThemeMode(args[0])
			if err := app.ProfileService.Save(app.Config.ActiveProfile, profile.UpdateInput{ThemeMode: mode}); err != nil {
				return err
			}
			app.Renderer = ui.NewRendererWithMode(app.Config.ActiveTheme(), app.Config.ActiveThemeMode())
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Theme mode for profile %q set to %q.", app.Config.ActiveProfile, mode)))
			return nil
		},
	}

	command.AddCommand(listCmd, previewCmd, setCmd, modeCmd)
	return command
}

func setThemeInteractive(app *bootstrap.App, cmd *cobra.Command) error {
	themes := ui.Themes()
	type themeOption struct {
		name  string
		label string
		mode  string
	}
	options := make([]themeOption, 0, len(themes))
	opts := make([]huh.Option[string], 0, len(themes))
	for _, t := range themes {
		options = append(options, themeOption{name: t.Name, label: t.Label, mode: t.Mode})
		swatch := ui.Colorize("  ", t.Colors[0])
		opts = append(opts, huh.NewOption(fmt.Sprintf("%s %s (%s)", swatch, t.Label, t.Mode), t.Name))
	}

	var selected string
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Choose a theme").
				Description("Preview colors are shown beside each theme name.").
				Options(opts...).
				Value(&selected),
		),
	)
	if err := form.Run(); err != nil {
		return err
	}

	if err := app.ProfileService.Save(app.Config.ActiveProfile, profile.UpdateInput{Theme: selected}); err != nil {
		return err
	}
	app.Renderer = ui.NewRendererWithMode(app.Config.ActiveTheme(), app.Config.ActiveThemeMode())
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Theme for profile %q set to %q.", app.Config.ActiveProfile, selected)))
	return nil
}
