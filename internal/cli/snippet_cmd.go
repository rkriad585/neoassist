package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"neoassist/internal/bootstrap"
)

func newSnippetCmd(app *bootstrap.App) *cobra.Command {
	command := &cobra.Command{
		Use:   "snippet",
		Short: "Manage reusable command snippets",
	}

	var description string
	var tags string
	var body string

	addCmd := &cobra.Command{
		Use:   "add <name> [body]",
		Short: "Create or update a snippet",
		Args:  cobra.MinimumNArgs(1),
		Example: `  neoassist snippet add install-python --body "python -m venv .venv"
  neoassist snippet add docker-cleanup "docker system prune -f" --tags docker,cleanup`,
		RunE: func(cmd *cobra.Command, args []string) error {
			snippetBody := body
			if snippetBody == "" && len(args) > 1 {
				snippetBody = stringsTrim(strings.Join(args[1:], " "))
			}
			if snippetBody == "" {
				readBody, err := readSnippetBody(cmd.OutOrStdout())
				if err != nil {
					return err
				}
				snippetBody = readBody
			}

			if err := app.SnippetService.Add(context.Background(), args[0], snippetBody, description, tags); err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Saved snippet %q.", args[0])))
			return nil
		},
	}
	addCmd.Flags().StringVar(&body, "body", "", "Snippet body")
	addCmd.Flags().StringVarP(&description, "description", "d", "", "Optional snippet description")
	addCmd.Flags().StringVar(&tags, "tags", "", "Comma-separated tags")

	showCmd := &cobra.Command{
		Use:     "show <name>",
		Aliases: []string{"get"},
		Short:   "Show a snippet body",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			record, err := app.SnippetService.Get(context.Background(), args[0])
			if err != nil {
				return err
			}

			body := app.Renderer.KeyValue([][2]string{
				{"Name", record.Name},
				{"Description", record.Description},
				{"Tags", record.Tags},
			}) + "\n\n" + record.Body

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Snippet", body))
			return nil
		},
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List saved snippets",
		RunE: func(cmd *cobra.Command, args []string) error {
			records, err := app.SnippetService.List(context.Background())
			if err != nil {
				return err
			}
			if len(records) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("No snippets configured yet."))
				return nil
			}

			rows := make([][]string, 0, len(records))
			for _, record := range records {
				rows = append(rows, []string{record.Name, record.Tags, record.Description})
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Snippets"))
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Name", "Tags", "Description"}, rows))
			return nil
		},
	}

	searchCmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search snippets by name, description, tags, or body",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			records, err := app.SnippetService.Search(context.Background(), stringsTrimArgs(args))
			if err != nil {
				return err
			}
			if len(records) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("No snippet matches found."))
				return nil
			}

			rows := make([][]string, 0, len(records))
			for _, record := range records {
				rows = append(rows, []string{record.Name, record.Tags, record.Description})
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Name", "Tags", "Description"}, rows))
			return nil
		},
	}

	removeCmd := &cobra.Command{
		Use:     "remove <name>",
		Aliases: []string{"delete", "rm"},
		Short:   "Delete a snippet",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.SnippetService.Delete(context.Background(), args[0]); err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Removed snippet %q.", args[0])))
			return nil
		},
	}

	var printOnly bool
	var runTimeout time.Duration
	runCmd := &cobra.Command{
		Use:   "run <name> [args...]",
		Short: "Execute a saved snippet using the configured shell",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := timedContext(runTimeout)
			defer cancel()
			record, resolved, err := app.SnippetService.Resolve(ctx, args[0], args[1:])
			if err != nil {
				return err
			}
			if printOnly {
				fmt.Fprintln(cmd.OutOrStdout(), resolved)
				return nil
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Running snippet", app.Renderer.KeyValue([][2]string{
				{"Name", record.Name},
				{"Shell", app.Platform.Shell},
				{"Tags", record.Tags},
				{"Command", resolved},
			})))

			_, _, exitCode, err := app.SnippetService.Run(ctx, args[0], args[1:])
			if err != nil {
				return fmt.Errorf("snippet %q failed with exit code %d: %w", args[0], exitCode, err)
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Snippet %q completed successfully.", args[0])))
			return nil
		},
	}
	runCmd.Flags().BoolVar(&printOnly, "print-only", false, "Print the resolved snippet command without executing it")
	runCmd.Flags().DurationVar(&runTimeout, "timeout", 0, "Abort execution if the snippet runs longer than this duration")

	command.AddCommand(addCmd, showCmd, listCmd, searchCmd, runCmd, removeCmd)
	return command
}
