package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	ProjectName = "neoassist"
	storeName   = "neostore"
	configName  = ".config"
	downloads   = "Downloads"
)

func ConfigDir() string {
	dir, err := ResolveConfigDir(ProjectName)
	if err != nil {
		return ""
	}
	return dir
}

func EnsureConfigDir() error {
	_, err := EnsureProjectConfigDir(ProjectName)
	return err
}

func ConfigFile(name string) string {
	path, err := ResolveConfigFile(ProjectName, name)
	if err != nil {
		return ""
	}
	return path
}

func OutputDir() string {
	dir, err := ResolveOutputDir(ProjectName)
	if err != nil {
		return ""
	}
	return dir
}

func EnsureOutputDir() error {
	_, err := EnsureProjectOutputDir(ProjectName)
	return err
}

func OutputFile(name string) string {
	path, err := ResolveOutputFile(ProjectName, name)
	if err != nil {
		return ""
	}
	return path
}

func ResolveConfigDir(projectName string) (string, error) {
	projectName = cleanProjectName(projectName)
	if projectName == "" {
		return "", fmt.Errorf("project name is required")
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find user home: %w", err)
	}
	return projectConfigDir(homeDir, projectName), nil
}

func EnsureProjectConfigDir(projectName string) (string, error) {
	dir, err := ResolveConfigDir(projectName)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create config directory: %w", err)
	}
	return dir, nil
}

func ResolveConfigFile(projectName, name string) (string, error) {
	dir, err := ResolveConfigDir(projectName)
	if err != nil {
		return "", err
	}
	name = cleanConfigFileName(name)
	if name == "" {
		return "", fmt.Errorf("config file name is required")
	}
	return filepath.Join(dir, name), nil
}

func ResolveOutputDir(projectName string) (string, error) {
	projectName = cleanProjectName(projectName)
	if projectName == "" {
		return "", fmt.Errorf("project name is required")
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find user home: %w", err)
	}
	return filepath.Join(homeDir, downloads, storeName, projectName), nil
}

func EnsureProjectOutputDir(projectName string) (string, error) {
	dir, err := ResolveOutputDir(projectName)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create output directory: %w", err)
	}
	return dir, nil
}

func ResolveOutputFile(projectName, name string) (string, error) {
	dir, err := ResolveOutputDir(projectName)
	if err != nil {
		return "", err
	}
	name = cleanConfigFileName(name)
	if name == "" {
		return "", fmt.Errorf("output file name is required")
	}
	return filepath.Join(dir, name), nil
}

func projectConfigDir(homeDir, projectName string) string {
	return filepath.Join(homeDir, configName, storeName, cleanProjectName(projectName))
}

func cleanProjectName(projectName string) string {
	projectName = strings.TrimSpace(projectName)
	projectName = strings.Trim(projectName, `\/`)
	return filepath.Clean(projectName)
}

func cleanConfigFileName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.Trim(name, `\/`)
	return filepath.Base(name)
}
