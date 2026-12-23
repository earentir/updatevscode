package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// PermCheck is one install/update preflight result.
type PermCheck struct {
	Name   string
	Test   string
	Pass   bool
	Detail string
}

// InspectInstallPermissions runs filesystem preflight checks without mutating anything.
func InspectInstallPermissions(installDir, backupDir, tempDir string) []PermCheck {
	installDir = filepath.Clean(installDir)
	backupDir = filepath.Clean(backupDir)
	tempDir = filepath.Clean(tempDir)

	return []PermCheck{
		tempPermCheck(tempDir),
		dirPermCheck("Install directory", "Install directory is writable (needed for install/update)", installDir),
		dirPermCheck("Backup directory", "Backup directory is writable (needed for .zstd backups)", backupDir),
	}
}

func tempPermCheck(tempDir string) PermCheck {
	ok := writableOrCreatable(tempDir)
	detail := tempDir
	if !ok {
		detail = tempDir + " (not writable)"
	}
	return PermCheck{
		Name: "Temp directory",
		Test: "Temp directory is writable (needed for downloads)",
		Pass: ok, Detail: detail,
	}
}

func dirPermCheck(name, test, path string) PermCheck {
	ok := writableOrCreatable(path)
	detail := path
	if !ok {
		detail = path + " (not writable)"
	}
	return PermCheck{Name: name, Test: test, Pass: ok, Detail: detail}
}

func writableOrCreatable(path string) bool {
	if IsDirExists(path) {
		return IsWritable(path)
	}
	parent := filepath.Dir(path)
	for parent != "" && parent != filepath.Dir(parent) {
		if IsDirExists(parent) {
			return IsWritable(parent)
		}
		parent = filepath.Dir(parent)
	}
	return false
}

// CheckInstallPermissions verifies temp, install, and backup directories before downloads.
func CheckInstallPermissions(installDir, backupDir, tempDir string) error {
	var problems []string
	for _, c := range InspectInstallPermissions(installDir, backupDir, tempDir) {
		if !c.Pass {
			problems = append(problems, fmt.Sprintf("%s: %s", c.Name, c.Detail))
		}
	}
	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("%s", strings.Join(problems, "; "))
}

// EnsureInstallDirs creates the install and backup directories when missing.
func EnsureInstallDirs(installDir, backupDir string) error {
	if err := os.MkdirAll(installDir, 0755); err != nil {
		return err
	}
	return os.MkdirAll(backupDir, 0755)
}
