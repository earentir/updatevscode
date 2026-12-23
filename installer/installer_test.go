package installer

import (
	"os"
	"path/filepath"
	"testing"

	"updatevscode/config"
)

func TestInstallAndUpdateFlow(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "cfg"))
	t.Setenv("AppData", filepath.Join(root, "cfg"))

	install := filepath.Join(root, "vscode")
	backup := filepath.Join(root, "vscode-backups")
	config.GlobalConfig.TempDir = filepath.Join(root, "tmp")
	if err := os.MkdirAll(config.GlobalConfig.TempDir, 0755); err != nil {
		t.Fatal(err)
	}

	if err := Install("", false, install, backup); err != nil {
		t.Fatal(err)
	}
	if !fileExists(filepath.Join(install, "data")) {
		t.Fatal("data dir missing after install")
	}
	if err := os.MkdirAll(filepath.Join(install, "notes"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "notes", "todo.txt"), []byte("gone"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "data", "marker.txt"), []byte("portable"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := Install("", false, install, backup); err != nil {
		t.Fatal(err)
	}

	if err := Install("", true, install, backup); err != nil {
		t.Fatal(err)
	}
	if err := Install("1.151.1", true, install, backup); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(install, "data", "marker.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "portable" {
		t.Fatalf("data marker = %q", got)
	}
	if fileExists(filepath.Join(install, "notes", "todo.txt")) {
		t.Fatal("notes should have been removed; only data is kept")
	}

	entries, err := os.ReadDir(backup)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("expected a .zstd backup")
	}
	found := false
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".zstd" && len(e.Name()) >= 5 && e.Name()[:5] == "date-" {
			found = true
		}
	}
	if !found {
		t.Fatalf("backup names = %v", entries)
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
