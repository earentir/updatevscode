package utils

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPlatformFor(t *testing.T) {
	tests := []struct {
		goos, goarch string
		wantID       string
		wantArchive  string
		wantErr      bool
	}{
		{"linux", "amd64", "linux-x64", "tar.gz", false},
		{"linux", "arm64", "linux-arm64", "tar.gz", false},
		{"linux", "arm", "linux-armhf", "tar.gz", false},
		{"windows", "amd64", "win32-x64-archive", "zip", false},
		{"windows", "arm64", "win32-arm64-archive", "zip", false},
		{"darwin", "amd64", "darwin", "zip", false},
		{"darwin", "arm64", "darwin-arm64", "zip", false},
		{"freebsd", "amd64", "", "", true},
	}
	for _, tt := range tests {
		got, err := platformFor(tt.goos, tt.goarch)
		if tt.wantErr {
			if err == nil {
				t.Fatalf("platformFor(%s, %s) expected error", tt.goos, tt.goarch)
			}
			continue
		}
		if err != nil {
			t.Fatalf("platformFor(%s, %s): %v", tt.goos, tt.goarch, err)
		}
		if got.ID != tt.wantID || got.Archive != tt.wantArchive {
			t.Fatalf("platformFor(%s, %s) = %+v, want %s %s", tt.goos, tt.goarch, got, tt.wantID, tt.wantArchive)
		}
	}
}

func TestLatestAPIURL(t *testing.T) {
	got := LatestAPIURL("linux-x64")
	want := "https://update.code.visualstudio.com/api/update/linux-x64/stable/latest"
	if got != want {
		t.Fatalf("LatestAPIURL = %q, want %q", got, want)
	}
}

func TestPlatformForTargetUsesExistingWindowsTree(t *testing.T) {
	dir := t.TempDir()
	if err := writeFakePE(filepath.Join(dir, "whatever.bin"), 0x8664); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "code"), []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}
	got, err := PlatformForTarget(dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "win32-x64-archive" || got.Archive != "zip" {
		t.Fatalf("windows tree platform = %+v", got)
	}
}

func TestPlatformForTargetUsesExistingLinuxTree(t *testing.T) {
	dir := t.TempDir()
	if err := writeFakeELF(filepath.Join(dir, "whatever.bin"), 0x3e); err != nil {
		t.Fatal(err)
	}
	got, err := PlatformForTarget(dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "linux-x64" || got.Archive != "tar.gz" {
		t.Fatalf("linux tree platform = %+v", got)
	}
}

func TestPlatformForTargetUsesExistingMacBinary(t *testing.T) {
	dir := t.TempDir()
	if err := writeFakeMachO(filepath.Join(dir, "whatever.bin"), 0x01000007); err != nil {
		t.Fatal(err)
	}
	got, err := PlatformForTarget(dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "darwin" || got.Archive != "zip" {
		t.Fatalf("mac tree platform = %+v", got)
	}
}

func TestPlatformForTargetNewInstallUsesHost(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0755); err != nil {
		t.Fatal(err)
	}
	got, err := PlatformForTarget(dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	host, err := HostPlatform()
	if err != nil {
		t.Fatal(err)
	}
	if got != host {
		t.Fatalf("new install platform = %+v, host = %+v", got, host)
	}
}

func TestPlatformForTargetUsesBackupWhenTreeIsGone(t *testing.T) {
	root := t.TempDir()
	install := filepath.Join(root, "vscode")
	if err := os.MkdirAll(filepath.Join(install, "data"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := writeFakePE(filepath.Join(install, "whatever.bin"), 0x8664); err != nil {
		t.Fatal(err)
	}
	backup := filepath.Join(root, BackupFileName(time.Date(2026, 12, 22, 18, 41, 31, 0, time.UTC)))
	if err := BackupInstall(install, backup); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(install, "whatever.bin")); err != nil {
		t.Fatal(err)
	}
	got, err := PlatformForTarget(install, root)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "win32-x64-archive" {
		t.Fatalf("backup platform = %+v", got)
	}
}

func writeFakePE(path string, machine uint16) error {
	buf := make([]byte, 0x80)
	buf[0], buf[1] = 'M', 'Z'
	binary.LittleEndian.PutUint32(buf[0x3c:], 0x40)
	copy(buf[0x40:], []byte{'P', 'E', 0, 0})
	binary.LittleEndian.PutUint16(buf[0x44:], machine)
	return os.WriteFile(path, buf, 0644)
}

func writeFakeELF(path string, machine uint16) error {
	buf := make([]byte, 20)
	copy(buf, []byte{0x7f, 'E', 'L', 'F', 2, 1})
	binary.LittleEndian.PutUint16(buf[18:], machine)
	return os.WriteFile(path, buf, 0755)
}

func writeFakeMachO(path string, cputype uint32) error {
	buf := make([]byte, 8)
	binary.LittleEndian.PutUint32(buf[0:], 0xfeedfacf)
	binary.LittleEndian.PutUint32(buf[4:], cputype)
	return os.WriteFile(path, buf, 0755)
}
