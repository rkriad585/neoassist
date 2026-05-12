package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"neoassist/internal/logx"
)

const (
	blockStart = "# >>> neoassist >>>"
	blockEnd   = "# <<< neoassist <<<"
)

type Script struct {
	Shell   string
	Path    string
	Content string
}

type ImportResult struct {
	Shell    string
	Path     string
	Commands []string
}

type InstallStatus struct {
	Shell       string
	ProfilePath string
	Installed   bool
	HistoryPath string
}

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Generate(shell, binaryPath string) (Script, error) {
	shell = normalizeShell(shell)
	switch shell {
	case "bash":
		return Script{Shell: shell, Content: bashScript(binaryPath, shell)}, nil
	case "zsh":
		return Script{Shell: shell, Content: bashScript(binaryPath, shell)}, nil
	case "powershell", "pwsh":
		return Script{Shell: "powershell", Content: powershellScript(binaryPath)}, nil
	case "cmd":
		return Script{Shell: shell, Content: cmdScript(binaryPath)}, nil
	default:
		return Script{}, fmt.Errorf("unsupported shell %q", shell)
	}
}

func (s *Service) DefaultInstallPath(shell string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	switch normalizeShell(shell) {
	case "bash":
		return filepath.Join(home, ".bashrc"), nil
	case "zsh":
		return filepath.Join(home, ".zshrc"), nil
	case "powershell", "pwsh":
		if runtime.GOOS == "windows" {
			return filepath.Join(home, "Documents", "PowerShell", "Microsoft.PowerShell_profile.ps1"), nil
		}
		return filepath.Join(home, ".config", "powershell", "Microsoft.PowerShell_profile.ps1"), nil
	case "cmd":
		return filepath.Join(home, "neoassist-shell.cmd"), nil
	default:
		return "", fmt.Errorf("unsupported shell %q", shell)
	}
}

func (s *Service) Install(shell, binaryPath, targetPath string) (Script, error) {
	script, err := s.Generate(shell, binaryPath)
	if err != nil {
		return Script{}, err
	}
	if strings.TrimSpace(targetPath) == "" {
		targetPath, err = s.DefaultInstallPath(shell)
		if err != nil {
			return Script{}, err
		}
	}
	script.Path = targetPath

	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return Script{}, err
	}

	if normalizeShell(shell) == "cmd" {
		if err := os.WriteFile(targetPath, []byte(script.Content+"\n"), 0o644); err != nil {
			return Script{}, err
		}
		logx.Infof("installed shell integration shell=%s path=%s", script.Shell, targetPath)
		return script, nil
	}

	existing := ""
	if contents, err := os.ReadFile(targetPath); err == nil {
		existing = string(contents)
	}
	updated := replaceManagedBlock(existing, script.Content)
	if err := os.WriteFile(targetPath, []byte(updated), 0o644); err != nil {
		return Script{}, err
	}
	logx.Infof("installed shell integration shell=%s path=%s", script.Shell, targetPath)
	return script, nil
}

func (s *Service) Status(shell, targetPath string) (InstallStatus, error) {
	shell = normalizeShell(shell)
	if strings.TrimSpace(targetPath) == "" {
		var err error
		targetPath, err = s.DefaultInstallPath(shell)
		if err != nil {
			return InstallStatus{}, err
		}
	}

	status := InstallStatus{
		Shell:       shell,
		ProfilePath: targetPath,
	}

	if historyPath, err := defaultHistoryPath(shell); err == nil {
		status.HistoryPath = historyPath
	}

	contents, err := os.ReadFile(targetPath)
	if err != nil {
		if os.IsNotExist(err) {
			return status, nil
		}
		return InstallStatus{}, err
	}

	text := string(contents)
	switch shell {
	case "cmd":
		status.Installed = strings.Contains(text, "doskey na=")
	default:
		status.Installed = strings.Contains(text, blockStart) && strings.Contains(text, blockEnd)
	}
	return status, nil
}

func (s *Service) DefaultHistoryPath(shell string) (string, error) {
	return defaultHistoryPath(shell)
}

func (s *Service) ImportHistory(shell, customPath string, limit int) (ImportResult, error) {
	shell = normalizeShell(shell)
	path := strings.TrimSpace(customPath)
	if path == "" {
		var err error
		path, err = defaultHistoryPath(shell)
		if err != nil {
			return ImportResult{}, err
		}
	}

	contents, err := os.ReadFile(path)
	if err != nil {
		return ImportResult{}, err
	}

	lines := strings.Split(strings.ReplaceAll(string(contents), "\r\n", "\n"), "\n")
	commands := make([]string, 0)
	for _, line := range lines {
		command := parseHistoryLine(shell, line)
		if command == "" {
			continue
		}
		commands = append(commands, command)
	}

	if limit > 0 && len(commands) > limit {
		commands = commands[len(commands)-limit:]
	}
	logx.Infof("imported shell history shell=%s path=%s count=%d", shell, path, len(commands))

	return ImportResult{
		Shell:    shell,
		Path:     path,
		Commands: commands,
	}, nil
}

func normalizeShell(shell string) string {
	shell = strings.ToLower(strings.TrimSpace(shell))
	shell = strings.TrimSuffix(filepath.Base(shell), ".exe")
	switch shell {
	case "pwsh":
		return "powershell"
	default:
		return shell
	}
}

func defaultHistoryPath(shell string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	switch normalizeShell(shell) {
	case "bash":
		return filepath.Join(home, ".bash_history"), nil
	case "zsh":
		return filepath.Join(home, ".zsh_history"), nil
	case "powershell":
		if runtime.GOOS == "windows" {
			return filepath.Join(home, "AppData", "Roaming", "Microsoft", "Windows", "PowerShell", "PSReadLine", "ConsoleHost_history.txt"), nil
		}
		return filepath.Join(home, ".local", "share", "powershell", "PSReadLine", "ConsoleHost_history.txt"), nil
	case "cmd":
		return "", fmt.Errorf("CMD does not have a standard persisted history file; pass --path to import from a saved file")
	default:
		return "", fmt.Errorf("unsupported shell %q", shell)
	}
}

func parseHistoryLine(shell, line string) string {
	line = strings.TrimSpace(line)
	if line == "" {
		return ""
	}

	switch normalizeShell(shell) {
	case "zsh":
		if strings.HasPrefix(line, ": ") {
			parts := strings.SplitN(line, ";", 2)
			if len(parts) == 2 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return line
}

func replaceManagedBlock(existing, managed string) string {
	managed = strings.TrimSpace(managed)
	if managed == "" {
		return strings.TrimSpace(existing)
	}

	start := strings.Index(existing, blockStart)
	end := strings.Index(existing, blockEnd)
	if start >= 0 && end > start {
		end += len(blockEnd)
		replaced := strings.TrimSpace(existing[:start]) + "\n\n" + managed + "\n"
		if suffix := strings.TrimSpace(existing[end:]); suffix != "" {
			replaced += "\n" + suffix + "\n"
		}
		return replaced
	}

	if strings.TrimSpace(existing) == "" {
		return managed + "\n"
	}
	return strings.TrimRight(existing, "\n") + "\n\n" + managed + "\n"
}

func bashScript(binaryPath, shell string) string {
	command := shellQuote(binaryPath)
	if strings.TrimSpace(binaryPath) == "" {
		command = "neoassist"
	}
	return strings.TrimSpace(fmt.Sprintf(`
%s
na() { %s "$@"; }
nahelp() { %s help "$*"; }
naexplain() { %s explain "$@"; }
nasuggest() { %s suggest "$*"; }
nahistorysync() { %s shell import --shell %s "$@"; }
%s
`, blockStart, command, command, command, command, command, shell, blockEnd))
}

func powershellScript(binaryPath string) string {
	command := "neoassist"
	if strings.TrimSpace(binaryPath) != "" {
		command = "& " + powershellQuote(binaryPath)
	}
	return strings.TrimSpace(fmt.Sprintf(`
%s
function na { param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Args) %s @Args }
function nahelp { param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Args) %s help ($Args -join ' ') }
function naexplain { param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Args) %s explain @Args }
function nasuggest { param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Args) %s suggest ($Args -join ' ') }
function nahistorysync { param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Args) %s shell import --shell powershell @Args }
%s
`, blockStart, command, command, command, command, command, blockEnd))
}

func cmdScript(binaryPath string) string {
	command := "neoassist"
	if strings.TrimSpace(binaryPath) != "" {
		command = `"` + strings.ReplaceAll(binaryPath, `"`, `\"`) + `"`
	}
	return strings.TrimSpace(fmt.Sprintf(`
@echo off
doskey na=%s $*
doskey nahelp=%s help $*
doskey naexplain=%s explain $*
doskey nasuggest=%s suggest $*
doskey nahistorysync=%s shell import --shell cmd $*
`, command, command, command, command, command))
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func powershellQuote(value string) string {
	return `"` + strings.ReplaceAll(value, `"`, "`\"") + `"`
}
