package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"neoassist/internal/bootstrap"
)

func newExplainCmd(app *bootstrap.App) *cobra.Command {
	var useAI bool

	command := &cobra.Command{
		Use:   "explain <log-file-or-text>",
		Short: "Analyze terminal logs or pasted error output",
		Args:  cobra.MinimumNArgs(1),
		Example: `  neoassist explain logs.txt
  neoassist explain "npm ERR! code EACCES"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			source, contents, err := resolveExplainInput(args)
			if err != nil {
				return err
			}

			report := app.ExplainService.Analyze(source, contents)
			if len(report.Issues) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("No known issue signature detected", "NeoAssist did not match the input against a built-in failure pattern. Review the highlighted lines below and then try a narrower log slice if needed."))
			} else {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Explanation summary", fmt.Sprintf("Analyzed `%s` and found %d issue pattern(s).", report.Source, len(report.Issues))))
			}

			if len(report.Highlights) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Highlights"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Bullets(report.Highlights))
			}

			for _, issue := range report.Issues {
				body := issue.Summary + "\n\n" + app.Renderer.KeyValue([][2]string{
					{"Severity", issue.Severity},
					{"Matches", fmt.Sprintf("%d", issue.Matches)},
					{"Sample", issue.Sample},
				})
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card(issue.Title, body))

				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Likely causes"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Bullets(issue.Causes))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Suggested fixes"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Bullets(issue.Fixes))
			}

			if useAI {
				ctx, cancel := aiContextFor(app)
				defer cancel()
				logReport := app.LogService.Analyze(source, contents)
				aiResponse, err := app.AIService.ExplainLogs(ctx, logReport)
				if err != nil {
					tryRenderAIError(app, cmd.OutOrStdout(), err)
				} else {
					renderAIResponse(app, cmd.OutOrStdout(), "AI diagnosis", aiResponse.Text)
				}
			}

			return nil
		},
	}

	command.Flags().BoolVar(&useAI, "ai", false, "Add AI diagnosis on top of deterministic error matching")
	return command
}

func resolveExplainInput(args []string) (string, string, error) {
	joined := stringsTrimArgs(args)
	if joined == "" {
		return "", "", fmt.Errorf("log file path or inline text is required")
	}

	if info, err := os.Stat(joined); err == nil && !info.IsDir() {
		contents, readErr := os.ReadFile(joined)
		if readErr != nil {
			return "", "", readErr
		}
		return joined, string(contents), nil
	}

	if len(args) == 1 {
		if info, err := os.Stat(args[0]); err == nil && !info.IsDir() {
			contents, readErr := os.ReadFile(args[0])
			if readErr != nil {
				return "", "", readErr
			}
			return args[0], string(contents), nil
		}
	}

	return "inline-text", joined, nil
}
