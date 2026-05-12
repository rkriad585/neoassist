package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"neoassist/internal/bootstrap"
)

func newHelpCmd(app *bootstrap.App) *cobra.Command {
	var useAI bool

	command := &cobra.Command{
		Use:     "help <query>",
		Aliases: []string{"assist", "ask"},
		Short:   "Explain a command, topic, or troubleshooting workflow",
		Args:    cobra.MinimumNArgs(1),
		Example: `  neoassist help "git merge conflict"
  neoassist help "docker daemon"
  neoassist help "go test"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := timedContext(5 * time.Second)
			defer cancel()

			response := app.HelpService.LookupContext(ctx, stringsTrimArgs(args))
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card(response.Title, response.Summary))

			if len(response.Details) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Details"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.KeyValue(response.Details))
			}
			if len(response.KeyPoints) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("What to know"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Bullets(response.KeyPoints))
			}
			if len(response.SuggestedCommands) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Suggested commands"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Bullets(response.SuggestedCommands))
			}
			if len(response.RelatedTopics) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Related topics"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Bullets(response.RelatedTopics))
			}

			if useAI {
				ctx, cancel := aiContextFor(app)
				defer cancel()
				aiResponse, err := app.AIService.ExpandHelp(ctx, stringsTrimArgs(args), response)
				if err != nil {
					tryRenderAIError(app, cmd.OutOrStdout(), err)
				} else {
					renderAIResponse(app, cmd.OutOrStdout(), "AI guidance", aiResponse.Text)
				}
			}
			return nil
		},
	}

	command.Flags().BoolVar(&useAI, "ai", false, "Augment deterministic guidance with the active AI provider")
	return command
}
