package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"neoassist/internal/bootstrap"
)

func newPluginCmd(app *bootstrap.App) *cobra.Command {
	command := &cobra.Command{
		Use:   "plugin",
		Short: "Manage NeoAssist plugins",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List installed plugins",
		RunE: func(cmd *cobra.Command, args []string) error {
			items, err := app.PluginService.List()
			if err != nil {
				return err
			}
			if len(items) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("No plugins installed."))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Muted("Plugin directory: "+app.PluginService.Directory()))
				return nil
			}

			rows := make([][]string, 0, len(items))
			for _, item := range items {
				rows = append(rows, []string{item.ID, item.Name, item.Version, item.Executable})
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Plugins", app.Renderer.Table([]string{"ID", "Name", "Version", "Executable"}, rows)))
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Muted("Plugin directory: "+app.PluginService.Directory()))
			return nil
		},
	}

	showCmd := &cobra.Command{
		Use:   "show <id>",
		Short: "Show plugin manifest details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := app.PluginService.Show(args[0])
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Plugin", app.Renderer.KeyValue([][2]string{
				{"ID", manifest.ID},
				{"Name", manifest.Name},
				{"Version", manifest.Version},
				{"Executable", manifest.Executable},
				{"Working dir", manifest.WorkingDir},
				{"Timeout", fmt.Sprintf("%ds", manifest.TimeoutSeconds)},
			})))
			if manifest.Description != "" {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Description"))
				fmt.Fprintln(cmd.OutOrStdout(), manifest.Description)
			}
			return nil
		},
	}

	validateCmd := &cobra.Command{
		Use:   "validate <path>",
		Short: "Validate a plugin manifest or plugin directory",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := app.PluginService.Validate(args[0])
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Plugin %q is valid.", manifest.ID)))
			return nil
		},
	}

	var overwrite bool
	installCmd := &cobra.Command{
		Use:   "install <path>",
		Short: "Install a plugin directory or manifest into NeoAssist's plugin directory",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest, err := app.PluginService.Install(args[0], overwrite)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Installed plugin %q.", manifest.ID)))
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Muted("Plugin directory: "+app.PluginService.Directory()))
			return nil
		},
	}
	installCmd.Flags().BoolVar(&overwrite, "force", false, "Replace an existing installed plugin with the same id")

	removeCmd := &cobra.Command{
		Use:     "remove <id>",
		Aliases: []string{"delete", "rm"},
		Short:   "Remove an installed plugin",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.PluginService.Delete(args[0]); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Removed plugin %q.", args[0])))
			return nil
		},
	}

	var runTimeout time.Duration
	runCmd := &cobra.Command{
		Use:   "run <id> [args...]",
		Short: "Run an installed plugin",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := timedContext(runTimeout)
			defer cancel()
			result, err := app.PluginService.Run(ctx, args[0], args[1:], cmd.OutOrStdout(), cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.ErrOrStderr(), app.Renderer.Success(fmt.Sprintf("Plugin %q finished in %s.", result.ID, result.Duration.Round(10*time.Millisecond))))
			return nil
		},
	}
	runCmd.Flags().DurationVar(&runTimeout, "timeout", 0, "Abort plugin execution if it runs longer than this duration")

	dirCmd := &cobra.Command{
		Use:   "dir",
		Short: "Show the plugin install directory",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Plugin directory", app.PluginService.Directory()))
			return nil
		},
	}

	command.AddCommand(listCmd, showCmd, validateCmd, installCmd, removeCmd, runCmd, dirCmd)
	return command
}
