package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"neoassist/internal/logx"
)

const manifestFilename = "plugin.json"

var pluginIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{1,63}$`)

type Manifest struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	Version        string            `json:"version"`
	Description    string            `json:"description"`
	Executable     string            `json:"executable"`
	Args           []string          `json:"args,omitempty"`
	WorkingDir     string            `json:"working_dir,omitempty"`
	Env            map[string]string `json:"env,omitempty"`
	TimeoutSeconds int               `json:"timeout_seconds,omitempty"`
}

type Summary struct {
	ID          string
	Name        string
	Version     string
	Description string
	Executable  string
}

type RunResult struct {
	ID       string
	ExitCode int
	Duration time.Duration
}

type Service struct {
	directory string
}

type installedManifest struct {
	Manifest
	path      string
	pluginDir string
}

func NewService(directory string) *Service {
	return &Service{directory: directory}
}

func (s *Service) Directory() string {
	return s.directory
}

func (s *Service) List() ([]Summary, error) {
	if err := s.ensureDirectory(); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(s.directory)
	if err != nil {
		return nil, fmt.Errorf("read plugins directory: %w", err)
	}

	items := make([]Summary, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if !exists(filepath.Join(s.directory, entry.Name(), manifestFilename)) {
			continue
		}
		manifest, err := s.loadInstalled(entry.Name())
		if err != nil {
			return nil, err
		}
		items = append(items, Summary{
			ID:          manifest.ID,
			Name:        manifest.Name,
			Version:     manifest.Version,
			Description: manifest.Description,
			Executable:  manifest.Executable,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].ID < items[j].ID
	})
	return items, nil
}

func (s *Service) Show(id string) (Manifest, error) {
	manifest, err := s.loadInstalled(id)
	if err != nil {
		return Manifest{}, err
	}
	return manifest.Manifest, nil
}

func (s *Service) Validate(path string) (Manifest, error) {
	manifest, err := s.loadCandidate(path)
	if err != nil {
		return Manifest{}, err
	}
	return manifest.Manifest, nil
}

func (s *Service) Install(source string, overwrite bool) (Manifest, error) {
	candidate, err := s.loadCandidate(source)
	if err != nil {
		return Manifest{}, err
	}
	if err := s.ensureDirectory(); err != nil {
		return Manifest{}, err
	}

	targetDir, err := s.managedPluginPath(candidate.ID)
	if err != nil {
		return Manifest{}, err
	}
	if candidate.pluginDir != "" {
		if same, _ := sameDirectory(candidate.pluginDir, targetDir); same {
			return s.Show(candidate.ID)
		}
	}
	if exists(targetDir) {
		if !overwrite {
			return Manifest{}, fmt.Errorf("plugin %q already exists in %s", candidate.ID, targetDir)
		}
		if err := os.RemoveAll(targetDir); err != nil {
			return Manifest{}, fmt.Errorf("replace plugin %q: %w", candidate.ID, err)
		}
	}

	if candidate.pluginDir != "" {
		if err := copyDirectory(candidate.pluginDir, targetDir); err != nil {
			return Manifest{}, err
		}
	} else {
		if err := os.MkdirAll(targetDir, 0o755); err != nil {
			return Manifest{}, fmt.Errorf("create plugin directory: %w", err)
		}
		targetPath := filepath.Join(targetDir, manifestFilename)
		if err := writeManifest(targetPath, candidate.Manifest); err != nil {
			return Manifest{}, err
		}
	}
	logx.Infof("installed plugin id=%s source=%s target=%s", candidate.ID, source, targetDir)

	return s.Show(candidate.ID)
}

func (s *Service) Delete(id string) error {
	manifest, err := s.loadInstalled(id)
	if err != nil {
		return err
	}
	targetDir, err := s.managedPluginPath(manifest.ID)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(targetDir); err != nil {
		return fmt.Errorf("remove plugin %q: %w", manifest.ID, err)
	}
	logx.Infof("removed plugin id=%s path=%s", manifest.ID, targetDir)
	return nil
}

func (s *Service) Run(ctx context.Context, id string, args []string, stdout, stderr io.Writer) (RunResult, error) {
	manifest, err := s.loadInstalled(id)
	if err != nil {
		return RunResult{}, err
	}

	runtimeContext := map[string]string{
		"plugin_dir": manifest.pluginDir,
		"plugin_id":  manifest.ID,
	}

	executable := expandTokens(manifest.Executable, runtimeContext)
	if executable == "" {
		return RunResult{}, fmt.Errorf("plugin %q has an empty executable", id)
	}
	if filepath.Base(executable) != executable || strings.Contains(executable, string(filepath.Separator)) {
		executable = resolveRelative(manifest.pluginDir, executable)
	}

	commandArgs := make([]string, 0, len(manifest.Args)+len(args))
	for _, item := range manifest.Args {
		commandArgs = append(commandArgs, expandTokens(item, runtimeContext))
	}
	commandArgs = append(commandArgs, args...)

	runCtx := ctx
	timeout := time.Duration(normalizedTimeout(manifest.TimeoutSeconds)) * time.Second
	if _, hasDeadline := ctx.Deadline(); !hasDeadline && timeout > 0 {
		var cancel context.CancelFunc
		runCtx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	cmd := exec.CommandContext(runCtx, executable, commandArgs...)
	cmd.Dir = resolveWorkingDir(manifest)
	cmd.Env = mergedEnvironment(manifest.Env, runtimeContext)
	cmd.Stdin = os.Stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	started := time.Now()
	logx.Debugf("plugin run start id=%s executable=%s args=%d", manifest.ID, executable, len(commandArgs))
	if err := cmd.Run(); err != nil {
		result := RunResult{ID: manifest.ID, ExitCode: -1, Duration: time.Since(started)}
		if exitErr, ok := err.(*exec.ExitError); ok {
			logx.Warnf("plugin run exit id=%s code=%d", manifest.ID, exitErr.ExitCode())
			result.ExitCode = exitErr.ExitCode()
			return result, fmt.Errorf("plugin %q exited with code %d", manifest.ID, exitErr.ExitCode())
		}
		logx.Errorf("plugin run failed id=%s error=%v", manifest.ID, err)
		return result, fmt.Errorf("run plugin %q: %w", manifest.ID, err)
	}
	logx.Infof("plugin run complete id=%s duration=%s", manifest.ID, time.Since(started).Round(10*time.Millisecond))

	return RunResult{
		ID:       manifest.ID,
		ExitCode: 0,
		Duration: time.Since(started),
	}, nil
}

func (s *Service) ensureDirectory() error {
	if strings.TrimSpace(s.directory) == "" {
		return fmt.Errorf("plugin directory is not configured")
	}
	if err := os.MkdirAll(s.directory, 0o755); err != nil {
		return fmt.Errorf("create plugins directory: %w", err)
	}
	return nil
}

func (s *Service) loadInstalled(id string) (installedManifest, error) {
	id = strings.TrimSpace(id)
	if !pluginIDPattern.MatchString(id) {
		return installedManifest{}, fmt.Errorf("plugin id %q is invalid", id)
	}

	if err := s.ensureDirectory(); err != nil {
		return installedManifest{}, err
	}

	pluginDir, err := s.managedPluginPath(id)
	if err != nil {
		return installedManifest{}, err
	}
	manifestPath := filepath.Join(pluginDir, manifestFilename)
	manifest, err := readManifest(manifestPath)
	if err != nil {
		return installedManifest{}, err
	}
	if manifest.ID != id {
		return installedManifest{}, fmt.Errorf("plugin manifest id %q does not match directory %q", manifest.ID, id)
	}
	return installedManifest{Manifest: manifest, path: manifestPath, pluginDir: pluginDir}, nil
}

func (s *Service) loadCandidate(path string) (installedManifest, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return installedManifest{}, fmt.Errorf("plugin source path is required")
	}

	info, err := os.Stat(path)
	if err != nil {
		return installedManifest{}, fmt.Errorf("inspect plugin source: %w", err)
	}

	if info.IsDir() {
		manifestPath := filepath.Join(path, manifestFilename)
		manifest, err := readManifest(manifestPath)
		if err != nil {
			return installedManifest{}, err
		}
		return installedManifest{Manifest: manifest, path: manifestPath, pluginDir: path}, nil
	}

	manifest, err := readManifest(path)
	if err != nil {
		return installedManifest{}, err
	}
	if needsRelativeCompanionFiles(manifest) {
		return installedManifest{}, fmt.Errorf("manifest %q uses relative executable or working_dir; install the full plugin directory instead", path)
	}
	return installedManifest{Manifest: manifest, path: path}, nil
}

func readManifest(path string) (Manifest, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, fmt.Errorf("read plugin manifest %s: %w", path, err)
	}

	var manifest Manifest
	if err := json.Unmarshal(contents, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("parse plugin manifest %s: %w", path, err)
	}
	if err := normalizeAndValidate(&manifest); err != nil {
		return Manifest{}, fmt.Errorf("validate plugin manifest %s: %w", path, err)
	}
	return manifest, nil
}

func normalizeAndValidate(manifest *Manifest) error {
	manifest.ID = strings.ToLower(strings.TrimSpace(manifest.ID))
	manifest.Name = strings.TrimSpace(manifest.Name)
	manifest.Version = strings.TrimSpace(manifest.Version)
	manifest.Description = strings.TrimSpace(manifest.Description)
	manifest.Executable = strings.TrimSpace(manifest.Executable)
	manifest.WorkingDir = strings.TrimSpace(manifest.WorkingDir)
	if manifest.TimeoutSeconds <= 0 {
		manifest.TimeoutSeconds = 120
	}
	if manifest.Name == "" {
		manifest.Name = manifest.ID
	}
	if manifest.Version == "" {
		manifest.Version = "0.596.46"
	}
	if !pluginIDPattern.MatchString(manifest.ID) {
		return fmt.Errorf("id must match %s", pluginIDPattern.String())
	}
	if manifest.Executable == "" {
		return fmt.Errorf("executable is required")
	}
	for key, value := range manifest.Env {
		trimmedKey := strings.TrimSpace(key)
		if trimmedKey == "" {
			return fmt.Errorf("env keys must not be empty")
		}
		if trimmedKey != key {
			delete(manifest.Env, key)
			manifest.Env[trimmedKey] = value
		}
	}
	return nil
}

func writeManifest(path string, manifest Manifest) error {
	if err := normalizeAndValidate(&manifest); err != nil {
		return err
	}
	contents, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal plugin manifest: %w", err)
	}
	if err := os.WriteFile(path, contents, 0o644); err != nil {
		return fmt.Errorf("write plugin manifest: %w", err)
	}
	return nil
}

func normalizedTimeout(seconds int) int {
	if seconds <= 0 {
		return 120
	}
	return seconds
}

func resolveWorkingDir(manifest installedManifest) string {
	if manifest.WorkingDir == "" {
		return manifest.pluginDir
	}
	return resolveRelative(manifest.pluginDir, manifest.WorkingDir)
}

func resolveRelative(baseDir, value string) string {
	if filepath.IsAbs(value) || baseDir == "" {
		return value
	}
	return filepath.Join(baseDir, value)
}

func mergedEnvironment(values map[string]string, runtimeContext map[string]string) []string {
	env := os.Environ()
	for key, value := range values {
		env = append(env, key+"="+expandTokens(value, runtimeContext))
	}
	return env
}

func expandTokens(value string, replacements map[string]string) string {
	for key, replacement := range replacements {
		value = strings.ReplaceAll(value, "{"+key+"}", replacement)
	}
	return value
}

func needsRelativeCompanionFiles(manifest Manifest) bool {
	return executableLooksRelative(manifest.Executable) || workingDirLooksRelative(manifest.WorkingDir)
}

func executableLooksRelative(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if filepath.IsAbs(value) {
		return false
	}
	return filepath.Base(value) != value || strings.HasPrefix(value, ".")
}

func workingDirLooksRelative(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	return !filepath.IsAbs(value)
}

func copyDirectory(source, destination string) error {
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("copy plugin directory: %w", err)
		}

		relativePath, err := filepath.Rel(source, path)
		if err != nil {
			return fmt.Errorf("resolve relative plugin path: %w", err)
		}
		targetPath := filepath.Join(destination, relativePath)

		info, err := entry.Info()
		if err != nil {
			return fmt.Errorf("inspect plugin file: %w", err)
		}

		if entry.IsDir() {
			if err := os.MkdirAll(targetPath, info.Mode()); err != nil {
				return fmt.Errorf("create plugin directory %s: %w", targetPath, err)
			}
			return nil
		}

		return copyFile(path, targetPath, info.Mode())
	})
}

func copyFile(source, destination string, mode fs.FileMode) error {
	contents, err := os.ReadFile(source)
	if err != nil {
		return fmt.Errorf("read plugin file %s: %w", source, err)
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return fmt.Errorf("create plugin file directory: %w", err)
	}
	if err := os.WriteFile(destination, contents, mode); err != nil {
		return fmt.Errorf("write plugin file %s: %w", destination, err)
	}
	return nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func sameDirectory(left, right string) (bool, error) {
	leftResolved, err := filepath.Abs(left)
	if err != nil {
		return false, err
	}
	rightResolved, err := filepath.Abs(right)
	if err != nil {
		return false, err
	}
	return filepath.Clean(leftResolved) == filepath.Clean(rightResolved), nil
}

func (s *Service) managedPluginPath(id string) (string, error) {
	baseDir, err := filepath.Abs(s.directory)
	if err != nil {
		return "", fmt.Errorf("resolve plugins directory: %w", err)
	}
	targetDir := filepath.Join(baseDir, id)
	targetDir, err = filepath.Abs(targetDir)
	if err != nil {
		return "", fmt.Errorf("resolve plugin directory: %w", err)
	}
	relative, err := filepath.Rel(baseDir, targetDir)
	if err != nil {
		return "", fmt.Errorf("validate plugin directory: %w", err)
	}
	if relative == "." || strings.HasPrefix(relative, "..") || filepath.IsAbs(relative) {
		return "", fmt.Errorf("plugin id %q resolves outside the managed plugins directory", id)
	}
	return targetDir, nil
}
