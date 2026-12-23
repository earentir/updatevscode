package utils

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type packageJSON struct {
	Version string `json:"version"`
}

// InstalledVersion reads the VS Code version from an install tree.
func InstalledVersion(installDir string) (string, error) {
	for _, candidate := range packageJSONPaths(installDir) {
		version, err := readPackageVersion(candidate)
		if err == nil && version != "" {
			return version, nil
		}
	}
	if version, err := versionFromBinary(installDir); err == nil {
		return version, nil
	}
	return "", fmt.Errorf("could not read VS Code version at %s", installDir)
}

func packageJSONPaths(installDir string) []string {
	paths := []string{
		filepath.Join(installDir, "resources", "app", "package.json"),
		filepath.Join(installDir, "Visual Studio Code.app", "Contents", "Resources", "app", "package.json"),
		filepath.Join(installDir, "Code - Insiders.app", "Contents", "Resources", "app", "package.json"),
	}
	entries, err := os.ReadDir(installDir)
	if err != nil {
		return paths
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if name == "data" || name == "resources" || name == "bin" {
			continue
		}
		paths = append(paths, filepath.Join(installDir, name, "resources", "app", "package.json"))
	}
	return paths
}

func readPackageVersion(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var pkg packageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		return "", err
	}
	if pkg.Version == "" {
		return "", fmt.Errorf("no version in %s", path)
	}
	return pkg.Version, nil
}

func versionFromBinary(installDir string) (string, error) {
	bin := vscodeBinary(installDir)
	if bin == "" {
		return "", fmt.Errorf("VS Code binary not found in %s", installDir)
	}
	if !binaryRunnableOnHost(bin) {
		return "", fmt.Errorf("VS Code binary %s is not runnable on this host", bin)
	}
	cmd := exec.Command(bin, "--version")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	line := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	if line == "" {
		return "", fmt.Errorf("empty version output from %s", bin)
	}
	return line, nil
}

func vscodeBinary(installDir string) string {
	candidates := []string{
		filepath.Join(installDir, "code"),
		filepath.Join(installDir, "bin", "code"),
		filepath.Join(installDir, "Code.exe"),
		filepath.Join(installDir, "Visual Studio Code.app", "Contents", "Resources", "app", "bin", "code"),
	}
	if runtime.GOOS == "windows" {
		candidates = append([]string{filepath.Join(installDir, "Code.exe")}, candidates...)
	}
	for _, c := range candidates {
		if PathExists(c) {
			return c
		}
	}
	return ""
}

func binaryRunnableOnHost(bin string) bool {
	lower := strings.ToLower(bin)
	switch runtime.GOOS {
	case "windows":
		return strings.HasSuffix(lower, ".exe") || strings.HasSuffix(lower, ".cmd")
	case "darwin":
		return !strings.HasSuffix(lower, ".exe")
	default:
		return !strings.HasSuffix(lower, ".exe")
	}
}

// TreeReady reports whether path looks like a usable VS Code installation.
func TreeReady(installDir string) bool {
	_, err := InstalledVersion(installDir)
	return err == nil
}

// DataDirPath returns the portable data directory under installDir.
func DataDirPath(installDir string) string {
	return filepath.Join(installDir, "data")
}
