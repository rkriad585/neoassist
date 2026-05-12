package plugin

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallListShowAndRun(t *testing.T) {
	pluginsDir := filepath.Join(t.TempDir(), "installed")
	sourceDir := filepath.Join(t.TempDir(), "echoer")
	if err := os.MkdirAll(sourceDir, 0o755); err != nil {
		t.Fatal(err)
	}

	manifest := `{
  "id": "echoer",
  "name": "Echoer",
  "version": "1.2.3",
  "description": "Test helper plugin",
  "executable": "` + filepath.ToSlash(os.Args[0]) + `",
  "args": ["-test.run=TestPluginHelperProcess", "--"],
  "env": {
    "GO_WANT_PLUGIN_HELPER_PROCESS": "1"
  }
}`
	if err := os.WriteFile(filepath.Join(sourceDir, manifestFilename), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sourceDir, "README.txt"), []byte("copied"), 0o644); err != nil {
		t.Fatal(err)
	}

	service := NewService(pluginsDir)
	installed, err := service.Install(sourceDir, false)
	if err != nil {
		t.Fatal(err)
	}
	if installed.ID != "echoer" {
		t.Fatalf("expected installed id echoer, got %q", installed.ID)
	}
	if !exists(filepath.Join(pluginsDir, "echoer", "README.txt")) {
		t.Fatal("expected companion files to be copied during install")
	}

	items, err := service.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != "echoer" {
		t.Fatalf("expected one installed plugin, got %#v", items)
	}

	details, err := service.Show("echoer")
	if err != nil {
		t.Fatal(err)
	}
	if details.Name != "Echoer" {
		t.Fatalf("expected plugin name Echoer, got %q", details.Name)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	result, err := service.Run(context.Background(), "echoer", []string{"alpha", "beta"}, &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if result.ExitCode != 0 {
		t.Fatalf("expected exit code 0, got %d", result.ExitCode)
	}
	if strings.TrimSpace(stdout.String()) != "plugin-output:alpha beta" {
		t.Fatalf("unexpected plugin stdout %q", stdout.String())
	}
}

func TestValidateRejectsRelativeExecutableFileInstall(t *testing.T) {
	service := NewService(filepath.Join(t.TempDir(), "plugins"))
	manifestPath := filepath.Join(t.TempDir(), "plugin.json")
	if err := os.WriteFile(manifestPath, []byte(`{
  "id": "badplugin",
  "name": "Bad Plugin",
  "executable": "./run.sh"
}`), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := service.Install(manifestPath, false); err == nil {
		t.Fatal("expected install to fail for file manifest with relative executable")
	}
}

func TestDeleteRemovesInstalledPlugin(t *testing.T) {
	pluginsDir := filepath.Join(t.TempDir(), "installed")
	sourceDir := filepath.Join(t.TempDir(), "echoer")
	if err := os.MkdirAll(sourceDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sourceDir, manifestFilename), []byte(`{
  "id": "echoer",
  "name": "Echoer",
  "executable": "echo"
}`), 0o644); err != nil {
		t.Fatal(err)
	}

	service := NewService(pluginsDir)
	if _, err := service.Install(sourceDir, false); err != nil {
		t.Fatal(err)
	}
	if err := service.Delete("echoer"); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(pluginsDir, "echoer")) {
		t.Fatal("expected plugin directory to be removed")
	}
}

func TestPluginHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_PLUGIN_HELPER_PROCESS") != "1" {
		return
	}

	index := 0
	for i, value := range os.Args {
		if value == "--" {
			index = i + 1
			break
		}
	}
	fmt.Fprint(os.Stdout, "plugin-output:"+strings.Join(os.Args[index:], " "))
	os.Exit(0)
}
