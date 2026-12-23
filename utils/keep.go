package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"updatevscode/config"
)

// EnsureDataDir creates the portable data directory if it is missing.
func EnsureDataDir(installDir string) error {
	return os.MkdirAll(filepath.Join(installDir, config.DataDirName), 0755)
}

// IsBackupFile reports whether name is a date-*.zstd backup archive.
func IsBackupFile(name string) bool {
	return strings.HasPrefix(name, "date-") && strings.HasSuffix(name, ".zstd")
}

// RemoveExceptData deletes every top-level entry in installDir except data and backups.
func RemoveExceptData(installDir, backupDir string) error {
	if !IsDirExists(installDir) {
		return nil
	}
	entries, err := os.ReadDir(installDir)
	if err != nil {
		return err
	}
	keepBackupDir := backupDirNameInside(installDir, backupDir)
	for _, entry := range entries {
		name := entry.Name()
		if name == config.DataDirName || IsBackupFile(name) || (keepBackupDir != "" && name == keepBackupDir) {
			fmt.Printf("Keeping %s\n", filepath.Join(installDir, name))
			continue
		}
		target := filepath.Join(installDir, name)
		Log("Removing " + target)
		if err := os.RemoveAll(target); err != nil {
			return fmt.Errorf("error removing %s: %w", target, err)
		}
	}
	return EnsureDataDir(installDir)
}

func backupDirNameInside(installDir, backupDir string) string {
	if backupDir == "" {
		return ""
	}
	absInstall, err1 := filepath.Abs(installDir)
	absBackup, err2 := filepath.Abs(backupDir)
	if err1 != nil || err2 != nil || absBackup == absInstall {
		return ""
	}
	rel, err := filepath.Rel(absInstall, absBackup)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return ""
	}
	return strings.Split(rel, string(os.PathSeparator))[0]
}

func skipExtractName(rel string) bool {
	elem := firstPathElem(rel)
	return elem == config.DataDirName || IsBackupFile(elem)
}
