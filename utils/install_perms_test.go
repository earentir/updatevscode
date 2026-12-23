package utils

import (
	"path/filepath"
	"testing"
)

func TestCheckInstallPermissionsOk(t *testing.T) {
	root := t.TempDir()
	install := filepath.Join(root, "vscode")
	backup := filepath.Join(root, "vscode-backups")
	if err := CheckInstallPermissions(install, backup, t.TempDir()); err != nil {
		t.Fatal(err)
	}
}

func TestCheckInstallPermissionsBackupSameAsInstall(t *testing.T) {
	root := t.TempDir()
	install := filepath.Join(root, "vscode")
	if err := CheckInstallPermissions(install, install, t.TempDir()); err != nil {
		t.Fatal(err)
	}
}
