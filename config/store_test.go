package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)

	fc := FileConfig{
		InstallDir: filepath.Join(dir, "vscode"),
		BackupDir:  filepath.Join(dir, "vscode-backups"),
	}
	if err := Save(fc); err != nil {
		t.Fatal(err)
	}
	path, err := ConfigFilePath()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("config file missing: %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.InstallDir != fc.InstallDir {
		t.Fatalf("install_dir = %q, want %q", loaded.InstallDir, fc.InstallDir)
	}
	if loaded.BackupDir != fc.BackupDir {
		t.Fatalf("backup_dir = %q, want %q", loaded.BackupDir, fc.BackupDir)
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)
	path, err := ConfigFilePath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(": : bad"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid yaml error")
	}
}

func TestLoadMissingFileUsesDefaults(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)

	loaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.InstallDir != "" || loaded.BackupDir != "" {
		t.Fatalf("missing config should leave paths unset: %+v", loaded)
	}
}

func TestRequirePaths(t *testing.T) {
	Apply(FileConfig{})
	if err := RequirePaths(); err == nil {
		t.Fatal("expected error when install_dir is unset")
	}
	Apply(FileConfig{InstallDir: "/portable/vscode"})
	if err := RequirePaths(); err != nil {
		t.Fatal(err)
	}
	if EffectiveBackupDir() != "/portable/vscode" {
		t.Fatalf("EffectiveBackupDir = %q", EffectiveBackupDir())
	}
	Apply(FileConfig{InstallDir: "/portable/vscode", BackupDir: "/portable/backups"})
	if EffectiveBackupDir() != "/portable/backups" {
		t.Fatalf("EffectiveBackupDir = %q", EffectiveBackupDir())
	}
}
