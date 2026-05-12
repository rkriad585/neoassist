package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"neoassist/internal/bootstrap"
)

func newSuggestCmd(app *bootstrap.App) *cobra.Command {
	var useAI bool

	command := &cobra.Command{
		Use:   "suggest <query>",
		Short: "Suggest aliases, snippets, and recent commands for a goal or partial query",
		Args:  cobra.MinimumNArgs(1),
		Example: `  neoassist suggest "deploy docker stack"
  neoassist suggest "python virtualenv" --ai`,
		RunE: func(cmd *cobra.Command, args []string) error {
			query := stringsTrimArgs(args)
			items, err := app.SuggestService.Suggest(context.Background(), query, app.Config.SuggestionLimit)
			if err != nil {
				return err
			}
			if len(items) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("No suggestions matched the current query."))
				return nil
			}

			rows := make([][]string, 0, len(items))
			for _, item := range items {
				rows = append(rows, []string{item.Type, item.Name, item.Command, item.Reason})
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Suggestions"))
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Type", "Name", "Command", "Reason"}, rows))

			if useAI {
				ctx, cancel := aiContextFor(app)
				defer cancel()
				aiResponse, err := app.AIService.SuggestCommands(ctx, query, items)
				if err != nil {
					tryRenderAIError(app, cmd.OutOrStdout(), err)
				} else {
					renderAIResponse(app, cmd.OutOrStdout(), "AI command plan", aiResponse.Text)
				}
			}
			return nil
		},
	}
	command.Flags().BoolVar(&useAI, "ai", false, "Ask the active AI provider to rank and explain the suggestions")
	return command
}
