package update

import (
	"os"
	"path/filepath"
	"testing"

	"updatevscode/config"
	"updatevscode/installer"
)

func TestVSCodeUpdate(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "cfg"))
	t.Setenv("AppData", filepath.Join(root, "cfg"))

	install := filepath.Join(root, "vscode")
	backup := filepath.Join(root, "vscode-backups")
	config.GlobalConfig.TempDir = filepath.Join(root, "tmp")
	if err := os.MkdirAll(config.GlobalConfig.TempDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := installer.Install("", false, install, backup); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "data", "marker.txt"), []byte("keep-me"), 0644); err != nil {
		t.Fatal(err)
	}

	config.Apply(config.FileConfig{InstallDir: install, BackupDir: backup})
	if err := VSCode(); err != nil {
		t.Fatal(err)
	}

	pkg := filepath.Join(install, "resources", "app", "package.json")
	if err := os.WriteFile(pkg, []byte(`{"version":"0.0.1"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := VSCode(); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(install, "data", "marker.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "keep-me" {
		t.Fatalf("data marker lost: %q", got)
	}
}
