package utils

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ExtractArchive extracts a VS Code archive into dest, skipping the data directory.
func ExtractArchive(archivePath, dest string) error {
	lower := strings.ToLower(archivePath)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		return ExtractZip(archivePath, dest)
	case strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz"):
		return ExtractTarGz(archivePath, dest)
	default:
		return extractByMagic(archivePath, dest)
	}
}

func extractByMagic(archivePath, dest string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer closeFile(f)
	var magic [4]byte
	n, err := f.Read(magic[:])
	if err != nil && err != io.EOF {
		return err
	}
	if n >= 2 && magic[0] == 0x1f && magic[1] == 0x8b {
		return ExtractTarGz(archivePath, dest)
	}
	if n >= 2 && magic[0] == 'P' && magic[1] == 'K' {
		return ExtractZip(archivePath, dest)
	}
	return fmt.Errorf("unrecognized archive format: %s", archivePath)
}

// ExtractTarGz extracts a gzip tarball into dest, stripping a shared top-level directory.
func ExtractTarGz(filePath, dest string) error {
	strip, err := tarCommonPrefix(filePath)
	if err != nil {
		return err
	}

	gzFile, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer closeFile(gzFile)

	gzReader, err := gzip.NewReader(gzFile)
	if err != nil {
		return err
	}
	defer func() {
		if err := gzReader.Close(); err != nil {
			fmt.Println("Error closing gzip reader:", err)
		}
	}()

	if err := os.MkdirAll(dest, 0755); err != nil {
		return err
	}

	tarReader := tar.NewReader(gzReader)
	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		rel := stripPrefix(header.Name, strip)
		if rel == "" {
			continue
		}
		if skipExtractName(rel) {
			continue
		}

		targetPath, err := safeExtractTarget(dest, rel)
		if err != nil {
			return err
		}

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(targetPath, dirMode(header.Mode)); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := writeExtractedFile(targetPath, tarReader, os.FileMode(header.Mode)); err != nil {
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
		default:
			return fmt.Errorf("unknown type: %b in %s", header.Typeflag, header.Name)
		}
	}
	return nil
}

func tarCommonPrefix(filePath string) (string, error) {
	gzFile, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer closeFile(gzFile)
	gzReader, err := gzip.NewReader(gzFile)
	if err != nil {
		return "", err
	}
	defer gzReader.Close()

	tarReader := tar.NewReader(gzReader)
	var names []string
	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		names = append(names, header.Name)
	}
	return commonTopDir(names), nil
}

// ExtractZip extracts a zip archive into dest, stripping a shared top-level directory.
func ExtractZip(filePath, dest string) error {
	r, err := zip.OpenReader(filePath)
	if err != nil {
		return err
	}
	defer func() {
		if err := r.Close(); err != nil {
			fmt.Println("Error closing zip:", err)
		}
	}()

	names := make([]string, 0, len(r.File))
	for _, f := range r.File {
		names = append(names, f.Name)
	}
	strip := commonTopDir(names)

	if err := os.MkdirAll(dest, 0755); err != nil {
		return err
	}

	for _, f := range r.File {
		rel := stripPrefix(f.Name, strip)
		if rel == "" {
			continue
		}
		if skipExtractName(rel) {
			continue
		}
		targetPath, err := safeExtractTarget(dest, rel)
		if err != nil {
			return err
		}
		if f.FileInfo().IsDir() || strings.HasSuffix(f.Name, "/") {
			if err := os.MkdirAll(targetPath, dirMode(int64(f.Mode()))); err != nil {
				return err
			}
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		writeErr := writeExtractedFile(targetPath, rc, f.Mode())
		closeErr := rc.Close()
		if writeErr != nil {
			return writeErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func writeExtractedFile(targetPath string, r io.Reader, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return err
	}
	if mode == 0 {
		mode = 0644
	}
	outFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, copyErr := io.Copy(outFile, r); copyErr != nil {
		outFile.Close()
		return copyErr
	}
	return outFile.Close()
}

func dirMode(mode int64) os.FileMode {
	m := os.FileMode(mode)
	if m == 0 {
		return 0755
	}
	return m
}

func commonTopDir(names []string) string {
	var top string
	sawNested := false
	for _, name := range names {
		name = strings.TrimPrefix(filepath.ToSlash(name), "./")
		name = strings.Trim(name, "/")
		if name == "" {
			continue
		}
		elem := firstPathElem(name)
		if top == "" {
			top = elem
		} else if elem != top {
			return ""
		}
		if name != top {
			sawNested = true
		}
	}
	if top == "" || !sawNested {
		return ""
	}
	return top
}

func stripPrefix(name, prefix string) string {
	name = strings.TrimPrefix(filepath.ToSlash(name), "./")
	name = strings.TrimPrefix(name, "/")
	if prefix == "" {
		return name
	}
	if name == prefix || name == prefix+"/" {
		return ""
	}
	return strings.TrimPrefix(name, prefix+"/")
}

func safeExtractTarget(extractPath, headerName string) (string, error) {
	extractPath = filepath.Clean(extractPath)
	rel := filepath.Clean(filepath.FromSlash(headerName))
	if rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("invalid archive path: %s", headerName)
	}
	if filepath.IsAbs(rel) {
		return "", fmt.Errorf("invalid archive path: %s", headerName)
	}
	target := filepath.Join(extractPath, rel)
	absExtract, err := filepath.Abs(extractPath)
	if err != nil {
		return "", err
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	if absTarget != absExtract && !strings.HasPrefix(absTarget, absExtract+string(os.PathSeparator)) {
		return "", fmt.Errorf("archive path escapes destination: %s", headerName)
	}
	return target, nil
}
