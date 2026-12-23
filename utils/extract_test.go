package utils

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestCommonTopDir(t *testing.T) {
	if got := commonTopDir([]string{"VSCode-linux-x64/code", "VSCode-linux-x64/resources/app"}); got != "VSCode-linux-x64" {
		t.Fatalf("linux prefix = %q", got)
	}
	if got := commonTopDir([]string{"Code.exe", "resources/app/package.json"}); got != "" {
		t.Fatalf("windows zip should not strip, got %q", got)
	}
}

func TestSafeExtractTargetRejectsEscape(t *testing.T) {
	dir := t.TempDir()
	if _, err := safeExtractTarget(dir, "../outside"); err == nil {
		t.Fatal("expected escape error")
	}
}

func TestExtractTarGzStripsPrefixAndSkipsKeep(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "vscode.tar.gz")
	writeTarGz(t, archive, map[string]string{
		"VSCode-linux-x64/code":                         "new-bin",
		"VSCode-linux-x64/resources/app/package.json":   `{"version":"9.9.9"}`,
		"VSCode-linux-x64/data/user-data/settings.json": "from-archive",
	})

	dest := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dest, "data", "user-data"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "data", "user-data", "settings.json"), []byte("kept"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := ExtractTarGz(archive, dest); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dest, "code"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new-bin" {
		t.Fatalf("code = %q", got)
	}
	kept, err := os.ReadFile(filepath.Join(dest, "data", "user-data", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(kept) != "kept" {
		t.Fatalf("data was overwritten: %q", kept)
	}
}

func TestExtractByMagicZipAndUnknown(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "blob")
	writeZip(t, filepath.Join(dir, "real.zip"), map[string]string{"Code.exe": "exe"})
	data, err := os.ReadFile(filepath.Join(dir, "real.zip"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(zipPath, data, 0644); err != nil {
		t.Fatal(err)
	}
	if err := ExtractArchive(zipPath, filepath.Join(dir, "out")); err != nil {
		t.Fatal(err)
	}
	unknown := filepath.Join(dir, "unknown")
	if err := os.WriteFile(unknown, []byte("not-an-archive"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ExtractArchive(unknown, filepath.Join(dir, "nope")); err == nil {
		t.Fatal("expected unknown archive error")
	}
}

func TestExtractZip(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "vscode.zip")
	writeZip(t, archive, map[string]string{
		"Code.exe":                     "exe",
		"resources/app/package.json":   `{"version":"1.2.3"}`,
		"data/user-data/settings.json": "nope",
	})
	dest := t.TempDir()
	if err := ExtractZip(archive, dest); err != nil {
		t.Fatal(err)
	}
	if !PathExists(filepath.Join(dest, "Code.exe")) {
		t.Fatal("Code.exe missing")
	}
	if PathExists(filepath.Join(dest, "data", "user-data", "settings.json")) {
		t.Fatal("extract should skip the data directory")
	}
}

func writeTarGz(t *testing.T, path string, files map[string]string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	for name, body := range files {
		hdr := &tar.Header{Name: name, Mode: 0644, Size: int64(len(body))}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
}

func writeZip(t *testing.T, path string, files map[string]string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
}
