package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveExceptDataKeepsOnlyData(t *testing.T) {
	install := t.TempDir()
	mustWrite := func(rel, body string) {
		t.Helper()
		path := filepath.Join(install, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite("code", "old")
	mustWrite("resources/app/package.json", `{"version":"1.0.0"}`)
	mustWrite("data/user-data/settings.json", `{"keep":true}`)
	mustWrite("notes/todo.txt", "gone")
	mustWrite("scratch/tmp.txt", "gone")
	mustWrite("date-2026-12-22-15-03-53.zstd", "backup")

	if err := RemoveExceptData(install, install); err != nil {
		t.Fatal(err)
	}
	if PathExists(filepath.Join(install, "code")) {
		t.Fatal("code should have been removed")
	}
	if PathExists(filepath.Join(install, "scratch")) {
		t.Fatal("scratch should have been removed")
	}
	if PathExists(filepath.Join(install, "notes")) {
		t.Fatal("notes should have been removed")
	}
	if !PathExists(filepath.Join(install, "data", "user-data", "settings.json")) {
		t.Fatal("data must be kept no matter what")
	}
	if !PathExists(filepath.Join(install, "date-2026-12-22-15-03-53.zstd")) {
		t.Fatal("backup archives must be kept")
	}
}

func TestRemoveExceptDataCreatesDataDir(t *testing.T) {
	install := t.TempDir()
	if err := os.WriteFile(filepath.Join(install, "code"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := RemoveExceptData(install, install); err != nil {
		t.Fatal(err)
	}
	if !IsDirExists(filepath.Join(install, "data")) {
		t.Fatal("data dir should be created")
	}
}
