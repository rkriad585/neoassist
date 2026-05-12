package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"neoassist/internal/bootstrap"
)

func newAliasCmd(app *bootstrap.App) *cobra.Command {
	command := &cobra.Command{
		Use:   "alias",
		Short: "Manage reusable command aliases",
	}

	var description string
	addCmd := &cobra.Command{
		Use:   "add <name> <command>",
		Short: "Create or update an alias",
		Args:  cobra.MinimumNArgs(2),
		Example: `  neoassist alias add deploy "docker compose up -d"
  neoassist alias add test "go test ./..." --description "Run the full test suite"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			commandText := stringsTrim(strings.Join(args[1:], " "))
			if err := app.AliasService.Add(context.Background(), name, commandText, description); err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Saved alias %q.", name)))
			return nil
		},
	}
	addCmd.Flags().StringVarP(&description, "description", "d", "", "Optional alias description")

	showCmd := &cobra.Command{
		Use:     "show <name>",
		Aliases: []string{"get"},
		Short:   "Show a saved alias",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			record, err := app.AliasService.Get(context.Background(), args[0])
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Alias", app.Renderer.KeyValue([][2]string{
				{"Name", record.Name},
				{"Shell", app.Platform.Shell},
				{"Description", record.Description},
				{"Command", record.Command},
			})))
			return nil
		},
	}

	var printOnly bool
	var runTimeout time.Duration
	runCmd := &cobra.Command{
		Use:     "run <name> [args...]",
		Short:   "Execute an alias using the configured shell",
		Args:    cobra.MinimumNArgs(1),
		Example: `  neoassist alias run deploy`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := timedContext(runTimeout)
			defer cancel()
			record, resolved, err := app.AliasService.Resolve(ctx, args[0], args[1:])
			if err != nil {
				return err
			}
			if printOnly {
				fmt.Fprintln(cmd.OutOrStdout(), resolved)
				return nil
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Running alias", app.Renderer.KeyValue([][2]string{
				{"Name", record.Name},
				{"Shell", app.Platform.Shell},
				{"Command", resolved},
			})))

			_, _, exitCode, err := app.AliasService.Run(ctx, args[0], args[1:])
			if err != nil {
				return fmt.Errorf("alias %q failed with exit code %d: %w", args[0], exitCode, err)
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Alias %q completed successfully.", args[0])))
			return nil
		},
	}
	runCmd.Flags().BoolVar(&printOnly, "print-only", false, "Print the resolved alias command without executing it")
	runCmd.Flags().DurationVar(&runTimeout, "timeout", 0, "Abort execution if the alias runs longer than this duration")

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List configured aliases",
		RunE: func(cmd *cobra.Command, args []string) error {
			records, err := app.AliasService.List(context.Background())
			if err != nil {
				return err
			}
			if len(records) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("No aliases configured yet."))
				return nil
			}

			rows := make([][]string, 0, len(records))
			for _, record := range records {
				rows = append(rows, []string{record.Name, record.Command, record.Description})
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Aliases"))
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Name", "Command", "Description"}, rows))
			return nil
		},
	}

	searchCmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search aliases by name, command, or description",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			records, err := app.AliasService.Search(context.Background(), stringsTrimArgs(args))
			if err != nil {
				return err
			}
			if len(records) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("No alias matches found."))
				return nil
			}

			rows := make([][]string, 0, len(records))
			for _, record := range records {
				rows = append(rows, []string{record.Name, record.Command, record.Description})
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Name", "Command", "Description"}, rows))
			return nil
		},
	}

	removeCmd := &cobra.Command{
		Use:     "remove <name>",
		Aliases: []string{"delete", "rm"},
		Short:   "Delete an alias",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.AliasService.Delete(context.Background(), args[0]); err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Removed alias %q.", args[0])))
			return nil
		},
	}

	command.AddCommand(addCmd, showCmd, runCmd, listCmd, searchCmd, removeCmd)
	return command
}
