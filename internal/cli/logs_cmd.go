package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"neoassist/internal/bootstrap"
)

func newLogsCmd(app *bootstrap.App) *cobra.Command {
	command := &cobra.Command{
		Use:   "logs",
		Short: "Automatic log analysis and summarization",
	}

	var useAI bool
	analyzeCmd := &cobra.Command{
		Use:   "analyze <log-file-or-text>",
		Short: "Analyze logs automatically, group repeated failures, and suggest next steps",
		Args:  cobra.MinimumNArgs(1),
		Example: `  neoassist logs analyze app.log
  neoassist logs analyze "panic: nil pointer dereference" --ai`,
		RunE: func(cmd *cobra.Command, args []string) error {
			source, contents, err := resolveExplainInput(args)
			if err != nil {
				return err
			}

			report := app.LogService.Analyze(source, contents)
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Log summary", app.Renderer.KeyValue([][2]string{
				{"Source", report.Source},
				{"Total lines", strconv.Itoa(report.Stats.TotalLines)},
				{"Errors", strconv.Itoa(report.Stats.ErrorLines)},
				{"Warnings", strconv.Itoa(report.Stats.WarningLines)},
				{"Info", strconv.Itoa(report.Stats.InfoLines)},
				{"Debug", strconv.Itoa(report.Stats.DebugLines)},
			})))

			if report.Stats.FirstTimestamp != "" || report.Stats.LastTimestamp != "" {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Time window"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.KeyValue([][2]string{
					{"First timestamp", report.Stats.FirstTimestamp},
					{"Last timestamp", report.Stats.LastTimestamp},
				}))
			}

			if len(report.Highlights) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Highlights"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Bullets(report.Highlights))
			}

			if len(report.RepeatedSignals) > 0 {
				rows := make([][]string, 0, len(report.RepeatedSignals))
				for _, signal := range report.RepeatedSignals {
					rows = append(rows, []string{signal.Category, strconv.Itoa(signal.Count), signal.Text})
				}
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Repeated signals"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Category", "Count", "Example"}, rows))
			}

			if len(report.Issues) > 0 {
				rows := make([][]string, 0, len(report.Issues))
				for _, issue := range report.Issues {
					rows = append(rows, []string{issue.Severity, strconv.Itoa(issue.Matches), issue.Title})
				}
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Detected issues"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Severity", "Matches", "Issue"}, rows))
			}

			if len(report.Recommendations) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Recommendations"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Bullets(report.Recommendations))
			}

			if useAI {
				ctx, cancel := aiContextFor(app)
				defer cancel()
				aiResponse, err := app.AIService.ExplainLogs(ctx, report)
				if err != nil {
					tryRenderAIError(app, cmd.OutOrStdout(), err)
				} else {
					renderAIResponse(app, cmd.OutOrStdout(), "AI log analysis", aiResponse.Text)
				}
			}
			return nil
		},
	}
	analyzeCmd.Flags().BoolVar(&useAI, "ai", false, "Add AI root-cause analysis to the log report")

	command.AddCommand(analyzeCmd)
	return command
}
