package config

import (
	"path/filepath"
	"testing"
)

func TestApplyAndCurrentFileConfig(t *testing.T) {
	Apply(FileConfig{
		InstallDir: "/tmp/vscode-test-install",
		BackupDir:  "/tmp/vscode-test-backups",
	})
	fc := CurrentFileConfig()
	if fc.InstallDir != "/tmp/vscode-test-install" {
		t.Fatalf("install_dir = %q", fc.InstallDir)
	}
	if fc.BackupDir != "/tmp/vscode-test-backups" {
		t.Fatalf("backup_dir = %q", fc.BackupDir)
	}
}

func TestLoadIntoGlobal(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)
	if err := Save(FileConfig{
		InstallDir: filepath.Join(dir, "code"),
		BackupDir:  filepath.Join(dir, "code-backups"),
	}); err != nil {
		t.Fatal(err)
	}
	if err := LoadIntoGlobal(); err != nil {
		t.Fatal(err)
	}
	if GlobalConfig.InstallDir != filepath.Join(dir, "code") {
		t.Fatalf("GlobalConfig.InstallDir = %q", GlobalConfig.InstallDir)
	}
}

func TestConfigFilePathUsesUserConfigDir(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)
	path, err := ConfigFilePath()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "config.yaml" {
		t.Fatalf("path = %q", path)
	}
}
