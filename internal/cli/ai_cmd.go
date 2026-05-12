package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"neoassist/internal/bootstrap"
)

func newAICmd(app *bootstrap.App) *cobra.Command {
	command := &cobra.Command{
		Use:   "ai",
		Short: "Use NeoAssist's optional AI provider integrations",
	}

	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Show the active AI provider configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			status := app.AIService.Status()
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("AI status", app.Renderer.KeyValue([][2]string{
				{"Provider", status.Provider},
				{"Model", status.Model},
				{"Base URL", status.BaseURL},
				{"API key env", status.APIKeyEnv},
				{"API key present", fmt.Sprintf("%v", status.APIKeyPresent)},
				{"Timeout", status.Timeout.String()},
			})))
			return nil
		},
	}

	askCmd := &cobra.Command{
		Use:   "ask <prompt>",
		Short: "Ask the active AI provider for terminal-focused help",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := aiContextFor(app)
			defer cancel()
			response, err := app.AIService.Ask(ctx, stringsTrimArgs(args))
			if err != nil {
				return err
			}
			renderAIResponse(app, cmd.OutOrStdout(), "AI response", response.Text)
			return nil
		},
	}

	explainCmd := &cobra.Command{
		Use:   "explain <log-file-or-text>",
		Short: "Analyze logs with the active AI provider",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			source, contents, err := resolveExplainInput(args)
			if err != nil {
				return err
			}
			ctx, cancel := aiContextFor(app)
			defer cancel()
			response, err := app.AIService.ExplainLogs(ctx, app.LogService.Analyze(source, contents))
			if err != nil {
				return err
			}
			renderAIResponse(app, cmd.OutOrStdout(), "AI log diagnosis", response.Text)
			return nil
		},
	}

	suggestCmd := &cobra.Command{
		Use:   "suggest <goal>",
		Short: "Get an AI-ranked command plan using local suggestions as context",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := stringsTrimArgs(args)
			items, err := app.SuggestService.Suggest(context.Background(), query, app.Config.SuggestionLimit)
			if err != nil {
				return err
			}
			ctx, cancel := aiContextFor(app)
			defer cancel()
			response, err := app.AIService.SuggestCommands(ctx, query, items)
			if err != nil {
				return err
			}
			renderAIResponse(app, cmd.OutOrStdout(), "AI command plan", response.Text)
			return nil
		},
	}

	providersCmd := &cobra.Command{
		Use:   "providers",
		Short: "Show supported provider files and the active defaults",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Provider files", app.Renderer.Bullets([]string{
				"providers/gemini.go",
				"providers/openai.go",
				"providers/ollama.go",
				"Active default provider: " + app.Config.ActiveAI().Provider,
				"Gemini API key env: " + app.Config.ActiveAI().APIKeyEnv,
			})))
			return nil
		},
	}

	command.AddCommand(statusCmd, askCmd, explainCmd, suggestCmd, providersCmd)
	return command
}
