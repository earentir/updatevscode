package local

import (
	"os"
	"path/filepath"
	"testing"

	"updatevscode/config"
)

func TestRunCurrentAndTest(t *testing.T) {
	root := t.TempDir()
	install := filepath.Join(root, "vscode")
	backup := filepath.Join(root, "vscode-backups")
	pkg := filepath.Join(install, "resources", "app")
	if err := os.MkdirAll(pkg, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(install, "data"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(backup, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "package.json"), []byte(`{"version":"1.2.3"}`), 0644); err != nil {
		t.Fatal(err)
	}

	config.Apply(config.FileConfig{InstallDir: install, BackupDir: backup})
	if err := RunCurrent(true); err != nil {
		t.Fatal(err)
	}
	if err := RunCurrent(false); err != nil {
		t.Fatal(err)
	}
	if err := RunTest(); err != nil {
		t.Fatal(err)
	}
}

func TestPrintLatestVersion(t *testing.T) {
	if err := PrintLatestVersion(); err != nil {
		t.Fatal(err)
	}
}

func TestRunCurrentRequiresPaths(t *testing.T) {
	config.Apply(config.FileConfig{})
	if err := RunCurrent(false); err == nil {
		t.Fatal("expected error when no path is set")
	}
	if err := RunTest(); err == nil {
		t.Fatal("expected test to fail when no path is set")
	}
}

func TestRunCurrentMissingInstall(t *testing.T) {
	root := t.TempDir()
	config.Apply(config.FileConfig{
		InstallDir: filepath.Join(root, "missing"),
		BackupDir:  filepath.Join(root, "backups"),
	})
	if err := RunCurrent(true); err == nil {
		t.Fatal("expected brief current to fail")
	}
	if err := RunCurrent(false); err == nil {
		t.Fatal("expected current report to fail")
	}
}

func TestReportExitError(t *testing.T) {
	if (ReportExit{}).Error() != "" {
		t.Fatal("ReportExit should be empty")
	}
}
