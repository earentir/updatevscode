package utils

import (
	"os"
	"path/filepath"
	"testing"

	"updatevscode/config"
)

func TestEnsureDataDir(t *testing.T) {
	install := t.TempDir()
	if err := EnsureDataDir(install); err != nil {
		t.Fatal(err)
	}
	if !IsDirExists(filepath.Join(install, "data")) {
		t.Fatal("data dir missing")
	}
}

func TestBackupNow(t *testing.T) {
	root := t.TempDir()
	install := filepath.Join(root, "vscode")
	if err := os.MkdirAll(filepath.Join(install, "data"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "code"), []byte("bin"), 0755); err != nil {
		t.Fatal(err)
	}
	dest, err := BackupNow(install, filepath.Join(root, "backups"))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Ext(dest) != ".zstd" {
		t.Fatalf("backup ext = %s", dest)
	}
}

func TestExtractArchiveAndMagic(t *testing.T) {
	dir := t.TempDir()
	tarPath := filepath.Join(dir, "a.tar.gz")
	writeTarGz(t, tarPath, map[string]string{"VSCode-linux-x64/code": "bin"})
	dest := filepath.Join(dir, "out-tar")
	if err := ExtractArchive(tarPath, dest); err != nil {
		t.Fatal(err)
	}
	if !PathExists(filepath.Join(dest, "code")) {
		t.Fatal("tar extract failed")
	}

	zipPath := filepath.Join(dir, "a.zip")
	writeZip(t, zipPath, map[string]string{"Code.exe": "exe"})
	destZip := filepath.Join(dir, "out-zip")
	if err := ExtractArchive(zipPath, destZip); err != nil {
		t.Fatal(err)
	}

	noExt := filepath.Join(dir, "archive")
	data, err := os.ReadFile(tarPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(noExt, data, 0644); err != nil {
		t.Fatal(err)
	}
	destMagic := filepath.Join(dir, "out-magic")
	if err := ExtractArchive(noExt, destMagic); err != nil {
		t.Fatal(err)
	}
}

func TestHelpers(t *testing.T) {
	dir := t.TempDir()
	if !IsWritable(dir) {
		t.Fatal("temp dir should be writable")
	}
	if DirNotEmpty(dir) {
		t.Fatal("empty dir reported as not empty")
	}
	if err := os.WriteFile(filepath.Join(dir, "f"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if !DirNotEmpty(dir) {
		t.Fatal("dir should not be empty")
	}
	if err := VerifyDownloadedFile(filepath.Join(dir, "f")); err != nil {
		t.Fatal(err)
	}
	if err := VerifyDownloadedFile(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("expected missing file error")
	}
	empty := filepath.Join(dir, "empty")
	if err := os.WriteFile(empty, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := VerifyDownloadedFile(empty); err == nil {
		t.Fatal("expected empty file error")
	}
	config.GlobalConfig.Verbose = true
	Log("verbose")
	config.GlobalConfig.Verbose = false
	if DataDirPath(dir) != filepath.Join(dir, "data") {
		t.Fatal("DataDirPath")
	}
	if _, err := HostPlatform(); err != nil {
		t.Fatal(err)
	}
	if LatestDownloadURL("linux-x64") == "" || VersionDownloadURL("1.0.0", "linux-x64") == "" {
		t.Fatal("download urls")
	}
}

func TestEnsureInstallDirs(t *testing.T) {
	root := t.TempDir()
	install := filepath.Join(root, "vscode")
	backup := filepath.Join(root, "backups")
	if err := EnsureInstallDirs(install, backup); err != nil {
		t.Fatal(err)
	}
	if !IsDirExists(install) || !IsDirExists(backup) {
		t.Fatal("dirs not created")
	}
}

func TestInstalledVersionMissing(t *testing.T) {
	if _, err := InstalledVersion(t.TempDir()); err == nil {
		t.Fatal("expected error")
	}
}
