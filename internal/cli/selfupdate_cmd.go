package cli

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"neoassist/internal/bootstrap"
	"neoassist/internal/ui/banner"
	"neoassist/internal/version"
)

func newSelfUpdateCmd(app *bootstrap.App) *cobra.Command {
	var proxy string
	command := &cobra.Command{
		Use:   "self-update",
		Short: "Update neoassist to the latest version",
		Long:  "Fetches the latest version from GitHub and updates the neoassist binary if a newer release is available.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return selfUpdateRun(cmd, proxy)
		},
	}
	command.Flags().StringVarP(&proxy, "proxy", "p", "", "Proxy URL for the update download")
	return command
}

func selfUpdateRun(cmd *cobra.Command, proxy string) error {
	fmt.Println(banner.String())
	fmt.Println()
	fmt.Println("Checking for neoassist updates...")
	fmt.Println()

	transport := &http.Transport{}
	if proxy != "" {
		fmt.Printf("  Using proxy: %s\n", proxy)
	}

	client := &http.Client{
		Timeout:   30 * time.Second,
		Transport: transport,
	}

	remoteVersion, err := fetchRemoteVersion(cmd, client)
	if err != nil {
		return err
	}

	fmt.Printf("  Current version: %s\n", version.Version)
	fmt.Printf("  Latest version : %s\n", remoteVersion)
	fmt.Println()

	if remoteVersion == version.Version {
		fmt.Println("  ✓ neoassist is already up to date!")
		return nil
	}

	if !isNewerVersion(remoteVersion, version.Version) {
		fmt.Println("  ✓ neoassist is already up to date!")
		return nil
	}

	fmt.Printf("  Updating neoassist to %s...\n", remoteVersion)

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to locate running executable: %w", err)
	}

	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	fileName := fmt.Sprintf("neoassist-%s-%s%s", runtime.GOOS, runtime.GOARCH, ext)
	downloadURL := fmt.Sprintf("https://github.com/rkriad585/neoassist/releases/download/%s/%s", remoteVersion, fileName)

	fmt.Printf("  Downloading from: %s\n", downloadURL)

	downloadClient := &http.Client{
		Timeout:   5 * time.Minute,
		Transport: transport,
	}

	dlReq, err := http.NewRequestWithContext(cmd.Context(), "GET", downloadURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create download request: %w", err)
	}

	dlResp, err := downloadClient.Do(dlReq)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	defer dlResp.Body.Close()

	if dlResp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download release binary: server returned %s", dlResp.Status)
	}

	tempPath := exePath + ".tmp"
	os.Remove(tempPath)

	tempFile, err := os.OpenFile(tempPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0755)
	if err != nil {
		return fmt.Errorf("failed to create temporary file: %w", err)
	}

	cleanup := true
	defer func() {
		if cleanup {
			tempFile.Close()
			os.Remove(tempPath)
		}
	}()

	progressWriter := &WriteCounter{}
	teeReader := io.TeeReader(dlResp.Body, progressWriter)

	_, err = io.Copy(tempFile, teeReader)
	if err != nil {
		return fmt.Errorf("failed to write binary content: %w", err)
	}
	tempFile.Close()
	fmt.Println()

	oldPath := exePath + ".old"
	os.Remove(oldPath)

	if runtime.GOOS == "windows" {
		err = os.Rename(exePath, oldPath)
		if err != nil {
			return fmt.Errorf("failed to rename running executable: %w", err)
		}
		err = os.Rename(tempPath, exePath)
		if err != nil {
			os.Rename(oldPath, exePath)
			return fmt.Errorf("failed to install new executable: %w", err)
		}
		cleanup = false
		fmt.Printf("  ✓ Success! neoassist has been updated to %s.\n", remoteVersion)
		fmt.Println("  Note: You can safely delete the old executable (neoassist.exe.old) after closing this session.")
	} else {
		err = os.Rename(tempPath, exePath)
		if err != nil {
			return fmt.Errorf("failed to install new executable: %w", err)
		}
		cleanup = false
		os.Chmod(exePath, 0755)
		fmt.Printf("  ✓ Success! neoassist has been updated to %s.\n", remoteVersion)
	}

	return nil
}

func fetchRemoteVersion(cmd *cobra.Command, client *http.Client) (string, error) {
	versionURL := "https://raw.githubusercontent.com/rkriad585/neoassist/main/.version"
	req, err := http.NewRequestWithContext(cmd.Context(), "GET", versionURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to check remote version: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to check remote version: server returned status %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read version info: %w", err)
	}

	remoteVersion := strings.TrimSpace(string(body))
	if remoteVersion == "" {
		return "", fmt.Errorf("received empty version info from server")
	}
	return remoteVersion, nil
}

func isNewerVersion(remote, current string) bool {
	remote = strings.TrimPrefix(remote, "v")
	current = strings.TrimPrefix(current, "v")

	rParts := strings.Split(remote, ".")
	cParts := strings.Split(current, ".")

	maxLen := len(rParts)
	if len(cParts) > maxLen {
		maxLen = len(cParts)
	}

	for i := 0; i < maxLen; i++ {
		var rNum, cNum int
		if i < len(rParts) {
			rNum, _ = strconv.Atoi(rParts[i])
		}
		if i < len(cParts) {
			cNum, _ = strconv.Atoi(cParts[i])
		}
		if rNum > cNum {
			return true
		}
		if rNum < cNum {
			return false
		}
	}
	return false
}

type WriteCounter struct {
	Total uint64
}

func (wc *WriteCounter) Write(p []byte) (int, error) {
	n := len(p)
	wc.Total += uint64(n)
	fmt.Printf("\r  Downloaded: %.2f MB", float64(wc.Total)/1024/1024)
	return n, nil
}
