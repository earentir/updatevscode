package local

import (
	"os"
	"path/filepath"
	"testing"

	"updatevscode/config"
	"updatevscode/utils"
)

func TestListAndNukeUnusedExtensions(t *testing.T) {
	install := t.TempDir()
	extDir := utils.ExtensionsDir(install)
	if err := os.MkdirAll(filepath.Join(extDir, "pub.keep-1.0.0"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(extDir, "pub.old-0.1.0"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extDir, "extensions.json"), []byte(`[
	  {"identifier":{"id":"pub.keep"},"version":"1.0.0","relativeLocation":"pub.keep-1.0.0"}
	]`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extDir, ".obsolete"), []byte(`{"pub.old-0.1.0":true}`), 0644); err != nil {
		t.Fatal(err)
	}
	config.Apply(config.FileConfig{InstallDir: install})
	if err := ListUnusedExtensions(); err != nil {
		t.Fatal(err)
	}
	if err := NukeUnusedExtensions(nil, false); err == nil {
		t.Fatal("expected error without names or --all")
	}
	if err := NukeUnusedExtensions(nil, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(extDir, "pub.old-0.1.0")); err == nil {
		t.Fatal("old extension should be removed")
	}
}
