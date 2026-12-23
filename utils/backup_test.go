package utils

import (
	"archive/tar"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"
)

func TestBackupFileName(t *testing.T) {
	ts := time.Date(2026, 12, 22, 14, 57, 3, 0, time.UTC)
	got := BackupFileName(ts)
	want := "date-2026-12-22-14-57-03.zstd"
	if got != want {
		t.Fatalf("BackupFileName = %q, want %q", got, want)
	}
}

func TestBackupInstallContainsAllFiles(t *testing.T) {
	root := t.TempDir()
	install := filepath.Join(root, "vscode")
	if err := os.MkdirAll(filepath.Join(install, "data", "user-data"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "code"), []byte("bin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "data", "user-data", "settings.json"), []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("code", filepath.Join(install, "code-link")); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(root, BackupFileName(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)))
	if err := BackupInstall(install, dest); err != nil {
		t.Fatal(err)
	}

	names := zstdTarNames(t, dest)
	want := map[string]bool{
		"code":                         false,
		"data/":                        false,
		"data/user-data/":              false,
		"data/user-data/settings.json": false,
	}
	for _, name := range names {
		if _, ok := want[name]; ok {
			want[name] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Fatalf("backup missing %s; got %v", name, names)
		}
	}
}

func TestBackupInstallSkipsExistingBackups(t *testing.T) {
	install := t.TempDir()
	if err := os.WriteFile(filepath.Join(install, "code"), []byte("bin"), 0755); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(install, "date-2026-01-01-00-00-00.zstd")
	if err := os.WriteFile(old, []byte("old-backup"), 0644); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(install, BackupFileName(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)))
	if err := BackupInstall(install, dest); err != nil {
		t.Fatal(err)
	}
	for _, name := range zstdTarNames(t, dest) {
		if name == "date-2026-01-01-00-00-00.zstd" || name == filepath.Base(dest) {
			t.Fatalf("backup should not contain backup archives, got %s", name)
		}
	}
}

func TestResolveAndDeleteBackup(t *testing.T) {
	dir := t.TempDir()
	name := "date-2026-12-22-01-02-03.zstd"
	if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	path, err := ResolveBackup(dir, "date-2026-12-22-01-02-03")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != name {
		t.Fatalf("path = %s", path)
	}
	if _, err := ResolveBackup(dir, "../escape"); err == nil {
		t.Fatal("expected invalid name error")
	}
	if err := DeleteBackup(dir, name); err != nil {
		t.Fatal(err)
	}
	if PathExists(filepath.Join(dir, name)) {
		t.Fatal("backup should be deleted")
	}
}

func TestRestoreBackupKeepsData(t *testing.T) {
	root := t.TempDir()
	install := filepath.Join(root, "vscode")
	if err := os.MkdirAll(filepath.Join(install, "data"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(install, "resources", "app"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "code"), []byte("old"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "resources", "app", "package.json"), []byte(`{"version":"1.0.0"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "data", "marker.txt"), []byte("from-backup"), 0644); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(root, "date-2026-12-22-01-02-03.zstd")
	if err := BackupInstall(install, archive); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "code"), []byte("new"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "data", "marker.txt"), []byte("current"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := RemoveExceptData(install, root); err != nil {
		t.Fatal(err)
	}
	if err := RestoreBackup(archive, install); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(install, "code"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "old" {
		t.Fatalf("code = %q", got)
	}
	marker, err := os.ReadFile(filepath.Join(install, "data", "marker.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(marker) != "current" {
		t.Fatalf("data marker = %q", marker)
	}
}

func TestAllocateBackupFileAvoidsClobber(t *testing.T) {
	dir := t.TempDir()
	ts := time.Date(2026, 12, 22, 1, 2, 3, 0, time.UTC)
	first, err := AllocateBackupFile(dir, ts)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(first, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	second, err := AllocateBackupFile(dir, ts)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("expected a distinct backup name")
	}
}

func zstdTarNames(t *testing.T, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := zstd.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	tr := tar.NewReader(zr)
	var names []string
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, hdr.Name)
	}
	return names
}
