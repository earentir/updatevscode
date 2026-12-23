package utils

import (
	"archive/tar"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/klauspost/compress/zstd"
)

const backupTimeLayout = "2006-01-02-15-04-05"

// BackupFileName returns date-YYYY-MM-DD-HH-MM-SS.zstd for t.
func BackupFileName(t time.Time) string {
	return "date-" + t.Format(backupTimeLayout) + ".zstd"
}

// AllocateBackupFile returns backupDir/date-....zstd, adding -N when that name exists.
func AllocateBackupFile(backupDir string, t time.Time) (string, error) {
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return "", err
	}
	base := BackupFileName(t)
	candidate := filepath.Join(backupDir, base)
	if !PathExists(candidate) {
		return candidate, nil
	}
	stem := strings.TrimSuffix(base, ".zstd")
	for i := 2; ; i++ {
		candidate = filepath.Join(backupDir, fmt.Sprintf("%s-%d.zstd", stem, i))
		if !PathExists(candidate) {
			return candidate, nil
		}
	}
}

// BackupInstall writes a zstd-compressed tar of installDir to dest.
// The archive contains every file under installDir.
func BackupInstall(installDir, dest string) error {
	if !IsDirExists(installDir) {
		return fmt.Errorf("install directory does not exist: %s", installDir)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}

	out, err := os.Create(dest)
	if err != nil {
		return err
	}

	zw, err := zstd.NewWriter(out)
	if err != nil {
		out.Close()
		_ = os.Remove(dest)
		return err
	}
	tw := tar.NewWriter(zw)

	absDest, err := filepath.Abs(dest)
	if err != nil {
		out.Close()
		_ = os.Remove(dest)
		return err
	}

	walkErr := filepath.Walk(installDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(installDir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		absPath, absErr := filepath.Abs(path)
		if absErr == nil && absPath == absDest {
			return nil
		}
		if IsBackupFile(info.Name()) {
			return nil
		}
		return writeTarEntry(tw, path, rel, info)
	})
	closeTar := tw.Close()
	closeZ := zw.Close()
	closeOut := out.Close()
	if walkErr != nil {
		_ = os.Remove(dest)
		return walkErr
	}
	if closeTar != nil {
		_ = os.Remove(dest)
		return closeTar
	}
	if closeZ != nil {
		_ = os.Remove(dest)
		return closeZ
	}
	if closeOut != nil {
		_ = os.Remove(dest)
		return closeOut
	}
	return nil
}

func writeTarEntry(tw *tar.Writer, path, rel string, info os.FileInfo) error {
	rel = filepath.ToSlash(rel)
	hdr, err := tar.FileInfoHeader(info, "")
	if err != nil {
		return err
	}
	hdr.Name = rel
	if info.IsDir() && !strings.HasSuffix(hdr.Name, "/") {
		hdr.Name += "/"
	}
	if info.Mode()&os.ModeSymlink != 0 {
		link, err := os.Readlink(path)
		if err != nil {
			return err
		}
		hdr.Linkname = link
		hdr.Typeflag = tar.TypeSymlink
	}
	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer closeFile(f)
	_, err = io.Copy(tw, f)
	return err
}

// BackupNow archives installDir into backupDir using the current local time.
func BackupNow(installDir, backupDir string) (string, error) {
	dest, err := AllocateBackupFile(backupDir, time.Now())
	if err != nil {
		return "", err
	}
	fmt.Printf("Backing up %s to %s\n", installDir, dest)
	if err := BackupInstall(installDir, dest); err != nil {
		return "", err
	}
	return dest, nil
}

// BackupInfo is one stored backup archive.
type BackupInfo struct {
	Name string
	Path string
	Size int64
}

// ListBackups returns date-*.zstd files in backupDir, oldest first.
func ListBackups(backupDir string) ([]BackupInfo, error) {
	if !IsDirExists(backupDir) {
		return nil, nil
	}
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		return nil, err
	}
	var out []BackupInfo
	for _, entry := range entries {
		if entry.IsDir() || !IsBackupFile(entry.Name()) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		out = append(out, BackupInfo{
			Name: entry.Name(),
			Path: filepath.Join(backupDir, entry.Name()),
			Size: info.Size(),
		})
	}
	return out, nil
}

// CountBackups returns how many backup archives are in backupDir.
func CountBackups(backupDir string) (int, error) {
	list, err := ListBackups(backupDir)
	if err != nil {
		return 0, err
	}
	return len(list), nil
}

// ResolveBackup finds a backup by file name, with or without the .zstd suffix.
func ResolveBackup(backupDir, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("backup name is required")
	}
	if strings.ContainsAny(name, `/\`) || name != filepath.Base(name) {
		return "", fmt.Errorf("invalid backup name: %s", name)
	}
	if !strings.HasSuffix(name, ".zstd") {
		name += ".zstd"
	}
	if !IsBackupFile(name) {
		return "", fmt.Errorf("invalid backup name: %s", name)
	}
	path := filepath.Join(backupDir, name)
	if !PathExists(path) {
		return "", fmt.Errorf("backup not found: %s", name)
	}
	return path, nil
}

// DeleteBackup removes one backup archive.
func DeleteBackup(backupDir, name string) error {
	path, err := ResolveBackup(backupDir, name)
	if err != nil {
		return err
	}
	return os.Remove(path)
}

// RestoreBackup extracts a zstd tar backup into installDir, leaving data and other backups in place.
func RestoreBackup(archivePath, installDir string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer closeFile(f)

	zr, err := zstd.NewReader(f)
	if err != nil {
		return err
	}
	defer zr.Close()

	if err := os.MkdirAll(installDir, 0755); err != nil {
		return err
	}

	tr := tar.NewReader(zr)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(filepath.ToSlash(header.Name), "./")
		if rel == "" || skipExtractName(rel) {
			continue
		}
		targetPath, err := safeExtractTarget(installDir, rel)
		if err != nil {
			return err
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(targetPath, dirMode(header.Mode)); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := writeExtractedFile(targetPath, tr, os.FileMode(header.Mode)); err != nil {
				return err
			}
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
				return err
			}
			_ = os.Remove(targetPath)
			if err := os.Symlink(header.Linkname, targetPath); err != nil {
				return err
			}
		}
	}
	return nil
}
