package commands

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const githubRepo = "dogether-tech/vstate"

func ConfigUpdate(currentVersion string) error {
	fmt.Printf("Current version: %s\n", currentVersion)

	latest, err := fetchLatestVersion()
	if err != nil {
		return fmt.Errorf("failed to fetch latest version: %w", err)
	}

	fmt.Printf("Latest version:  %s\n", latest)

	if normalizeVersion(currentVersion) == normalizeVersion(latest) {
		fmt.Println("\nAlready up to date.")
		return nil
	}

	fmt.Printf("\nUpdate available: %s -> %s\n", currentVersion, latest)
	fmt.Print("Do you want to continue? [y/N] ")

	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(strings.ToLower(answer))
	if answer != "y" && answer != "yes" {
		fmt.Println("Update cancelled.")
		return nil
	}

	platform := runtime.GOOS + "_" + goArchToRelease(runtime.GOARCH)
	assetName := fmt.Sprintf("vstate_%s_%s", latest, platform)
	if runtime.GOOS == "windows" {
		assetName += ".exe"
	}

	downloadURL := fmt.Sprintf("https://github.com/%s/releases/download/v%s/%s", githubRepo, latest, assetName)
	fmt.Printf("Downloading %s...\n", downloadURL)

	selfPath, err := currentBinaryPath()
	if err != nil {
		return fmt.Errorf("cannot determine binary location: %w", err)
	}

	if !canWrite(selfPath) && !canWriteDir(filepath.Dir(selfPath)) {
		if os.Geteuid() != 0 {
			fmt.Printf("\nNo write permission to %s\n", selfPath)
			fmt.Println("Run again with sudo:")
			fmt.Println("")
			fmt.Printf("  sudo vstate config update\n")
			fmt.Println("")
			return fmt.Errorf("permission denied: cannot write to %s", selfPath)
		}
	}

	tmp, err := os.CreateTemp(os.TempDir(), "vstate-update-*")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	resp, err := http.Get(downloadURL)
	if err != nil {
		tmp.Close()
		return fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		tmp.Close()
		return fmt.Errorf("download failed: HTTP %d (asset %s may not exist for this platform)", resp.StatusCode, assetName)
	}

	if _, err := tmp.ReadFrom(resp.Body); err != nil {
		tmp.Close()
		return fmt.Errorf("failed to write downloaded binary: %w", err)
	}
	tmp.Close()

	if err := os.Chmod(tmpPath, 0o755); err != nil {
		return fmt.Errorf("failed to chmod: %w", err)
	}

	if err := replaceFile(tmpPath, selfPath); err != nil {
		return err
	}

	fmt.Printf("Updated vstate to v%s (%s)\n", latest, selfPath)
	return nil
}

func fetchLatestVersion() (string, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", githubRepo)
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub API returned HTTP %d", resp.StatusCode)
	}

	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return "", err
	}
	return normalizeVersion(release.TagName), nil
}

func normalizeVersion(v string) string {
	return strings.TrimPrefix(strings.TrimSpace(v), "v")
}

func goArchToRelease(arch string) string {
	switch arch {
	case "amd64":
		return "amd64"
	case "arm64":
		return "arm64"
	default:
		return arch
	}
}

func currentBinaryPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

func canWrite(path string) bool {
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

func canWriteDir(dir string) bool {
	tmp, err := os.CreateTemp(dir, ".vstate-perm-check-*")
	if err != nil {
		return false
	}
	name := tmp.Name()
	tmp.Close()
	os.Remove(name)
	return true
}

func replaceFile(src, dst string) error {
	if err := os.Rename(src, dst); err != nil {
		return fmt.Errorf("failed to replace binary: %w", err)
	}
	return nil
}

