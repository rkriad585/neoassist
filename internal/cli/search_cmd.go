package cli

import (
	"context"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"neoassist/internal/app/search"
	"neoassist/internal/bootstrap"
)

func newSearchCmd(app *bootstrap.App) *cobra.Command {
	var kind string
	var limit int

	command := &cobra.Command{
		Use:   "search <query>",
		Short: "Search aliases, snippets, history, and built-in help from one command",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			selectedKind := search.Kind(kind)
			if selectedKind == "" {
				selectedKind = search.KindAll
			}
			switch selectedKind {
			case search.KindAll, search.KindAlias, search.KindSnippet, search.KindHistory, search.KindHelp:
			default:
				return fmt.Errorf("unsupported kind %q", kind)
			}

			results, err := app.SearchService.Find(context.Background(), stringsTrimArgs(args), selectedKind, limit)
			if err != nil {
				return err
			}
			if len(results) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("No results found."))
				return nil
			}

			rows := make([][]string, 0, len(results))
			for _, result := range results {
				meta := result.Summary
				if result.Kind == search.KindHistory && !result.CreatedAt.IsZero() {
					meta = result.CreatedAt.Format("2006-01-02 15:04")
				}
				if meta == "" {
					meta = result.Preview
				}
				rows = append(rows, []string{
					string(result.Kind),
					result.Name,
					result.Preview,
					meta,
					strconv.Itoa(result.Score),
				})
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Search results", app.Renderer.KeyValue([][2]string{
				{"Query", stringsTrimArgs(args)},
				{"Kind", string(selectedKind)},
				{"Results", strconv.Itoa(len(results))},
			})))
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Kind", "Name", "Preview", "Meta", "Score"}, rows))
			return nil
		},
	}

	command.Flags().StringVar(&kind, "kind", "all", "Result kind: all, alias, snippet, history, or help")
	command.Flags().IntVar(&limit, "limit", 12, "Maximum number of results to return")
	return command
}
