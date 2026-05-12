package cli

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

func newCompletionCmd(root *cobra.Command) *cobra.Command {
	var outputPath string

	command := &cobra.Command{
		Use:       "completion <shell>",
		Short:     "Generate shell completion scripts",
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"bash", "zsh", "powershell"},
		Example: `  neoassist completion powershell > neoassist.ps1
  neoassist completion bash --output ./neoassist.bash`,
		RunE: func(cmd *cobra.Command, args []string) error {
			shellName := strings.ToLower(strings.TrimSpace(args[0]))
			var buffer bytes.Buffer

			switch shellName {
			case "bash":
				if err := root.GenBashCompletionV2(&buffer, true); err != nil {
					return err
				}
			case "zsh":
				if err := root.GenZshCompletion(&buffer); err != nil {
					return err
				}
			case "powershell":
				if err := root.GenPowerShellCompletionWithDesc(&buffer); err != nil {
					return err
				}
			default:
				return fmt.Errorf("unsupported shell %q", args[0])
			}

			if strings.TrimSpace(outputPath) == "" {
				fmt.Fprint(cmd.OutOrStdout(), buffer.String())
				return nil
			}

			targetPath, err := filepath.Abs(outputPath)
			if err != nil {
				return fmt.Errorf("resolve completion path: %w", err)
			}
			if err := writeFileAtomic(targetPath, buffer.Bytes(), 0o644); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Saved completion script to "+targetPath)
			return nil
		},
	}

	command.Flags().StringVar(&outputPath, "output", "", "Write the completion script to a file instead of stdout")
	return command
}
