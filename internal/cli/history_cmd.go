package cli

import (
	"context"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"neoassist/internal/bootstrap"
)

func newHistoryCmd(app *bootstrap.App) *cobra.Command {
	command := &cobra.Command{
		Use:   "history",
		Short: "Store and search useful terminal commands",
	}

	var exitCode int
	var shell string
	var note string

	addCmd := &cobra.Command{
		Use:   "add <command>",
		Short: "Record a command in NeoAssist history",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			activeShell := shell
			if activeShell == "" {
				activeShell = app.Platform.Shell
			}

			if err := app.HistoryService.Record(context.Background(), stringsTrimArgs(args), activeShell, exitCode, note); err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success("Saved history entry."))
			return nil
		},
	}
	addCmd.Flags().IntVar(&exitCode, "exit-code", 0, "Command exit code")
	addCmd.Flags().StringVar(&shell, "shell", "", "Shell name override")
	addCmd.Flags().StringVar(&note, "note", "", "Optional note")

	var listLimit int
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List recent command history",
		RunE: func(cmd *cobra.Command, args []string) error {
			entries, err := app.HistoryService.List(context.Background(), listLimit)
			if err != nil {
				return err
			}
			if len(entries) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("No command history recorded yet."))
				return nil
			}

			rows := make([][]string, 0, len(entries))
			for _, entry := range entries {
				rows = append(rows, []string{
					entry.CreatedAt.Format("2006-01-02 15:04"),
					entry.Command,
					entry.Shell,
					strconv.Itoa(entry.ExitCode),
					entry.Note,
				})
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Time", "Command", "Shell", "Exit", "Note"}, rows))
			return nil
		},
	}
	listCmd.Flags().IntVar(&listLimit, "limit", 20, "Maximum number of history entries to show")

	var searchLimit int
	searchCmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search recorded command history",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			entries, err := app.HistoryService.Search(context.Background(), stringsTrimArgs(args), searchLimit)
			if err != nil {
				return err
			}
			if len(entries) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("No history matches found."))
				return nil
			}

			rows := make([][]string, 0, len(entries))
			for _, entry := range entries {
				rows = append(rows, []string{
					entry.CreatedAt.Format("2006-01-02 15:04"),
					entry.Command,
					entry.Shell,
					strconv.Itoa(entry.ExitCode),
					entry.Note,
				})
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Time", "Command", "Shell", "Exit", "Note"}, rows))
			return nil
		},
	}
	searchCmd.Flags().IntVar(&searchLimit, "limit", 20, "Maximum number of history matches to show")

	command.AddCommand(addCmd, listCmd, searchCmd)
	return command
}
