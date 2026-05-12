package platform

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"neoassist/internal/logx"
)

type Info struct {
	OS         string
	Arch       string
	Shell      string
	BaseDir    string
	ConfigPath string
	Database   string
}

type ShellRunner struct {
	shell string
}

type ExecutionOptions struct {
	Dir    string
	Env    []string
	Stdout io.Writer
	Stderr io.Writer
}

type ExecutionResult struct {
	Shell       string
	Command     string
	Dir         string
	Stdout      string
	Stderr      string
	ExitCode    int
	StartedAt   time.Time
	CompletedAt time.Time
	Duration    time.Duration
	TimedOut    bool
}

func Detect(shell, baseDir, configPath, database string) Info {
	activeShell := shell
	if activeShell == "" {
		activeShell = detectSystemShell()
	}

	return Info{
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		Shell:      activeShell,
		BaseDir:    baseDir,
		ConfigPath: configPath,
		Database:   database,
	}
}

func DefaultShellForOS() string {
	switch runtime.GOOS {
	case "windows":
		return "powershell"
	case "darwin", "linux":
		if shell := os.Getenv("SHELL"); shell != "" {
			return shell
		}
		return "bash"
	default:
		return "sh"
	}
}

func NewShellRunner(shell string) *ShellRunner {
	if shell == "" {
		shell = DefaultShellForOS()
	}
	return &ShellRunner{shell: shell}
}

func (r *ShellRunner) ShellName() string {
	return r.shell
}

func (r *ShellRunner) Run(ctx context.Context, command string) (int, error) {
	result, err := r.RunCaptured(ctx, command, ExecutionOptions{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	})
	return result.ExitCode, err
}

func (r *ShellRunner) RunCaptured(ctx context.Context, command string, opts ExecutionOptions) (ExecutionResult, error) {
	executable, args := r.shellCommand(command)
	result := ExecutionResult{
		Shell:     r.shell,
		Command:   command,
		Dir:       opts.Dir,
		ExitCode:  -1,
		StartedAt: time.Now().UTC(),
	}
	logx.Debugf("shell run start shell=%s executable=%s command=%s", r.shell, executable, command)
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Stdin = os.Stdin
	if strings.TrimSpace(opts.Dir) != "" {
		cmd.Dir = opts.Dir
	}
	if len(opts.Env) > 0 {
		cmd.Env = append(os.Environ(), opts.Env...)
	}

	var stdoutBuffer strings.Builder
	var stderrBuffer strings.Builder
	cmd.Stdout = multiWriter(opts.Stdout, &stdoutBuffer)
	cmd.Stderr = multiWriter(opts.Stderr, &stderrBuffer)

	err := cmd.Run()
	result.CompletedAt = time.Now().UTC()
	result.Duration = result.CompletedAt.Sub(result.StartedAt)
	result.Stdout = stdoutBuffer.String()
	result.Stderr = stderrBuffer.String()

	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			result.TimedOut = ctxErr == context.DeadlineExceeded
			logx.Warnf("shell run cancelled shell=%s error=%v", r.shell, ctxErr)
			if result.TimedOut {
				return result, fmt.Errorf("command timed out after %s", result.Duration.Round(time.Millisecond))
			}
			return result, ctxErr
		}
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
			logx.Warnf("shell run exit shell=%s code=%d", r.shell, exitErr.ExitCode())
			return result, fmt.Errorf("command exited with code %d", exitErr.ExitCode())
		}
		logx.Errorf("shell run failed shell=%s error=%v", r.shell, err)
		return result, err
	}
	result.ExitCode = 0
	logx.Debugf("shell run complete shell=%s", r.shell)
	return result, nil
}

func (r *ShellRunner) shellCommand(command string) (string, []string) {
	shell := r.shell
	if shell == "" {
		shell = DefaultShellForOS()
	}

	normalized := strings.ToLower(filepath.Base(shell))
	switch {
	case runtime.GOOS == "windows" && (strings.Contains(normalized, "powershell") || normalized == "pwsh" || normalized == "pwsh.exe"):
		return shell, []string{"-NoLogo", "-NoProfile", "-Command", command}
	case runtime.GOOS == "windows" && (normalized == "cmd" || normalized == "cmd.exe"):
		return shell, []string{"/C", command}
	case strings.Contains(normalized, "bash"), strings.Contains(normalized, "zsh"):
		return shell, []string{"-lc", command}
	default:
		return shell, []string{"-c", command}
	}
}

func multiWriter(primary io.Writer, secondary io.Writer) io.Writer {
	switch {
	case primary != nil && secondary != nil:
		return io.MultiWriter(primary, secondary)
	case primary != nil:
		return primary
	case secondary != nil:
		return secondary
	default:
		return io.Discard
	}
}

func detectSystemShell() string {
	if shell := os.Getenv("SHELL"); shell != "" {
		return shell
	}
	if runtime.GOOS == "windows" {
		if comSpec := os.Getenv("ComSpec"); comSpec != "" {
			return comSpec
		}
	}
	return DefaultShellForOS()
}
