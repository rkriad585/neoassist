package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"neoassist/internal/app/voice"
	"neoassist/internal/bootstrap"
)

func newVoiceCmd(app *bootstrap.App) *cobra.Command {
	command := &cobra.Command{
		Use:   "voice",
		Short: "Transcribe audio files into terminal prompts",
	}

	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Show voice input configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			status := app.VoiceService.Status()
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Voice status", app.Renderer.KeyValue([][2]string{
				{"Configured", fmt.Sprintf("%v", status.Configured)},
				{"Command", status.Command},
				{"Language", status.Language},
				{"Timeout", status.Timeout.String()},
				{"Config", app.Config.ConfigPath},
			})))
			return nil
		},
	}

	newRequest := func(inputPath string, language string, prompt string) voice.Request {
		return voice.Request{
			InputPath: inputPath,
			Language:  language,
			Prompt:    prompt,
		}
	}

	var language string
	var prompt string
	transcribeCmd := &cobra.Command{
		Use:   "transcribe <audio-file>",
		Short: "Transcribe an audio file using the configured voice engine",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := voiceContextFor(app)
			defer cancel()
			transcript, err := app.VoiceService.Transcribe(ctx, newRequest(args[0], language, prompt))
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Transcript", transcript.Text))
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Muted(fmt.Sprintf("Source: %s | Command: %s | Duration: %s", transcript.Source, transcript.Command, transcript.Duration.Round(10*time.Millisecond))))
			return nil
		},
	}
	transcribeCmd.Flags().StringVar(&language, "language", "", "Override the configured transcription language")
	transcribeCmd.Flags().StringVar(&prompt, "prompt", "", "Override the configured transcription prompt")

	var askLanguage string
	var askPrompt string
	askCmd := &cobra.Command{
		Use:   "ask <audio-file>",
		Short: "Transcribe an audio file and send the result to the active AI provider",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			voiceCtx, voiceCancel := voiceContextFor(app)
			defer voiceCancel()
			transcript, err := app.VoiceService.Transcribe(voiceCtx, newRequest(args[0], askLanguage, askPrompt))
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Transcript", transcript.Text))

			aiCtx, aiCancel := aiContextFor(app)
			defer aiCancel()
			response, err := app.AIService.Ask(aiCtx, transcript.Text)
			if err != nil {
				return err
			}
			renderAIResponse(app, cmd.OutOrStdout(), "AI response", response.Text)
			return nil
		},
	}
	askCmd.Flags().StringVar(&askLanguage, "language", "", "Override the configured transcription language")
	askCmd.Flags().StringVar(&askPrompt, "prompt", "", "Override the configured transcription prompt")

	command.AddCommand(statusCmd, transcribeCmd, askCmd)
	return command
}
