package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"neoassist/internal/app/doctor"
	"neoassist/internal/bootstrap"
)

func newDoctorCmd(app *bootstrap.App) *cobra.Command {
	var strict bool

	command := &cobra.Command{
		Use:   "doctor",
		Short: "Run local diagnostics for shell, config, data, AI, plugins, and voice",
		RunE: func(cmd *cobra.Command, args []string) error {
			report := app.DoctorService.Run()
			rows := make([][]string, 0, len(report.Checks))
			for _, check := range report.Checks {
				rows = append(rows, []string{
					renderCheckStatus(app, check.Status),
					check.Name,
					check.Detail,
				})
			}

			summary := app.Renderer.KeyValue([][2]string{
				{"Pass", fmt.Sprintf("%d", report.Count(doctor.StatusPass))},
				{"Warn", fmt.Sprintf("%d", report.Count(doctor.StatusWarn))},
				{"Fail", fmt.Sprintf("%d", report.Count(doctor.StatusFail))},
			})
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Doctor summary", summary))
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Status", "Check", "Detail"}, rows))
			if strict && report.Count(doctor.StatusFail) > 0 {
				return fmt.Errorf("doctor found %d failing checks", report.Count(doctor.StatusFail))
			}
			return nil
		},
	}

	command.Flags().BoolVar(&strict, "strict", false, "Exit with an error if any doctor checks fail")
	return command
}

func renderCheckStatus(app *bootstrap.App, status doctor.Status) string {
	switch status {
	case doctor.StatusPass:
		return app.Renderer.Success("PASS")
	case doctor.StatusWarn:
		return app.Renderer.Warning("WARN")
	default:
		return app.Renderer.Error("FAIL")
	}
}
