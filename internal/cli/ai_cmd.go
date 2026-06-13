package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	"neoassist/internal/app/profile"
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

	var providerInput compatibleProviderInput
	providerCmd := &cobra.Command{
		Use:   "provider",
		Short: "Configure AI providers",
	}
	addCompatibleCmd := &cobra.Command{
		Use:   "add-compatible",
		Short: "Add an OpenAI-compatible provider profile",
		RunE: func(cmd *cobra.Command, args []string) error {
			if providerInput.Interactive || providerInput.needsInput() {
				if !isInteractive(os.Stdin) {
					return fmt.Errorf("missing provider flags; pass --name, --base-url, --model, and --api-key-env or rerun in an interactive terminal with --interactive")
				}
				if err := providerInput.prompt(); err != nil {
					return err
				}
			}
			if err := providerInput.validate(); err != nil {
				return err
			}
			if err := app.ProfileService.Save(providerInput.Name, profile.UpdateInput{
				Provider:        "openai-compatible",
				Model:           providerInput.Model,
				BaseURL:         providerInput.BaseURL,
				APIKeyEnv:       providerInput.APIKeyEnv,
				SystemPrompt:    providerInput.SystemPrompt,
				Temperature:     providerInput.Temperature,
				MaxOutputTokens: providerInput.MaxOutputTokens,
				TimeoutSeconds:  providerInput.TimeoutSeconds,
			}); err != nil {
				return err
			}
			if providerInput.Activate {
				if err := app.ProfileService.Use(providerInput.Name); err != nil {
					return err
				}
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Saved OpenAI-compatible provider profile %q.", providerInput.Name)))
			if providerInput.Activate {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Active profile set to %q.", providerInput.Name)))
			}
			return nil
		},
	}
	addCompatibleCmd.Flags().StringVar(&providerInput.Name, "name", "", "Profile name to create or update")
	addCompatibleCmd.Flags().StringVar(&providerInput.BaseURL, "base-url", "", "OpenAI-compatible base URL, for example https://openrouter.ai/api/v1")
	addCompatibleCmd.Flags().StringVar(&providerInput.Model, "model", "", "Provider model name")
	addCompatibleCmd.Flags().StringVar(&providerInput.APIKeyEnv, "api-key-env", "NEOASSIST_AI_API_KEY", "Environment variable containing the API key")
	addCompatibleCmd.Flags().StringVar(&providerInput.SystemPrompt, "system-prompt", "", "Optional system prompt")
	addCompatibleCmd.Flags().Float64Var(&providerInput.Temperature, "temperature", 0.2, "Sampling temperature")
	addCompatibleCmd.Flags().IntVar(&providerInput.MaxOutputTokens, "max-output-tokens", 900, "Maximum output tokens")
	addCompatibleCmd.Flags().IntVar(&providerInput.TimeoutSeconds, "timeout", 45, "Request timeout in seconds")
	addCompatibleCmd.Flags().BoolVar(&providerInput.Activate, "use", true, "Switch to this profile after saving")
	addCompatibleCmd.Flags().BoolVar(&providerInput.Interactive, "interactive", false, "Use an interactive Huh form")
	providerCmd.AddCommand(addCompatibleCmd)

	command.AddCommand(statusCmd, askCmd, explainCmd, suggestCmd, providersCmd, providerCmd)
	return command
}

type compatibleProviderInput struct {
	Name            string
	BaseURL         string
	Model           string
	APIKeyEnv       string
	SystemPrompt    string
	Temperature     float64
	MaxOutputTokens int
	TimeoutSeconds  int
	Activate        bool
	Interactive     bool
}

func (i compatibleProviderInput) needsInput() bool {
	return strings.TrimSpace(i.Name) == "" ||
		strings.TrimSpace(i.BaseURL) == "" ||
		strings.TrimSpace(i.Model) == "" ||
		strings.TrimSpace(i.APIKeyEnv) == ""
}

func (i compatibleProviderInput) validate() error {
	if strings.TrimSpace(i.Name) == "" {
		return fmt.Errorf("provider profile name is required")
	}
	if strings.TrimSpace(i.BaseURL) == "" {
		return fmt.Errorf("provider base URL is required")
	}
	if strings.TrimSpace(i.Model) == "" {
		return fmt.Errorf("provider model is required")
	}
	if strings.TrimSpace(i.APIKeyEnv) == "" {
		return fmt.Errorf("provider API key environment variable is required")
	}
	return nil
}

func (i *compatibleProviderInput) prompt() error {
	if strings.TrimSpace(i.APIKeyEnv) == "" {
		i.APIKeyEnv = "NEOASSIST_AI_API_KEY"
	}
	if i.MaxOutputTokens <= 0 {
		i.MaxOutputTokens = 900
	}
	if i.TimeoutSeconds <= 0 {
		i.TimeoutSeconds = 45
	}
	if i.Temperature == 0 {
		i.Temperature = 0.2
	}
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Profile name").Value(&i.Name),
			huh.NewInput().Title("Base URL").Placeholder("https://openrouter.ai/api/v1").Value(&i.BaseURL),
			huh.NewInput().Title("Model").Placeholder("openai/gpt-4o-mini").Value(&i.Model),
			huh.NewInput().Title("API key env").Value(&i.APIKeyEnv),
			huh.NewInput().Title("System prompt").Value(&i.SystemPrompt),
			huh.NewConfirm().Title("Use this profile now?").Value(&i.Activate),
		),
	)
	return form.Run()
}
