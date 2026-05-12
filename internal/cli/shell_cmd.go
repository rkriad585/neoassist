package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"neoassist/internal/bootstrap"
)

func newShellCmd(app *bootstrap.App) *cobra.Command {
	command := &cobra.Command{
		Use:   "shell",
		Short: "Generate, install, and sync shell integration",
	}

	var statusShell string
	var statusPath string
	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Show shell integration and history-file status",
		RunE: func(cmd *cobra.Command, args []string) error {
			status, err := app.ShellService.Status(statusShell, statusPath)
			if err != nil {
				return err
			}

			historyPath := status.HistoryPath
			if historyPath == "" {
				historyPath = "not available for this shell"
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Shell status", app.Renderer.KeyValue([][2]string{
				{"Shell", status.Shell},
				{"Profile", status.ProfilePath},
				{"Installed", fmt.Sprintf("%v", status.Installed)},
				{"History", historyPath},
			})))
			return nil
		},
	}
	statusCmd.Flags().StringVar(&statusShell, "shell", app.Platform.Shell, "Shell name: bash, zsh, powershell, or cmd")
	statusCmd.Flags().StringVar(&statusPath, "path", "", "Custom target profile path")

	var shellName string
	printCmd := &cobra.Command{
		Use:   "print",
		Short: "Print the integration script for a shell",
		RunE: func(cmd *cobra.Command, args []string) error {
			binaryPath, _ := os.Executable()
			script, err := app.ShellService.Generate(shellName, binaryPath)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), script.Content)
			return nil
		},
	}
	printCmd.Flags().StringVar(&shellName, "shell", app.Platform.Shell, "Shell name: bash, zsh, powershell, or cmd")

	var installShell string
	var installPath string
	installCmd := &cobra.Command{
		Use:   "install",
		Short: "Install NeoAssist shell helpers into a shell profile",
		RunE: func(cmd *cobra.Command, args []string) error {
			binaryPath, _ := os.Executable()
			script, err := app.ShellService.Install(installShell, binaryPath, installPath)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Installed %s integration to %s.", script.Shell, script.Path)))
			if script.Shell == "cmd" {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("CMD integration is session-based. Run the generated batch file from a CMD session to activate the macros."))
			}
			return nil
		},
	}
	installCmd.Flags().StringVar(&installShell, "shell", app.Platform.Shell, "Shell name: bash, zsh, powershell, or cmd")
	installCmd.Flags().StringVar(&installPath, "path", "", "Custom target profile path")

	var importShell string
	var importPath string
	var importLimit int
	importCmd := &cobra.Command{
		Use:   "import",
		Short: "Import persisted shell history into NeoAssist history",
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := app.ShellService.ImportHistory(importShell, importPath, importLimit)
			if err != nil {
				return err
			}
			summary, err := app.HistoryService.Import(context.Background(), result.Shell, result.Commands, "import:"+result.Shell)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("History import", app.Renderer.KeyValue([][2]string{
				{"Shell", result.Shell},
				{"Path", result.Path},
				{"Imported", fmt.Sprintf("%d", summary.Imported)},
				{"Skipped", fmt.Sprintf("%d", summary.Skipped)},
			})))
			return nil
		},
	}
	importCmd.Flags().StringVar(&importShell, "shell", app.Platform.Shell, "Shell name: bash, zsh, powershell, or cmd")
	importCmd.Flags().StringVar(&importPath, "path", "", "Explicit history file path")
	importCmd.Flags().IntVar(&importLimit, "limit", 500, "Import only the most recent N commands")

	command.AddCommand(statusCmd, printCmd, installCmd, importCmd)
	return command
}
