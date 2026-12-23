package local

import (
	"os"
	"path/filepath"
	"testing"

	"updatevscode/config"
	"updatevscode/utils"
)

func TestListAndDeleteBackups(t *testing.T) {
	root := t.TempDir()
	install := filepath.Join(root, "vscode")
	if err := os.MkdirAll(filepath.Join(install, "data"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(install, "resources", "app"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "resources", "app", "package.json"), []byte(`{"version":"1.0.0"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "code"), []byte("bin"), 0755); err != nil {
		t.Fatal(err)
	}
	config.Apply(config.FileConfig{InstallDir: install})
	if _, err := utils.BackupNow(install, install); err != nil {
		t.Fatal(err)
	}
	if err := ListBackups(); err != nil {
		t.Fatal(err)
	}
	list, err := utils.ListBackups(install)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("backups = %d", len(list))
	}
	if err := DeleteBackup(list[0].Name); err != nil {
		t.Fatal(err)
	}
	list, err = utils.ListBackups(install)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("expected no backups, got %d", len(list))
	}
}
