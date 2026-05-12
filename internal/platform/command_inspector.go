package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
)

var ErrCommandNotFound = errors.New("command not found")

type CommandInspection struct {
	Query      string
	Name       string
	Kind       string
	Shell      string
	Definition string
	Path       string
	Source     string
	Version    string
	Available  bool
}

type CommandInspector struct {
	shell string

	candidatesOnce sync.Once
	candidates     []string
	candidatesErr  error
}

func NewCommandInspector(shell string) *CommandInspector {
	if strings.TrimSpace(shell) == "" {
		shell = DefaultShellForOS()
	}
	return &CommandInspector{shell: shell}
}

func (i *CommandInspector) Inspect(ctx context.Context, name string) (CommandInspection, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return CommandInspection{}, ErrCommandNotFound
	}

	switch normalizedShellName(i.shell) {
	case "powershell":
		return i.inspectPowerShell(ctx, name)
	case "cmd":
		return i.inspectCmd(name)
	default:
		return i.inspectPOSIX(ctx, name)
	}
}

func (i *CommandInspector) Candidates(ctx context.Context) ([]string, error) {
	i.candidatesOnce.Do(func() {
		i.candidates, i.candidatesErr = i.loadCandidates(ctx)
	})
	if i.candidatesErr != nil {
		return nil, i.candidatesErr
	}
	return append([]string(nil), i.candidates...), nil
}

func (i *CommandInspector) loadCandidates(ctx context.Context) ([]string, error) {
	items := make(map[string]string)
	add := func(value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		key := strings.ToLower(value)
		if _, ok := items[key]; ok {
			return
		}
		items[key] = value
	}

	for _, name := range builtinCommandCandidates(i.shell) {
		add(name)
	}
	for _, name := range pathCommandCandidates() {
		add(name)
	}

	if normalizedShellName(i.shell) == "powershell" {
		if names, err := i.powerShellCandidates(ctx); err == nil {
			for _, name := range names {
				add(name)
			}
		}
	}

	values := make([]string, 0, len(items))
	for _, value := range items {
		values = append(values, value)
	}
	sort.Slice(values, func(left, right int) bool {
		return strings.ToLower(values[left]) < strings.ToLower(values[right])
	})
	return values, nil
}

func (i *CommandInspector) inspectPowerShell(ctx context.Context, name string) (CommandInspection, error) {
	script := strings.Join([]string{
		"$name = $env:NEOASSIST_COMMAND_NAME",
		"$command = Get-Command -Name $name -All -ErrorAction SilentlyContinue | Select-Object -First 1",
		"if (-not $command) { exit 3 }",
		"[pscustomobject]@{",
		"  Name = [string]$command.Name",
		"  CommandType = [string]$command.CommandType",
		"  Definition = [string]$command.Definition",
		"  Source = [string]$command.Source",
		"  Version = if ($command.Version) { $command.Version.ToString() } else { '' }",
		"} | ConvertTo-Json -Compress",
	}, "; ")

	cmd := exec.CommandContext(ctx, i.shell, "-NoLogo", "-NoProfile", "-Command", script)
	cmd.Env = append(os.Environ(), "NEOASSIST_COMMAND_NAME="+name)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 3 {
			return CommandInspection{Query: name, Shell: "powershell"}, ErrCommandNotFound
		}
		return CommandInspection{}, fmt.Errorf("inspect PowerShell command %q: %w", name, err)
	}

	var payload struct {
		Name        string `json:"Name"`
		CommandType string `json:"CommandType"`
		Definition  string `json:"Definition"`
		Source      string `json:"Source"`
		Version     string `json:"Version"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(stdout.Bytes()), &payload); err != nil {
		return CommandInspection{}, fmt.Errorf("parse PowerShell inspection for %q: %w", name, err)
	}

	info := CommandInspection{
		Query:      name,
		Name:       firstNonEmpty(payload.Name, name),
		Kind:       strings.ToLower(strings.TrimSpace(payload.CommandType)),
		Shell:      "powershell",
		Definition: strings.TrimSpace(payload.Definition),
		Source:     strings.TrimSpace(payload.Source),
		Version:    strings.TrimSpace(payload.Version),
		Available:  true,
	}
	if info.Kind == "application" || info.Kind == "externalscript" {
		info.Path = info.Definition
	}
	return info, nil
}

func (i *CommandInspector) inspectCmd(name string) (CommandInspection, error) {
	if isCmdBuiltin(name) {
		return CommandInspection{
			Query:      name,
			Name:       name,
			Kind:       "builtin",
			Shell:      "cmd",
			Definition: name,
			Available:  true,
		}, nil
	}
	path, err := exec.LookPath(name)
	if err != nil {
		return CommandInspection{Query: name, Shell: "cmd"}, ErrCommandNotFound
	}
	return CommandInspection{
		Query:      name,
		Name:       filepath.Base(path),
		Kind:       "application",
		Shell:      "cmd",
		Definition: path,
		Path:       path,
		Available:  true,
	}, nil
}

func (i *CommandInspector) inspectPOSIX(ctx context.Context, name string) (CommandInspection, error) {
	executable := i.shell
	args := []string{"-c", `type -a -- "$NEOASSIST_COMMAND_NAME" 2>/dev/null`}
	if shell := normalizedShellName(i.shell); shell == "bash" || shell == "zsh" {
		args = []string{"-lc", `type -a -- "$NEOASSIST_COMMAND_NAME" 2>/dev/null`}
	}

	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Env = append(os.Environ(), "NEOASSIST_COMMAND_NAME="+name)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil && stdout.Len() == 0 {
		if path, lookupErr := exec.LookPath(name); lookupErr == nil {
			return CommandInspection{
				Query:      name,
				Name:       filepath.Base(path),
				Kind:       "application",
				Shell:      normalizedShellName(i.shell),
				Definition: path,
				Path:       path,
				Available:  true,
			}, nil
		}
		return CommandInspection{Query: name, Shell: normalizedShellName(i.shell)}, ErrCommandNotFound
	}

	lines := strings.Split(strings.ReplaceAll(stdout.String(), "\r\n", "\n"), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		info := CommandInspection{
			Query:     name,
			Name:      name,
			Shell:     normalizedShellName(i.shell),
			Available: true,
		}

		switch {
		case strings.Contains(line, " is aliased to "):
			info.Kind = "alias"
			info.Definition = strings.TrimSpace(strings.SplitN(line, " is aliased to ", 2)[1])
		case strings.Contains(line, " is a shell builtin"):
			info.Kind = "builtin"
			info.Definition = name
		case strings.Contains(line, " is a function"):
			info.Kind = "function"
			info.Definition = name
		case strings.Contains(line, " is "):
			definition := strings.TrimSpace(strings.SplitN(line, " is ", 2)[1])
			info.Kind = "application"
			info.Definition = definition
			if strings.Contains(definition, "/") {
				info.Path = definition
			}
		default:
			continue
		}
		return info, nil
	}

	return CommandInspection{Query: name, Shell: normalizedShellName(i.shell)}, ErrCommandNotFound
}

func (i *CommandInspector) powerShellCandidates(ctx context.Context) ([]string, error) {
	script := `Get-Command -CommandType Alias,Function,Cmdlet,Application,ExternalScript -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Name -Unique`
	cmd := exec.CommandContext(ctx, i.shell, "-NoLogo", "-NoProfile", "-Command", script)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("list PowerShell commands: %w", err)
	}

	lines := strings.Split(strings.ReplaceAll(string(output), "\r\n", "\n"), "\n")
	items := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			items = append(items, line)
		}
	}
	return items, nil
}

func pathCommandCandidates() []string {
	pathValue := os.Getenv("PATH")
	if strings.TrimSpace(pathValue) == "" {
		return nil
	}

	windowsExtensions := make(map[string]struct{})
	if runtime.GOOS == "windows" {
		exts := strings.Split(strings.ToLower(os.Getenv("PATHEXT")), ";")
		if len(exts) == 0 {
			exts = []string{".com", ".exe", ".bat", ".cmd", ".ps1"}
		}
		for _, ext := range exts {
			ext = strings.TrimSpace(ext)
			if ext != "" {
				windowsExtensions[ext] = struct{}{}
			}
		}
	}

	seen := make(map[string]struct{})
	items := make([]string, 0)
	for _, dir := range filepath.SplitList(pathValue) {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}

			name := entry.Name()
			if runtime.GOOS == "windows" {
				ext := strings.ToLower(filepath.Ext(name))
				if _, ok := windowsExtensions[ext]; !ok {
					continue
				}
				name = strings.TrimSuffix(name, filepath.Ext(name))
			} else {
				info, err := entry.Info()
				if err != nil || info.Mode()&0o111 == 0 {
					continue
				}
			}

			key := strings.ToLower(strings.TrimSpace(name))
			if key == "" {
				continue
			}
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			items = append(items, name)
		}
	}
	return items
}

func builtinCommandCandidates(shell string) []string {
	switch normalizedShellName(shell) {
	case "powershell":
		return []string{
			"pwd", "cd", "ls", "dir", "cat", "echo", "gi", "gl", "gci", "gc", "gcm",
			"Get-Location", "Set-Location", "Get-ChildItem", "Get-Content", "Get-Command",
		}
	case "cmd":
		return []string{"cd", "dir", "type", "set", "echo", "where"}
	default:
		return []string{"pwd", "cd", "ls", "cat", "echo", "grep", "find", "which", "type", "history", "source"}
	}
}

func isCmdBuiltin(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, candidate := range builtinCommandCandidates("cmd") {
		if strings.EqualFold(candidate, name) {
			return true
		}
	}
	return false
}

func normalizedShellName(shell string) string {
	shell = strings.ToLower(strings.TrimSpace(shell))
	if shell == "" {
		shell = DefaultShellForOS()
	}
	shell = strings.TrimSuffix(filepath.Base(shell), ".exe")
	switch shell {
	case "pwsh":
		return "powershell"
	default:
		return shell
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
