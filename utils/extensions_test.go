package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindAndNukeUnusedExtensions(t *testing.T) {
	install := t.TempDir()
	extDir := ExtensionsDir(install)
	cacheDir := VSIXCacheDir(install)
	if err := os.MkdirAll(filepath.Join(extDir, "pub.keep-1.0.0"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(extDir, "pub.old-0.9.0"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(extDir, "pub.orphan-1.0.0"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extDir, "pub.keep-1.0.0", "package.json"), []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extDir, "pub.old-0.9.0", "package.json"), []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extDir, extensionsJSON), []byte(`[
	  {"identifier":{"id":"pub.keep"},"version":"1.0.0","relativeLocation":"pub.keep-1.0.0"}
	]`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extDir, obsoleteFileName), []byte(`{"pub.old-0.9.0":true}`), 0644); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Join(cacheDir, ".trash"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cacheDir, "pub.keep-1.0.0"), []byte("vsix-keep"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cacheDir, "pub.old-0.9.0"), []byte("vsix-old"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cacheDir, ".trash", "pub.keep-1.0.0.sigzip"), []byte("sig"), 0644); err != nil {
		t.Fatal(err)
	}

	items, err := FindUnusedExtensions(install)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, item := range items {
		got[item.Kind+":"+item.Name] = item.Reason
	}
	if got["extension:pub.old-0.9.0"] != "obsolete" {
		t.Fatalf("old extension = %v", got)
	}
	if got["extension:pub.orphan-1.0.0"] != "unused" {
		t.Fatalf("orphan = %v", got)
	}
	if _, ok := got["extension:pub.keep-1.0.0"]; ok {
		t.Fatal("installed extension must not be listed")
	}
	if got["vsix:pub.old-0.9.0"] != "obsolete" {
		t.Fatalf("old vsix = %v", got)
	}
	if _, ok := got["vsix:pub.keep-1.0.0"]; ok {
		t.Fatal("current cached vsix must not be listed as unused")
	}
	if got["trash:.trash/pub.keep-1.0.0.sigzip"] != "unused" {
		t.Fatalf("trash = %v", got)
	}

	removed, err := NukeUnused(install, []string{"pub.old-0.9.0"})
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) == 0 {
		t.Fatal("expected removals")
	}
	if PathExists(filepath.Join(extDir, "pub.old-0.9.0")) {
		t.Fatal("obsolete extension folder should be gone")
	}
	if PathExists(filepath.Join(cacheDir, "pub.old-0.9.0")) {
		t.Fatal("matching cached vsix should be gone")
	}
	if !PathExists(filepath.Join(extDir, "pub.keep-1.0.0")) {
		t.Fatal("installed extension must stay")
	}

	if _, err := NukeUnused(install, nil); err != nil {
		t.Fatal(err)
	}
	if PathExists(filepath.Join(extDir, "pub.orphan-1.0.0")) {
		t.Fatal("orphan should be gone after nuke all")
	}
	if PathExists(filepath.Join(cacheDir, ".trash", "pub.keep-1.0.0.sigzip")) {
		t.Fatal("trash leftover should be gone after nuke all")
	}
	if !PathExists(filepath.Join(cacheDir, "pub.keep-1.0.0")) {
		t.Fatal("current cached vsix should stay")
	}
}
