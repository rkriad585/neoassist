package voice

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"neoassist/internal/config"
	"neoassist/internal/logx"
)

type Request struct {
	InputPath string
	Language  string
	Prompt    string
}

type Transcript struct {
	Source   string
	Text     string
	Command  string
	Duration time.Duration
}

type Status struct {
	Configured bool
	Command    string
	Language   string
	Timeout    time.Duration
}

type Service struct {
	settings config.VoiceSettings
}

func NewService(settings config.VoiceSettings) *Service {
	return &Service{settings: settings}
}

func (s *Service) Status() Status {
	return Status{
		Configured: strings.TrimSpace(s.settings.TranscriberCommand) != "",
		Command:    s.settings.TranscriberCommand,
		Language:   s.settings.Language,
		Timeout:    time.Duration(s.settings.TimeoutSeconds) * time.Second,
	}
}

func (s *Service) Transcribe(ctx context.Context, request Request) (Transcript, error) {
	command := strings.TrimSpace(s.settings.TranscriberCommand)
	if command == "" {
		return Transcript{}, fmt.Errorf("voice transcriber is not configured; set voice.transcriber_command in config.json")
	}

	inputPath := strings.TrimSpace(request.InputPath)
	if inputPath == "" {
		return Transcript{}, fmt.Errorf("audio input path is required")
	}

	resolvedInput, err := filepath.Abs(inputPath)
	if err != nil {
		return Transcript{}, fmt.Errorf("resolve audio path: %w", err)
	}
	if _, err := os.Stat(resolvedInput); err != nil {
		return Transcript{}, fmt.Errorf("inspect audio file: %w", err)
	}

	language := firstNonEmpty(strings.TrimSpace(request.Language), s.settings.Language)
	prompt := firstNonEmpty(strings.TrimSpace(request.Prompt), s.settings.Prompt)
	args := s.expandArgs(resolvedInput, language, prompt)

	runCtx := ctx
	timeout := time.Duration(s.settings.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		runCtx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	cmd := exec.CommandContext(runCtx, command, args...)
	cmd.Stdin = os.Stdin

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	started := time.Now()
	logx.Debugf("voice transcribe start command=%s source=%s", command, resolvedInput)
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			logx.Warnf("voice transcriber exit code=%d", exitErr.ExitCode())
			return Transcript{}, fmt.Errorf("voice transcriber exited with code %d: %s", exitErr.ExitCode(), strings.TrimSpace(stderr.String()))
		}
		logx.Errorf("voice transcriber failed error=%v", err)
		return Transcript{}, fmt.Errorf("run voice transcriber: %w", err)
	}

	text := strings.TrimSpace(stdout.String())
	if text == "" {
		return Transcript{}, fmt.Errorf("voice transcriber returned empty output")
	}

	return Transcript{
		Source:   resolvedInput,
		Text:     text,
		Command:  command,
		Duration: time.Since(started),
	}, nil
}

func (s *Service) expandArgs(inputPath, language, prompt string) []string {
	replacements := map[string]string{
		"input":    inputPath,
		"language": language,
		"prompt":   prompt,
	}

	args := s.settings.TranscriberArgs
	if len(args) == 0 {
		args = []string{"{input}"}
	}

	expanded := make([]string, 0, len(args))
	for _, item := range args {
		value := item
		for key, replacement := range replacements {
			value = strings.ReplaceAll(value, "{"+key+"}", replacement)
		}
		expanded = append(expanded, value)
	}
	return expanded
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
