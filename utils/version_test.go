package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstalledVersionFromPackageJSON(t *testing.T) {
	dir := t.TempDir()
	pkg := filepath.Join(dir, "resources", "app")
	if err := os.MkdirAll(pkg, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "package.json"), []byte(`{"version":"1.151.1"}`), 0644); err != nil {
		t.Fatal(err)
	}
	got, err := InstalledVersion(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got != "1.151.1" {
		t.Fatalf("version = %q", got)
	}
	if !TreeReady(dir) {
		t.Fatal("tree should be ready")
	}
}

func TestInstalledVersionFromWindowsCommitDir(t *testing.T) {
	dir := t.TempDir()
	pkg := filepath.Join(dir, "661626d0e7", "resources", "app")
	if err := os.MkdirAll(pkg, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "package.json"), []byte(`{"version":"1.148.0"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Code.exe"), []byte("MZ"), 0644); err != nil {
		t.Fatal(err)
	}
	got, err := InstalledVersion(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got != "1.148.0" {
		t.Fatalf("version = %q", got)
	}
}
